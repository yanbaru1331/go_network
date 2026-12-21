package music

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"sync"
	"testing"
)

func player(t *testing.T, bpm int) *Player {
	t.Helper()
	p, err := NewPlayer(bpm)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func enqueue(t *testing.T, p *Player, track int, notes ...Data) {
	t.Helper()
	if err := p.Enqueue(track, notes...); err != nil {
		t.Fatal(err)
	}
}

func render(t *testing.T, p *Player) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := p.Render(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestPitch(t *testing.T) {
	for i, want := range []float64{261.626, 293.665, 329.628, 349.228, 391.995, 440, 493.883} {
		hz, err := Pitch(i).Frequency(4, Natural)
		if err != nil || math.Abs(hz-want) > .001 {
			t.Errorf("pitch %d: %v %v", i, hz, err)
		}
	}
	a, _ := Do.Frequency(5, Sharp)
	b, _ := Re.Frequency(5, Flat)
	if a != b || math.Abs(a-554.365) > .001 {
		t.Fatalf("C#5=%f Db5=%f", a, b)
	}
}

func TestNoteThenRest(t *testing.T) {
	p := player(t, 120)
	enqueue(t, p, 0, Data{Pitch: La, Octave: 4, NoteDuration: Quarter, RestDuration: Eighth, RestDotted: true},
		Data{Pitch: Do, Octave: 5, NoteDuration: SixtyFourth, NoteDotted: true})
	pcm := render(t, p)
	// 0.5s 発音 + 0.375s 休符 + 付点64分音符
	if got := len(pcm) / 2; got != 24000+18000+2250 {
		t.Fatalf("%d frames", got)
	}
	silent := func(b []byte) bool { return bytes.Equal(b, make([]byte, len(b))) }
	if silent(pcm[:48000]) || !silent(pcm[48000:84000]) || silent(pcm[84000:]) {
		t.Fatal("unexpected rest position")
	}
	crossings := 0
	for i := 2; i < 48000; i += 2 {
		if int16(binary.LittleEndian.Uint16(pcm[i-2:])) <= 0 && int16(binary.LittleEndian.Uint16(pcm[i:])) > 0 {
			crossings++
		}
	}
	if crossings != 220 {
		t.Fatalf("A4: %d cycles in half a second", crossings)
	}
}

func TestParallelTracks(t *testing.T) {
	a := Data{Pitch: Do, Octave: 4, NoteDuration: Quarter}
	b := Data{Pitch: Mi, Octave: 4, NoteDuration: Quarter}
	alone := player(t, 120)
	enqueue(t, alone, 0, a, a)
	ref := render(t, alone)
	p := player(t, 120)
	enqueue(t, p, 0, a, a)
	enqueue(t, p, 1, Data{RestDuration: Quarter}, b)
	got := render(t, p)
	if len(got) != len(ref) || !bytes.Equal(got[:48000], ref[:48000]) || bytes.Equal(got[48000:], ref[48000:]) {
		t.Fatal("second voice must overlap only in the second beat")
	}
}

func TestTimingRemainder(t *testing.T) {
	p := player(t, 137)
	for i := 0; i < 200; i++ {
		enqueue(t, p, 0, Data{RestDuration: SixtyFourth, RestDotted: true})
	}
	got := render(t, p)
	if len(got)/2 != 200*3*60*SampleRate/(137*32) || !bytes.Equal(got, make([]byte, len(got))) {
		t.Fatal("rests drifted or produced audio")
	}
}

func TestQueueValidation(t *testing.T) {
	if _, err := NewPlayer(0); err == nil {
		t.Fatal("accepted zero BPM")
	}
	p := player(t, 120)
	a := Data{Pitch: La, Octave: 4, NoteDuration: Quarter}
	for _, bad := range []Data{{}, {NoteDuration: 8}, {RestDuration: 8}, {Pitch: 7, NoteDuration: Quarter}, {Octave: 10, NoteDuration: Quarter}, {Accidental: 3, NoteDuration: Quarter}, {Dynamics: 4, NoteDuration: Quarter}} {
		if err := p.Enqueue(0, a, bad); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	if err := p.Enqueue(MaxTracks, a); err == nil {
		t.Fatal("invalid track")
	}
	for i := 0; i < QueueSize; i++ {
		enqueue(t, p, 0, Data{RestDuration: SixtyFourth})
	}
	if err := p.Enqueue(0, a); !errors.Is(err, ErrQueueFull) {
		t.Fatal(err)
	}
	p.Finish()
	if err := p.Enqueue(1, a); !errors.Is(err, ErrFinished) {
		t.Fatal(err)
	}
	if len(render(t, p))/2 != QueueSize*1500 {
		t.Fatal("unexpected drained length")
	}
	if err := p.Render(io.Discard); !errors.Is(err, ErrStarted) {
		t.Fatal(err)
	}
}

func TestConcurrentProducers(t *testing.T) {
	p := player(t, 180)
	var wg sync.WaitGroup
	for i := 0; i < MaxTracks; i++ {
		wg.Go(func() {
			for j := 0; j < 40; j++ {
				if err := p.Enqueue(i, Data{Pitch: Pitch(j % 7), Octave: 4, NoteDuration: SixtyFourth}); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Go(func() {
		var buf [blockSize]float64
		for i := 0; i < 40; i++ {
			p.mix(buf[:])
		}
	})
	wg.Wait()
	if n := len(render(t, p)) / 2; n < 40000-40*blockSize || n > 40000 {
		t.Fatalf("lost or duplicated notes: %d frames", n)
	}
}

func TestPlayCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := player(t, 120).Play(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
