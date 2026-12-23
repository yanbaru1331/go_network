package packet

import (
	"encoding/binary"
	"fmt"
	"math"

	"go_network/internal/music"
)

// 音符4バイトの後に BPM、連番、開始tick（ビッグエンディアン）を置く。
const scoreOptionLen = musicOptionLen + 4

type Timing struct {
	BPM  int
	Seq  uint32
	Tick uint32
}

// Validate は楽譜の値を通信形式に縮める前に検査する。
func (t Timing) Validate() error {
	switch {
	case t.BPM < 1 || t.BPM > math.MaxUint8:
		return fmt.Errorf("packet: BPM %d outside 1..255", t.BPM)
	case t.Seq > math.MaxUint8:
		return fmt.Errorf("packet: seq %d exceeds 255", t.Seq)
	case t.Tick > math.MaxUint16:
		return fmt.Errorf("packet: start tick %d exceeds 65535", t.Tick)
	case (t.Seq == 0) != (t.Tick == 0):
		return fmt.Errorf("packet: inconsistent seq %d and tick %d", t.Seq, t.Tick)
	}
	return nil
}

func (t Timing) option(note [musicOptionLen]byte) []byte {
	var b [scoreOptionLen]byte
	copy(b[:], note[:])
	b[1] = scoreOptionLen
	b[4], b[5] = byte(t.BPM), byte(t.Seq)
	binary.BigEndian.PutUint16(b[6:8], uint16(t.Tick))
	return b[:]
}

// raw は Type と Length を除いたオプションの内容。IPv4 オプションなしなら nil。
func decodeEvent(protocol byte, raw []byte) (Event, bool) {
	if raw == nil {
		pitch, ok := pitchByProtocol[protocol]
		if !ok {
			return Event{}, false
		}
		return Event{
			Protocol: protocol, FromTraffic: true,
			Data: music.Data{
				Pitch: pitch, Octave: 4, NoteDuration: music.Sixteenth, Dynamics: music.MezzoPiano,
			},
		}, true
	}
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
		BPM:  int(b[0]),
		Seq:  uint32(b[1]),
		Tick: uint32(binary.BigEndian.Uint16(b[2:4])),
	}
	return event, event.Timing.Validate() == nil
}
