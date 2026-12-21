package music

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync"
	"testing"
)

func melody(t *testing.T, bpm int, end uint32) *Melody {
	t.Helper()
	m, err := NewMelody(bpm, end)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func push(t *testing.T, m *Melody, seq, tick uint32, d Data) {
	t.Helper()
	if err := m.Push(seq, tick, d); err != nil {
		t.Fatal(err)
	}
}

func TestMelodyReordered(t *testing.T) {
	// 137 BPM: rounded block boundaries cannot be used as note boundaries.
	m := melody(t, 137, 10)
	a := Data{Pitch: Do, Octave: 4, NoteDuration: SixtyFourth, RestDuration: SixtyFourth}
	b := Data{Pitch: Re, Octave: 4, NoteDuration: ThirtySecond}
	c := Data{Pitch: Mi, Octave: 4, NoteDuration: SixtyFourth}
	push(t, m, 0, 0, a)
	push(t, m, 2, 8, c)
	push(t, m, 2, 8, c)
	push(t, m, 1, 4, b)
	if err := m.Push(1, 4, c); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	got, err := io.ReadAll(&pcmStream{mix: m.mix})
	if err != nil {
		t.Fatal(err)
	}
	ref := player(t, 137)
	enqueue(t, ref, 0, a, b, c)
	if !bytes.Equal(got, render(t, ref)) {
		t.Fatal("reordering or duplicate changed audio")
	}
}

func TestMelodyWindowAndLoss(t *testing.T) {
	m := melody(t, 120, 128)
	a := Data{Pitch: La, Octave: 4, NoteDuration: Quarter}
	buf := make([]float64, SampleRate/2)
	// Idle frames do not count towards the melody timeline.
	m.mix(buf)
	push(t, m, 0, 0, a)
	if m.mix(buf) != 24000 || buf[300] == 0 {
		t.Fatal("initial note delayed")
	}
	if err := m.Push(2, 64, a); !errors.Is(err, ErrEarly) {
		t.Fatal(err)
	}
	m.mix(buf[:16800])
	push(t, m, 2, 64, a) // exactly 150 ms ahead
	if err := m.Push(1, 32, a); !errors.Is(err, ErrLate) {
		t.Fatal(err)
	}
	// Seq 1 and seq 3 are lost. Both slots stay silent.
	m.mix(buf[16800:])
	for _, v := range buf {
		if v != 0 {
			t.Fatal("missing note filled")
		}
	}
	if m.mix(buf) != 24000 || buf[300] == 0 {
		t.Fatal("next note shifted")
	}
	if m.mix(buf) != 24000 || m.mix(buf) != 0 {
		t.Fatal("endTick ignored")
	}
	if err := m.Push(3, 96, a); !errors.Is(err, ErrFinished) {
		t.Fatal(err)
	}
}

func TestMelodyJoinAndRest(t *testing.T) {
	m := melody(t, 120, 42)
	a := Data{Pitch: La, Octave: 4, NoteDuration: SixtyFourth}
	if err := m.Push(0, ^uint32(0), a); err == nil {
		t.Fatal("tick overflow")
	}
	push(t, m, 5, 38, Data{RestDuration: SixtyFourth})
	if err := m.Push(4, 36, a); !errors.Is(err, ErrLate) {
		t.Fatal(err)
	}
	if err := m.Push(6, 39, a); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	push(t, m, 6, 40, a)
	buf := make([]float64, 3000)
	if m.mix(buf) != 3000 || buf[300] != 0 || buf[1800] == 0 {
		t.Fatal("bad rest or join")
	}
}

func TestMelodyConcurrent(t *testing.T) {
	m := melody(t, 120, 8)
	a := Data{Pitch: La, Octave: 4, NoteDuration: SixtyFourth}
	push(t, m, 0, 0, a)
	var wg sync.WaitGroup
	for i := uint32(1); i <= 3; i++ {
		wg.Go(func() {
			if err := m.Push(i, 2*i, a); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Go(func() { m.mix(make([]float64, blockSize)) })
	wg.Wait()
	if m.mix(make([]float64, 6000)) != 6000-blockSize {
		t.Fatal("incorrect number of frames")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := melody(t, 120, 8).Play(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
