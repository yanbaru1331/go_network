package packet

import (
	"testing"

	"go_network/internal/music"
)

func TestEncodeOption(t *testing.T) {
	for _, tc := range []struct {
		note music.Data
		want [4]byte
	}{
		{
			music.Data{Pitch: music.Re, Octave: 4, NoteDuration: music.Quarter, Dynamics: music.MezzoForte},
			[4]byte{30, 4, 0x46, 0x02},
		},
		{
			music.Data{
				Pitch: music.Re, Octave: 4, NoteDuration: music.Quarter, NoteDotted: true,
				RestDuration: music.Eighth, RestDotted: true, Accidental: music.Sharp, Dynamics: music.MezzoForte,
			},
			[4]byte{30, 4, 0x47, 0x96},
		},
		{
			music.Data{Pitch: music.Re, RestDuration: music.Quarter},
			[4]byte{30, 4, 0, 0x60},
		},
	} {
		option, err := encodeOption(tc.note)
		if err != nil || option != tc.want {
			t.Fatalf("encodeOption(%+v) = % x, %v, want % x", tc.note, option, err, tc.want)
		}
		if got, ok := convert(protocolUDP, option[2:]); !ok || got != tc.note {
			t.Errorf("round trip % x: got %+v, ok=%t, want %+v", option, got, ok, tc.note)
		}
	}
}

func TestEncodeOptionRejectsInvalidFields(t *testing.T) {
	for _, note := range []music.Data{
		{},
		{NoteDuration: music.Quarter, Octave: 10},
		{NoteDuration: 8},
		{NoteDuration: music.Quarter, RestDuration: 8},
		{NoteDuration: music.Quarter, Accidental: 3},
		{NoteDuration: music.Quarter, Dynamics: 4},
	} {
		if _, err := encodeOption(note); err == nil {
			t.Errorf("accepted %+v", note)
		}
	}
}

func TestSendUDPRejectsOtherPitch(t *testing.T) {
	if err := SendUDP(music.Data{Pitch: music.Do, NoteDuration: music.Quarter}); err == nil {
		t.Fatal("sent Do as Re")
	}
}
