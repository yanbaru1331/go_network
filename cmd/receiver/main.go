package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/signal"
	"runtime"
	"time"

	"go_network/internal/music"
	"go_network/internal/packet"
)

type trafficOptions struct {
	enabled bool
	muted   bool
}

func run(ctx context.Context, device string, play bool, traffic trafficOptions) error {
	if !play {
		return receive(ctx, device, traffic, nil)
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

	receiveErr := receive(ctx, device, traffic, player)
	cancel()
	playErr := <-played
	if receiveErr != nil && !errors.Is(receiveErr, context.Canceled) {
		return receiveErr
	}
	return playErr
}

func receive(ctx context.Context, device string, traffic trafficOptions, player *music.Player) error {
	current := performance{muteTraffic: traffic.muted}
	var limiter trafficLimiter
	return packet.Receive(ctx, device, func(event packet.Event) error {
		if event.FromTraffic && (!traffic.enabled || !limiter.allow(event.Protocol, time.Now())) {
			return nil
		}
		if player != nil {
			if err := current.push(player, event); err != nil {
				log.Printf("skipped protocol %d: %v", event.Protocol, err)
				return nil
			}
		}
		printNote(event)
		return nil
	})
}

// 通常通信の音は 120 BPM の十六分音符 (125 ms)。同じ音が溜まらないよう間引く。
type trafficLimiter [256]time.Time

func (next *trafficLimiter) allow(protocol byte, now time.Time) bool {
	if now.Before(next[protocol]) {
		return false
	}
	next[protocol] = now.Add(150 * time.Millisecond)
	return true
}

type performance struct {
	muteTraffic bool
	bpm         int
	melody      *music.Melody
}

func (p *performance) push(player *music.Player, event packet.Event) error {
	if event.FromTraffic {
		if p.muteTraffic {
			return nil
		}
		// 0 は sender の単音用。通常通信は音名ごとに別トラックで鳴らす。
		return player.Enqueue(1+int(event.Data.Pitch), event.Data)
	}
	t := event.Timing
	if t == nil {
		return player.Enqueue(0, event.Data)
	}
	if t.Seq != 0 {
		if p.melody == nil {
			return errors.New("waiting for seq=0")
		}
		if t.BPM != p.bpm {
			return music.ErrConflict
		}
		return p.melody.Push(t.Seq, t.Tick, event.Data)
	}
	// 曲末は送られない。最大開始tickに付点全音符と付点全休符の計12拍を
	// 足した位置まで欠落区間を無音で進め、次のSeq=0でいつでも切り替える。
	const latestEnd = math.MaxUint16 + 12*music.TicksPerBeat
	m, err := music.NewMelody(t.BPM, latestEnd)
	if err != nil {
		return err
	}
	if err := m.Push(t.Seq, t.Tick, event.Data); err != nil {
		return err
	}
	if err := player.SetMelody(m); err != nil {
		return err
	}
	p.bpm, p.melody = t.BPM, m
	return nil
}

func printNote(event packet.Event) {
	if event.FromTraffic {
		fmt.Print("[traffic] ")
	}
	if t := event.Timing; t != nil {
		fmt.Printf("BPM=%d seq=%d tick=%d ", t.BPM, t.Seq, t.Tick)
	}
	fmt.Printf("Protocol: %d, Music Data: %+v\n", event.Protocol, event.Data)
}

func main() {
	defaultDevice := "lo"
	if runtime.GOOS == "darwin" {
		defaultDevice = "lo0"
	}
	device := flag.String("iface", defaultDevice, "受信するネットワークインターフェース名 (例: eth0, en0)")
	var traffic trafficOptions
	flag.BoolVar(&traffic.enabled, "traffic", true, "IPv4 オプションのない通常通信もログと再生の対象にする")
	flag.BoolVar(&traffic.muted, "mute-traffic", false, "IPv4 オプションのない通常通信のログを残して音だけを消す")
	play := flag.Bool("play", runtime.GOOS == "darwin", "受信した音符を再生する")
	flag.Parse()
	if *device == "" || flag.NArg() != 0 {
		log.Fatal("受信インターフェースは -iface <名前> で指定してください")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *device, *play, traffic); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
