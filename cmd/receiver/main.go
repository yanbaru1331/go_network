package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"

	"go_network/internal/music"
	"go_network/internal/packet"
)

func run(ctx context.Context, play bool) error {
	if !play {
		return packet.Receive(ctx, func(event packet.Event) error {
			printNote(event)
			return nil
		})
	}
	player, err := music.NewPlayer(120)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	played := make(chan error, 1)
	go func() {
		played <- player.Play(ctx)
		cancel()
	}()

	var current performance
	receiveErr := packet.Receive(ctx, func(event packet.Event) error {
		if err := current.push(player, event); err != nil {
			log.Printf("skipped protocol %d: %v", event.Protocol, err)
			return nil
		}
		printNote(event)
		return nil
	})
	cancel()
	playErr := <-played
	if receiveErr != nil && !errors.Is(receiveErr, context.Canceled) {
		return receiveErr
	}
	return playErr
}

type performance struct {
	timing packet.Timing
	melody *music.Melody
}

func (p *performance) push(player *music.Player, event packet.Event) error {
	t := event.Timing
	if t == nil {
		return player.Enqueue(0, event.Data)
	}
	// 同じ Mac から届く演奏開始時刻で新旧を区別し、終了した曲を再開しない。
	if t.ID < p.timing.ID {
		return music.ErrLate
	}
	if t.ID == p.timing.ID {
		if t.BPM != p.timing.BPM || t.EndTick != p.timing.EndTick {
			return music.ErrConflict
		}
		return p.melody.Push(t.Seq, t.Tick, event.Data)
	}
	m, err := music.NewMelody(t.BPM, t.EndTick)
	if err != nil {
		return err
	}
	if err := m.Push(t.Seq, t.Tick, event.Data); err != nil {
		return err
	}
	if err := player.SetMelody(m); err != nil {
		return err
	}
	p.timing, p.melody = *t, m
	return nil
}

func printNote(event packet.Event) {
	if t := event.Timing; t != nil {
		fmt.Printf("BPM=%d seq=%d tick=%d/%d ", t.BPM, t.Seq, t.Tick, t.EndTick)
	}
	fmt.Printf("Protocol: %d, Music Data: %+v\n", event.Protocol, event.Data)
}

func main() {
	play := flag.Bool("play", runtime.GOOS == "darwin", "受信した音符を再生する")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *play); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
