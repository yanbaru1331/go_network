package main

import (
	"flag"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"go_network/internal/music"
	"go_network/internal/packet"
)

func main() {
	names := []string{"do", "re", "mi", "fa", "sol", "la", "si"}
	name := flag.String("note", "re", "送信する音名 ("+strings.Join(names, ", ")+")")
	scale := flag.Bool("scale", false, "ドレミファソラシドを120 BPMで送信する")
	path := flag.String("score", "", "JSON 楽譜を曲の BPM で送信する")
	flag.Parse()
	if flag.NArg() != 0 || flag.NFlag() > 1 {
		log.Fatal("use -note <name>, -scale or -score <file>")
	}
	if *path != "" {
		if err := sendScore(*path, packet.SendTimed); err != nil {
			log.Fatal(err)
		}
		return
	}

	if *scale {
		next := time.Now()
		for pitch := music.Do; pitch <= music.Si; pitch++ {
			send(pitch, 4)
			next = next.Add(500 * time.Millisecond)
			time.Sleep(time.Until(next))
		}
		send(music.Do, 5)
		return
	}
	pitch := slices.Index(names, strings.ToLower(*name))
	if pitch < 0 {
		log.Fatalf("unknown note %q (choose %s)", *name, strings.Join(names, ", "))
	}
	send(music.Pitch(pitch), 4)
}

func send(pitch music.Pitch, octave byte) {
	note := music.Data{
		Pitch: pitch, Octave: octave,
		NoteDuration: music.Quarter, Dynamics: music.MezzoForte,
	}
	if err := packet.Send(note); err != nil {
		log.Fatalf("pitch %d: %v", pitch, err)
	}
	fmt.Printf("Sent %c%d to 127.0.0.1, Music Data: %+v\n", "CDEFGAB"[pitch], octave, note)
}
