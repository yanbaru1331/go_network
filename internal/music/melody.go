package music

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

const ReceiveWindow = 150 * time.Millisecond

var (
	ErrLate     = errors.New("music: start frame already rendered")
	ErrEarly    = errors.New("music: outside receive window")
	ErrConflict = errors.New("music: conflicting sequence or overlapping notes")
)

// Melody は1演奏分の単音ストリーム。Push と Play は別の goroutine から呼べる。
type Melody struct {
	mu                          sync.Mutex
	bpm                         int
	endTick, baseTick           uint32
	anchored, playing, finished bool
	cursor, endFrame            int64
	pending                     []timedNote
	lastSeq                     int64
}

type timedNote struct {
	seq                  uint32
	start, soundEnd, end int64
	event                event
}

func NewMelody(bpm int, endTick uint32) (*Melody, error) {
	if bpm < 1 || bpm > 1000 || endTick == 0 {
		return nil, fmt.Errorf("music: invalid bpm %d or end tick %d", bpm, endTick)
	}
	return &Melody{bpm: bpm, endTick: endTick, lastSeq: -1}, nil
}

// 全時刻を同じ基準から変換し、欠番があっても拍をずらさない。
func (m *Melody) frame(tick uint32) int64 {
	return int64(tick-m.baseTick) * 60 * SampleRate / int64(m.bpm*TicksPerBeat)
}

// Push は最初の有効なイベントを即時に受理し、以降は tick 順に予約する。
// 未再生の同一イベントの重複は無視し、生成済みの区間は書き換えない。
func (m *Melody) Push(seq, tick uint32, data Data) error {
	e, err := data.compile()
	if err != nil {
		return err
	}
	span := uint32(e.sound + e.rest)
	if tick >= m.endTick || span > m.endTick-tick {
		return fmt.Errorf("music: event exceeds end tick")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.finished {
		return ErrFinished
	}
	if !m.anchored {
		m.baseTick = tick
		m.endFrame = m.frame(m.endTick)
		m.anchored = true
	}
	if tick < m.baseTick || int64(seq) <= m.lastSeq || m.frame(tick) < m.cursor {
		return ErrLate
	}
	n := timedNote{seq: seq, start: m.frame(tick), soundEnd: m.frame(tick + uint32(e.sound)), end: m.frame(tick + span), event: e}
	if n.start-m.cursor > int64(ReceiveWindow*SampleRate/time.Second) {
		return ErrEarly
	}

	// 順序と非重複を両方検証。休符もその音が占める区間に含める。
	i := 0
	for i < len(m.pending) && m.pending[i].seq < seq {
		i++
	}
	if i < len(m.pending) && m.pending[i] == n {
		return nil
	}
	if (i > 0 && m.pending[i-1].end > n.start) ||
		(i < len(m.pending) && (m.pending[i].seq == seq || n.end > m.pending[i].start)) {
		return ErrConflict
	}
	m.pending = slices.Insert(m.pending, i, n)
	return nil
}

func (m *Melody) mix(dst []float64) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	clear(dst)
	if m.finished {
		return 0
	}
	if !m.anchored {
		return len(dst)
	}
	stop := min(m.cursor+int64(len(dst)), m.endFrame)
	for len(m.pending) > 0 {
		n := m.pending[0]
		if n.start >= stop {
			break
		}
		from := max(m.cursor, n.start)
		n.event.add(dst[from-m.cursor:stop-m.cursor], int(from-n.start), int(n.soundEnd-n.start))
		if n.end > stop {
			break
		}
		m.lastSeq = int64(n.seq)
		m.pending = m.pending[1:]
	}
	count := int(stop - m.cursor)
	m.cursor = stop
	m.finished = stop == m.endFrame
	return count
}

func (m *Melody) start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.playing {
		return ErrStarted
	}
	m.playing = true
	return nil
}

// Play は endTick または ctx のキャンセルまで出力する。先頭受信前は無音。
func (m *Melody) Play(ctx context.Context) error {
	if err := m.start(); err != nil {
		return err
	}
	err := playPCM(ctx, m.mix)
	m.mu.Lock()
	m.finished = true
	m.mu.Unlock()
	return err
}
