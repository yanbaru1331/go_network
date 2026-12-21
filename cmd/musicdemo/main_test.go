package main

import (
	"bytes"
	"encoding/binary"
	"testing"

	"go_network/internal/music"
)

func TestDemoWAV(t *testing.T) {
	p, err := music.NewPlayer(120)
	if err != nil {
		t.Fatal(err)
	}
	if err := score(p); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := writeWAV(&out, p); err != nil {
		t.Fatal(err)
	}
	data := out.Bytes()
	const length = 15 * music.SampleRate // 15 beats, 0.5s per beat, 2 bytes per frame
	if len(data) != 44+length || string(data[:4]) != "RIFF" || string(data[8:16]) != "WAVEfmt " ||
		binary.LittleEndian.Uint32(data[24:]) != music.SampleRate || string(data[36:40]) != "data" ||
		binary.LittleEndian.Uint32(data[40:]) != length {
		t.Fatal("invalid WAV header or length")
	}
	pcm := data[44:]
	blank := make([]byte, music.SampleRate)
	if !bytes.Equal(pcm[4*music.SampleRate:5*music.SampleRate], blank) ||
		bytes.Equal(pcm[5*music.SampleRate:6*music.SampleRate], blank) {
		t.Fatal("expected one beat of silence after the scale, then music")
	}
}
