//go:build cgo

package packet

import (
	"bytes"
	"encoding/binary"
	"testing"

	"go_network/internal/music"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

func TestCaptureFilter(t *testing.T) {
	// IPv4 (IHL=7) + 空のUDPデータグラム。
	ip := make([]byte, 28+8)
	ip[0], ip[3], ip[9] = 0x47, 36, protocolUDP
	copy(ip[20:], []byte{0x1e, 8, 0x46, 2, 120, 1, 0, 32})
	ip[33] = 8

	loopback := binary.NativeEndian.AppendUint32(nil, 2)
	ethernet := binary.BigEndian.AppendUint16(make([]byte, 12), 0x0800)
	for _, tc := range []struct {
		link   layers.LinkType
		header []byte
	}{
		{layers.LinkTypeNull, loopback},
		{layers.LinkTypeEthernet, ethernet},
	} {
		t.Run(tc.link.String(), func(t *testing.T) {
			filter, err := pcap.NewBPF(tc.link, 14+65535, captureFilter)
			if err != nil {
				t.Fatal(err)
			}
			frame := append(tc.header, ip...)
			info := gopacket.CaptureInfo{CaptureLength: len(frame), Length: len(frame)}
			if !filter.Matches(info, frame) {
				t.Fatal("filter dropped the 8-byte score option")
			}
			decode := frameDecoder(tc.link)
			if decode == nil {
				t.Fatal("missing frame decoder")
			}
			protocol, raw, ok := decode(frame)
			if !ok {
				t.Fatal("failed to decode score frame")
			}
			event, ok := decodeEvent(protocol, raw)
			if !ok || event.FromTraffic || event.Timing == nil || *event.Timing != (Timing{120, 1, 32}) || event.Data.Pitch != music.Re {
				t.Fatalf("unexpected event: %+v", event)
			}

			// 同じリンクでオプションなしの通常通信も受信できる。
			frame[len(tc.header)] = 0x45
			if !filter.Matches(info, frame) {
				t.Fatal("filter dropped ordinary IPv4 traffic")
			}
			protocol, raw, ok = decode(frame)
			if !ok || raw != nil || protocol != protocolUDP {
				t.Fatalf("unexpected traffic: protocol=%d raw=% x ok=%t", protocol, raw, ok)
			}
		})
	}
}

func TestLoopbackMusicFilter(t *testing.T) {
	filter, err := pcap.NewBPF(layers.LinkTypeNull, 65539, musicFilter)
	if err != nil {
		t.Fatal(err)
	}
	note := music.Data{Pitch: music.Re, Octave: 4, NoteDuration: music.Quarter, Dynamics: music.MezzoForte}
	option, err := encodeOption(note)
	if err != nil {
		t.Fatal(err)
	}
	// lo0 の DLT_NULL + IPv4 + 音情報 + 空の UDP データグラム。
	frame := make([]byte, 4+24+8)
	binary.NativeEndian.PutUint32(frame, 2)
	ip := frame[4:]
	ip[0], ip[3], ip[9] = 0x46, 32, protocolUDP
	copy(ip[20:], option[:])
	ip[29] = 8
	info := gopacket.CaptureInfo{CaptureLength: len(frame), Length: len(frame)}
	if !filter.Matches(info, frame) {
		t.Fatal("filter dropped the note")
	}
	for _, tc := range []struct{ offset, value int }{{0, 0x45}, {20, 7}, {21, 3}} {
		bad := bytes.Clone(frame)
		bad[4+tc.offset] = byte(tc.value)
		if filter.Matches(info, bad) {
			t.Errorf("filter accepted ip[%d] = %d", tc.offset, tc.value)
		}
	}

	protocol, raw, ok := decodeLoopback(frame)
	if !ok {
		t.Fatal("failed to decode loopback frame")
	}
	got, ok := convert(protocol, raw)
	if !ok || got != note {
		t.Fatalf("decoded %+v, ok=%t, want %+v", got, ok, note)
	}
	player, err := music.NewPlayer(120)
	if err != nil {
		t.Fatal(err)
	}
	if err := player.Enqueue(0, got); err != nil {
		t.Fatal(err)
	}
	var pcm bytes.Buffer
	if err := player.Render(&pcm); err != nil {
		t.Fatal(err)
	}
	// 120 BPM の四分音符は 0.5 秒。モノラル16ビット。
	if pcm.Len() != music.SampleRate/2*2 || len(bytes.Trim(pcm.Bytes(), "\x00")) == 0 {
		t.Fatalf("expected half a second of audible PCM, got %d bytes", pcm.Len())
	}
}
