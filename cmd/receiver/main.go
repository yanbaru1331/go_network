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
		return packet.Receive(ctx, func(protocol byte, note music.Data) error {
			printNote(protocol, note)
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

	receiveErr := packet.Receive(ctx, func(protocol byte, note music.Data) error {
		err := player.Enqueue(0, note)
		if errors.Is(err, music.ErrQueueFull) {
			log.Print(err)
			return nil
		}
		if errors.Is(err, music.ErrFinished) {
			return context.Canceled
		}
		if err != nil {
			return err
		}
		printNote(protocol, note)
		return nil
	})
	cancel()
	playErr := <-played
	if receiveErr != nil && !errors.Is(receiveErr, context.Canceled) {
		return receiveErr
	}
	return playErr
}

func printNote(protocol byte, note music.Data) {
	fmt.Printf("Protocol: %d, Music Data: %+v\n", protocol, note)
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
