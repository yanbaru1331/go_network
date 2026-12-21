package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"go_network/internal/music"
	sheet "go_network/internal/score"
)

func runMelody(ctx context.Context, path string, wav, events bool) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	s, err := sheet.Parse(f)
	if err != nil {
		return err
	}
	if events {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(s)
	}
	if wav {
		// WAV は待ち時間なしでレンダリングする。
		p, err := music.NewPlayer(s.BPM)
		if err != nil {
			return err
		}
		for _, e := range s.Events {
			if err := p.Enqueue(0, e.Data); err != nil {
				return err
			}
		}
		frames := int64(s.EndTick) * 60 * music.SampleRate / int64(s.BPM*music.TicksPerBeat)
		if err := writeHeader(os.Stdout, 2*frames); err != nil {
			return err
		}
		return p.Render(os.Stdout)
	}
	return streamDemo(ctx, s)
}

// streamDemo は送信側の50ms先行をローカルで再現する。
func streamDemo(ctx context.Context, s sheet.Score) error {
	m, err := music.NewMelody(s.BPM, s.EndTick)
	if err != nil {
		return err
	}
	first := s.Events[0]
	if err := m.Push(first.Seq, first.Tick, first.Data); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	start := time.Now()
	go func() { done <- m.Play(ctx) }()
	for _, e := range s.Events[1:] {
		due := time.Duration(e.Tick) * time.Minute / time.Duration(s.BPM*music.TicksPerBeat)
		select {
		case err := <-done:
			return err
		case <-time.After(time.Until(start.Add(due - 50*time.Millisecond))):
		}
		if err := m.Push(e.Seq, e.Tick, e.Data); err != nil {
			if errors.Is(err, music.ErrLate) || errors.Is(err, music.ErrEarly) {
				fmt.Fprintf(os.Stderr, "skipped seq=%d tick=%d: %v\n", e.Seq, e.Tick, err)
				continue
			}
			if errors.Is(err, music.ErrFinished) {
				return <-done
			}
			cancel()
			<-done
			return fmt.Errorf("seq=%d tick=%d: %w", e.Seq, e.Tick, err)
		}
	}
	return <-done
}
