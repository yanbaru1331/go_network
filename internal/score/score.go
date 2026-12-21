// Package score converts a v1 JSON score to ordered events for go_network.
package score

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"go_network/internal/music"
)

type Score struct {
	Version int     `json:"version"`
	BPM     int     `json:"bpm"`
	EndTick uint32  `json:"endTick"`
	Events  []Event `json:"events"`
}

type Event struct {
	Seq  uint32     `json:"seq"`
	Tick uint32     `json:"tick"`
	Data music.Data `json:"data"`
}

type source struct {
	Version int     `json:"version"`
	BPM     int     `json:"bpm"`
	Events  []entry `json:"events"`
	Tracks  []struct {
		ID     *int    `json:"id"`
		Name   string  `json:"name"`
		Events []entry `json:"events"`
	} `json:"tracks"`
}

type entry struct {
	Note     *string `json:"note"`
	Duration *string `json:"duration"`
	Rest     *string `json:"rest"`
	Dynamics *string `json:"dynamics"`
}

// Parse validates the complete score before returning any events.
// 単音用の events と、以前の tracks が1本だけの楽譜を受け付ける。
func Parse(r io.Reader) (Score, error) {
	var src source
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&src); err != nil {
		return Score{}, err
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		return Score{}, fmt.Errorf("score: unexpected trailing input")
	}
	if src.Version != 1 || src.BPM < 1 || src.BPM > 1000 {
		return Score{}, fmt.Errorf("score: expected version 1 and bpm 1..1000")
	}
	if src.Tracks != nil {
		if src.Events != nil || len(src.Tracks) != 1 || src.Tracks[0].ID == nil || *src.Tracks[0].ID < 0 || *src.Tracks[0].ID >= music.MaxTracks {
			return Score{}, fmt.Errorf("score: specify events or exactly one valid track")
		}
		src.Events = src.Tracks[0].Events
	}
	if len(src.Events) == 0 || len(src.Events) > music.QueueSize {
		return Score{}, fmt.Errorf("score: expected 1..%d events", music.QueueSize)
	}
	out := Score{Version: src.Version, BPM: src.BPM}
	for i, raw := range src.Events {
		data, err := raw.convert()
		if err != nil {
			return Score{}, fmt.Errorf("events[%d]: %w", i, err)
		}
		span, err := data.Ticks()
		if err != nil {
			return Score{}, fmt.Errorf("events[%d]: %w", i, err)
		}
		out.Events = append(out.Events, Event{Seq: uint32(i), Tick: out.EndTick, Data: data})
		out.EndTick += span
	}
	return out, nil
}

func duration(value *string) (music.Duration, bool, error) {
	if value == nil {
		return music.None, false, nil
	}
	dotted := strings.HasSuffix(*value, ".")
	base := strings.TrimSuffix(*value, ".")
	for i, label := range [...]string{"1", "2", "4", "8", "16", "32", "64"} {
		if base == label {
			return music.Duration(i + 1), dotted, nil
		}
	}
	return 0, false, fmt.Errorf("invalid length %q", *value)
}

func (e entry) convert() (music.Data, error) {
	var d music.Data
	rest, dotted, err := duration(e.Rest)
	if err != nil {
		return d, fmt.Errorf("rest: %w", err)
	}
	d.RestDuration, d.RestDotted = rest, dotted
	if e.Note == nil {
		if rest == music.None || e.Duration != nil || e.Dynamics != nil {
			return d, fmt.Errorf("a rest-only event requires only rest")
		}
		return d, nil
	}
	length, dotted, err := duration(e.Duration)
	if err != nil {
		return d, fmt.Errorf("duration: %w", err)
	}
	if length == music.None {
		return d, fmt.Errorf("missing duration")
	}
	d.NoteDuration, d.NoteDotted = length, dotted
	s := *e.Note
	if len(s) < 2 || len(s) > 3 || s[len(s)-1] < '0' || s[len(s)-1] > '9' {
		return d, fmt.Errorf("invalid note %q", s)
	}
	pitch := strings.IndexByte("CDEFGAB", s[0])
	if pitch < 0 {
		return d, fmt.Errorf("invalid note %q", s)
	}
	d.Pitch, d.Octave = music.Pitch(pitch), s[len(s)-1]-'0'
	if len(s) == 3 {
		switch s[1] {
		case '#':
			d.Accidental = music.Sharp
		case 'b':
			d.Accidental = music.Flat
		default:
			return d, fmt.Errorf("invalid accidental in %q", s)
		}
	}
	d.Dynamics = music.MezzoForte
	if e.Dynamics != nil {
		v, ok := map[string]music.Dynamics{"p": music.Piano, "mp": music.MezzoPiano, "mf": music.MezzoForte, "f": music.Forte}[*e.Dynamics]
		if !ok {
			return d, fmt.Errorf("invalid dynamics %q", *e.Dynamics)
		}
		d.Dynamics = v
	}
	return d, nil
}
