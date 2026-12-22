package packet

import (
	"encoding/binary"

	"go_network/internal/music"
)

// 楽譜は通常の音符オプションに20バイトの演奏情報を追加する。
const scoreOptionLen = musicOptionLen + 20

type Timing struct {
	ID      uint64 // ループバック送信元の演奏開始時刻（Unix ナノ秒）
	BPM     int
	Seq     uint32
	Tick    uint32
	EndTick uint32
}

func (t Timing) valid(note music.Data) bool {
	// 1イベントは最大で付点全音符と付点全休符の12拍。
	const maxTicks = music.QueueSize * 12 * music.TicksPerBeat
	if t.ID == 0 || t.BPM < 1 || t.BPM > 1000 || t.Seq >= music.QueueSize ||
		t.EndTick > maxTicks || t.Tick >= t.EndTick || (t.Seq == 0) != (t.Tick == 0) {
		return false
	}
	span, err := note.Ticks()
	return err == nil && span <= t.EndTick-t.Tick
}

func (t Timing) option(note [musicOptionLen]byte) []byte {
	var b [scoreOptionLen]byte
	copy(b[:], note[:])
	b[1] = scoreOptionLen
	binary.BigEndian.PutUint64(b[4:12], t.ID)
	binary.BigEndian.PutUint16(b[12:14], uint16(t.BPM))
	binary.BigEndian.PutUint16(b[14:16], uint16(t.Seq))
	binary.BigEndian.PutUint32(b[16:20], t.Tick)
	binary.BigEndian.PutUint32(b[20:24], t.EndTick)
	return b[:]
}

// raw は Type と Length を除いたオプションの内容。
func decodeEvent(protocol byte, raw []byte) (Event, bool) {
	if len(raw) != musicOptionLen-2 && len(raw) != scoreOptionLen-2 {
		return Event{}, false
	}
	note, ok := convert(protocol, raw[:2])
	if !ok {
		return Event{}, false
	}
	event := Event{Protocol: protocol, Data: note}
	if len(raw) == musicOptionLen-2 {
		return event, true
	}
	b := raw[2:]
	event.Timing = &Timing{
		ID:      binary.BigEndian.Uint64(b[:8]),
		BPM:     int(binary.BigEndian.Uint16(b[8:10])),
		Seq:     uint32(binary.BigEndian.Uint16(b[10:12])),
		Tick:    binary.BigEndian.Uint32(b[12:16]),
		EndTick: binary.BigEndian.Uint32(b[16:20]),
	}
	return event, event.Timing.valid(note)
}
