package main

import (
	"errors"
	"testing"
	"time"

	"go_network/internal/music"
	"go_network/internal/packet"
)

func TestTrafficLimiter(t *testing.T) {
	var limiter trafficLimiter
	now := time.Unix(1, 0)
	if !limiter.allow(6, now) || !limiter.allow(17, now) {
		t.Fatal("first packet of each protocol should pass")
	}
	if limiter.allow(6, now.Add(149*time.Millisecond)) {
		t.Fatal("allowed a burst of TCP packets")
	}
	if !limiter.allow(6, now.Add(150*time.Millisecond)) {
		t.Fatal("dropped packet after the interval")
	}
}

func TestSeqZeroStartsPerformance(t *testing.T) {
	player, err := music.NewPlayer(120)
	if err != nil {
		t.Fatal(err)
	}
	var p performance
	note := music.Data{Pitch: music.Do, Octave: 4, NoteDuration: music.SixtyFourth}
	push := func(bpm int, seq, tick uint32) error {
		return p.push(player, packet.Event{Data: note, Timing: &packet.Timing{BPM: bpm, Seq: seq, Tick: tick}})
	}
	if push(120, 1, 2) == nil || p.melody != nil {
		t.Fatal("started without seq=0")
	}
	if err := push(120, 0, 0); err != nil {
		t.Fatal(err)
	}
	first := p.melody
	if err := push(144, 1, 2); !errors.Is(err, music.ErrConflict) {
		t.Fatalf("BPM mismatch: %v", err)
	}
	for _, seq := range []uint32{2, 1, 1} {
		if err := push(120, seq, seq*2); err != nil || p.melody != first {
			t.Fatalf("continuation seq=%d: %v", seq, err)
		}
	}
	for _, bpm := range []int{120, 144} {
		previous := p.melody
		if err := push(bpm, 0, 0); err != nil || p.melody == previous || p.bpm != bpm {
			t.Fatalf("restart bpm=%d: %v", bpm, err)
		}
		if err := previous.Push(1, 2, note); !errors.Is(err, music.ErrFinished) {
			t.Fatalf("previous melody still playing: %v", err)
		}
	}
}
