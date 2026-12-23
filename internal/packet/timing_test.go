package packet

import (
	"bytes"
	"testing"

	"go_network/internal/music"
)

func TestScoreOption(t *testing.T) {
	note := music.Data{Pitch: music.Re, Octave: 4, NoteDuration: music.Quarter, Dynamics: music.MezzoForte}
	base, err := encodeOption(note)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		timing Timing
		want   []byte
	}{
		{Timing{120, 0, 0}, []byte{0x1e, 8, 0x46, 2, 120, 0, 0, 0}},
		{Timing{120, 1, 32}, []byte{0x1e, 8, 0x46, 2, 120, 1, 0, 32}},
		{Timing{144, 10, 0x123}, []byte{0x1e, 8, 0x46, 2, 144, 10, 1, 0x23}},
		{Timing{255, 255, 65535}, []byte{0x1e, 8, 0x46, 2, 255, 255, 255, 255}},
	} {
		opt := tc.timing.option(base)
		if !bytes.Equal(opt, tc.want) {
			t.Fatalf("option % x, want % x", opt, tc.want)
		}
		event, ok := decodeEvent(protocolUDP, opt[2:])
		if !ok || event.Data != note || event.Timing == nil || *event.Timing != tc.timing {
			t.Fatalf("decode % x: %+v, ok=%v", opt, event, ok)
		}
	}
	if event, ok := decodeEvent(protocolUDP, base[2:]); !ok || event.Timing != nil || event.Data != note {
		t.Fatal("4-byte note no longer decodes")
	}
}

func TestInvalidScoreTiming(t *testing.T) {
	for _, timing := range []Timing{{0, 0, 0}, {256, 0, 0}, {120, 256, 32}, {120, 1, 65536}, {120, 0, 1}, {120, 1, 0}} {
		if timing.Validate() == nil {
			t.Errorf("accepted %+v", timing)
		}
	}
	for _, raw := range [][]byte{
		{0x46, 2, 0, 0, 0, 0},
		{0x46, 2, 120, 0, 0, 1},
		{0x46, 2, 120, 1, 0, 0},
		append([]byte{0x46, 2}, make([]byte, 20)...),
	} {
		if _, ok := decodeEvent(protocolUDP, raw); ok {
			t.Errorf("accepted % x", raw)
		}
	}
}
