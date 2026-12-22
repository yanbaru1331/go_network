package main

import (
	"fmt"
	"log"

	"go_network/internal/music"
	"go_network/internal/packet"
)

func main() {
	note := music.Data{
		Pitch: music.Re, Octave: 4,
		NoteDuration: music.Quarter, Dynamics: music.MezzoForte,
	}
	if err := packet.SendUDP(note); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Sent UDP to 127.0.0.1, Music Data: %+v\n", note)
}
