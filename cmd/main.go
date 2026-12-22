package main

import (
	"log"

	"go_network/internal/packet"
)

func main() {
	if err := packet.Receive(); err != nil {
		log.Fatal(err)
	}
}
