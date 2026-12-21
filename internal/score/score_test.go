package score

import (
	"strings"
	"testing"

	"go_network/internal/music"
)

func TestMelodyTicks(t *testing.T) {
	s, err := Parse(strings.NewReader(`{"version":1,"bpm":120,"events":[
        {"note":"C5","duration":"4","rest":"8"},
        {"note":"Bb3","duration":"64.","dynamics":"mp"},
        {"rest":"8."},
        {"note":"F#4","duration":"4."}
    ]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Events) != 4 || s.EndTick != 123 {
		t.Fatal(s)
	}
	for i, tick := range []uint32{0, 48, 51, 75} {
		if e := s.Events[i]; e.Seq != uint32(i) || e.Tick != tick {
			t.Fatal(e)
		}
	}
	if s.Events[1].Data.Accidental != music.Flat || s.Events[3].Data.Accidental != music.Sharp {
		t.Fatal(s)
	}
}

func TestSingleTrack(t *testing.T) {
	_, err := Parse(strings.NewReader(`{"version":1,"bpm":120,"tracks":[{"id":0,"events":[{"rest":"4"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{
		`{"version":1,"bpm":120,"tracks":[{"id":0},{"id":1}]}`,
		`{"version":1,"bpm":120,"events":[{"note":"C4","duration":"4"},{"note":"H4","duration":"4"}]}`,
		`{"version":1,"bpm":120,"events":[{"note":"C4"}]}`,
		`{"version":1,"bpm":120,"events":[{"rest":"4.."}]}`,
		`{"version":1,"bpm":120,"events":[{"rest":"4","extra":1}]}`,
	} {
		if s, err := Parse(strings.NewReader(src)); err == nil || len(s.Events) > 0 {
			t.Fatal(src)
		}
	}
}
