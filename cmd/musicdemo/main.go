// Command musicdemo plays a short score without the network receiver.
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"

	"go_network/internal/music"
)

func score(p *music.Player) error {
	tone := func(pitch music.Pitch, octave uint8, d music.Duration) music.Data {
		return music.Data{Pitch: pitch, Octave: octave, NoteDuration: d, Dynamics: music.MezzoForte}
	}
	// ドレミファソラシド。高いドのあと全パートが1拍休む。
	var melody []music.Data
	for pitch := music.Do; pitch <= music.Si; pitch++ {
		melody = append(melody, tone(pitch, 4, music.Eighth))
	}
	high := tone(music.Do, 5, music.Eighth)
	high.RestDuration = music.Quarter
	dotted := tone(music.Sol, 4, music.Quarter)
	dotted.NoteDotted = true
	short := tone(music.Do, 5, music.Eighth)
	short.RestDuration = music.Eighth
	melody = append(melody, high,
		dotted, tone(music.Mi, 4, music.Eighth), short, tone(music.Sol, 4, music.Quarter),
		tone(music.La, 4, music.Quarter), tone(music.Fa, 4, music.Eighth), tone(music.La, 4, music.Eighth),
		tone(music.Si, 4, music.Quarter), tone(music.Re, 5, music.Quarter),
		tone(music.Do, 5, music.Half))
	if err := p.Enqueue(0, melody...); err != nil {
		return err
	}

	// 伴奏は5拍待ってから、旋律と同じクロックで開始する。
	for i, pitches := range [][]music.Pitch{
		{music.Do, music.Mi, music.Fa, music.Sol, music.Do},
		{music.Sol, music.Sol, music.La, music.Si, music.Sol},
		{music.Mi, music.Do, music.Do, music.Re, music.Mi},
	} {
		part := []music.Data{{RestDuration: music.Whole}, {RestDuration: music.Quarter}}
		for _, pitch := range pitches {
			octave := uint8(3)
			if i == 2 {
				octave = 4
			}
			n := tone(pitch, octave, music.Half)
			n.Dynamics = music.Piano
			part = append(part, n)
		}
		if err := p.Enqueue(i+1, part...); err != nil {
			return err
		}
	}
	return nil
}

// writeWAV renders the original short demo, whose length is not known up front.
func writeWAV(w io.Writer, p *music.Player) error {
	var pcm bytes.Buffer
	if err := p.Render(&pcm); err != nil {
		return err
	}
	if err := writeHeader(w, int64(pcm.Len())); err != nil {
		return err
	}
	_, err := pcm.WriteTo(w)
	return err
}

func writeHeader(w io.Writer, length int64) error {
	if length < 0 || length > 1<<32-1-36 {
		return fmt.Errorf("score too long for WAV")
	}
	header := struct {
		RIFF             [4]byte
		Size             uint32
		WaveFormat       [8]byte
		FormatSize       uint32
		Format, Channels uint16
		Rate, ByteRate   uint32
		Align, Bits      uint16
		Data             [4]byte
		Length           uint32
	}{
		[4]byte([]byte("RIFF")), uint32(36 + length), [8]byte([]byte("WAVEfmt ")),
		16, 1, 1, music.SampleRate, 2 * music.SampleRate, 2, 16,
		[4]byte([]byte("data")), uint32(length),
	}
	return binary.Write(w, binary.LittleEndian, header)
}

func run() error {
	bpm := flag.Int("bpm", 120, "quarter notes per minute")
	wav := flag.Bool("wav", false, "write a WAV file to stdout instead of playing")
	path := flag.String("score", "", "single melody JSON file (uses the file BPM)")
	events := flag.Bool("events", false, "print the parsed score with seq and tick")
	flag.Parse()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if *events && (*path == "" || *wav) {
		return fmt.Errorf("use -events with -score only")
	}
	if *wav {
		if info, err := os.Stdout.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			return fmt.Errorf("redirect WAV output: -wav > demo.wav")
		}
	}
	if *path != "" {
		return runMelody(ctx, *path, *wav, *events)
	}
	p, err := music.NewPlayer(*bpm)
	if err != nil {
		return err
	}
	if err := score(p); err != nil {
		return err
	}
	if *wav {
		return writeWAV(os.Stdout, p)
	}
	p.Finish()
	return p.Play(ctx)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
