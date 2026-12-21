package music

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"sync"
	"time"
)

const (
	SampleRate = 48000
	MaxTracks  = 16
	QueueSize  = 256              // 各トラックの待機イベント数
	blockSize  = SampleRate / 200 // 5 ms
	lookAhead  = 20 * time.Millisecond
)

var (
	ErrQueueFull = errors.New("music: track queue full")
	ErrFinished  = errors.New("music: player finished")
	ErrStarted   = errors.New("music: player already started")
)

// Player は複数の入力を1本のモノラルPCMに合成する。NewPlayer で作成する。
type Player struct {
	mu                sync.Mutex
	tracks            [MaxTracks]track
	denom             int
	started, finished bool
}

type track struct {
	queue              []event
	current            event
	pos, soundEnd, end int
	remainder          int // フレームに満たない時間を次の音・休符へ持ち越す
}

// NewPlayer の bpm は四分音符を1拍としたテンポ。
func NewPlayer(bpm int) (*Player, error) {
	if bpm < 1 || bpm > 1000 {
		return nil, fmt.Errorf("music: BPM out of range: %d", bpm)
	}
	return &Player{denom: bpm * TicksPerBeat}, nil
}

// Enqueue は再生を待たず、同じトラックの末尾にまとめて追加する。
// 異なるトラックは同時に鳴る。複数の goroutine から呼べる。
func (p *Player) Enqueue(id int, notes ...Data) error {
	if id < 0 || id >= MaxTracks {
		return fmt.Errorf("music: track out of range: %d", id)
	}
	if len(notes) > QueueSize {
		return ErrQueueFull
	}
	events := make([]event, len(notes))
	for i, n := range notes {
		e, err := n.compile()
		if err != nil {
			return fmt.Errorf("note %d: %w", i, err)
		}
		events[i] = e
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.finished {
		return ErrFinished
	}
	t := &p.tracks[id]
	if len(t.queue)+len(events) > QueueSize {
		return ErrQueueFull
	}
	t.queue = append(t.queue, events...)
	return nil
}

// Finish は入力だけを締め切る。再生中の音と予約済みの音は最後まで流す。
func (p *Player) Finish() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.finished = true
}

func (t *track) frames(ticks, denom int) int {
	n := ticks*60*SampleRate + t.remainder
	t.remainder = n % denom
	return n / denom
}

// 各トラックが同じバッファの先頭から加算する。休符は時間だけを進める。
func (t *track) mix(dst []float64, denom int) int {
	written := 0
	for written < len(dst) {
		if t.pos == t.end {
			if len(t.queue) == 0 {
				break
			}
			t.current, t.queue = t.queue[0], t.queue[1:]
			t.pos = 0
			t.soundEnd = t.frames(t.current.sound, denom)
			t.end = t.soundEnd + t.frames(t.current.rest, denom)
		}
		n := min(len(dst)-written, t.end-t.pos)
		t.current.add(dst[written:written+n], t.pos, t.soundEnd)
		written += n
		t.pos += n
	}
	return written
}

func (p *Player) mix(dst []float64) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	clear(dst)
	n := 0
	for i := range p.tracks {
		n = max(n, p.tracks[i].mix(dst, p.denom))
	}
	if p.finished {
		return n
	}
	// 入力待ちでも再生デバイスのクロックを止めない。
	return len(dst)
}

func (p *Player) start() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.started {
		return ErrStarted
	}
	p.started = true
	return nil
}

type pcmStream struct {
	mix     func([]float64) int
	next    time.Time // ゼロならファイル用に最速で生成
	samples [blockSize]float64
}

func (s *pcmStream) Read(buf []byte) (int, error) {
	if len(buf) < 2 {
		return 0, io.ErrShortBuffer
	}
	// OS のパイプが先の無音で埋まると、後から受信した音が遅れる。
	// ライブ再生だけは生成の先行分を約20msに抑える。
	if !s.next.IsZero() {
		if delay := time.Until(s.next); delay > 0 {
			time.Sleep(delay)
		} else if delay < -lookAhead {
			s.next = time.Now().Add(-lookAhead)
		}
	}
	n := s.mix(s.samples[:min(len(buf)/2, blockSize)])
	if n == 0 {
		return 0, io.EOF
	}
	if !s.next.IsZero() {
		s.next = s.next.Add(time.Duration(n) * time.Second / SampleRate)
	}
	for i, sample := range s.samples[:n] {
		// 同時発音時のピークを滑らかに抑え、int16 の折り返しを防ぐ。
		value := int16(math.Round(math.Tanh(sample) * 32767))
		binary.LittleEndian.PutUint16(buf[i*2:], uint16(value))
	}
	return 2 * n, nil
}

// Render は入力を締め切り、予約した全パートを signed 16-bit LE PCM として書く。
// Play と Render は1プレイヤーにつきどちらか1回だけ使える。
func (p *Player) Render(w io.Writer) error {
	if err := p.start(); err != nil {
		return err
	}
	p.Finish()
	_, err := io.Copy(w, &pcmStream{mix: p.mix})
	return err
}

// Play は PipeWire に直接出力し、Finish 後の再生完了か ctx の中断まで待つ。
func (p *Player) Play(ctx context.Context) error {
	if err := p.start(); err != nil {
		return err
	}
	defer p.Finish()
	return playPCM(ctx, p.mix)
}

func playPCM(ctx context.Context, mix func([]float64) int) error {
	cmd := exec.CommandContext(ctx, "pw-cat", "--playback", "--raw",
		"--rate", fmt.Sprint(SampleRate), "--channels", "1", "--format", "s16",
		"--latency", "10ms", "-")
	cmd.Stdin = &pcmStream{mix: mix, next: time.Now().Add(-lookAhead)}
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return fmt.Errorf("music: PipeWire: %w", err)
	}
	return nil
}
