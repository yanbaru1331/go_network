package packet

import (
	"bytes"
	"encoding/binary"
	"testing"

	"go_network/internal/music"
)

func TestParseOptions(t *testing.T) {
	for _, tc := range []struct {
		name          string
		options, want []byte
	}{
		{"none", nil, nil},
		{"missing length", []byte{30}, nil},
		{"zero length", []byte{30, 0}, nil},
		{"short length", []byte{30, 1}, nil},
		{"empty data", []byte{30, 2, 0, 0}, nil},
		{"truncated", []byte{30, 5, 1, 2}, nil},
		{"different type", []byte{7, 4, 1, 2}, nil},
		{"not first", []byte{1, 30, 3, 42}, nil},
		{"padding", []byte{30, 3, 42, 0}, []byte{42}},
		{"two bytes", []byte{30, 4, 0xab, 0xcd}, []byte{0xab, 0xcd}},
		{"longer with trailing option", []byte{30, 5, 1, 2, 3, 1, 0, 0}, []byte{1, 2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseOptions(tc.options)
			if ok != (tc.want != nil) || !bytes.Equal(got, tc.want) {
				t.Fatalf("got % x, ok=%t, want % x", got, ok, tc.want)
			}
		})
	}
}

func TestDecodePacket(t *testing.T) {
	// Ethernet + IPv4 (IHL=6) + 4バイトのオプション + UDPヘッダー
	frame := make([]byte, 14+24+8)
	frame[12] = 0x08
	ip := frame[14:]
	ip[0], ip[3], ip[9] = 0x46, 32, 17
	copy(ip[20:], []byte{30, 4, 0xab, 0xcd, 0xff, 0xff})

	protocol, data, ok := decodePacket(frame)
	if !ok || protocol != 17 || !bytes.Equal(data, []byte{0xab, 0xcd}) {
		t.Fatalf("protocol=%d data=% x ok=%t", protocol, data, ok)
	}

	for n := range len(frame) {
		if _, _, ok := decodePacket(frame[:n]); ok {
			t.Errorf("accepted truncated frame of %d bytes", n)
		}
	}
	for _, tc := range []struct {
		name  string
		index int
		value byte
	}{
		{"not IPv4", 12, 0x86},
		{"wrong version", 14, 0x66},
		{"short IHL", 14, 0x44},
		{"oversized IHL", 14, 0x4f},
		{"total length below IHL", 17, 20},
		{"option extends into payload", 35, 5},
	} {
		bad := bytes.Clone(frame)
		bad[tc.index] = tc.value
		if _, _, ok := decodePacket(bad); ok {
			t.Errorf("accepted %s", tc.name)
		}
	}
}

func TestTrafficWithoutIPv4Options(t *testing.T) {
	frame := make([]byte, 14+20+20)
	frame[12] = 0x08
	ip := frame[14:]
	ip[0], ip[3] = 0x45, 40
	// ペイロードが音符オプションと同じバイト列でも音符として解釈しない。
	copy(ip[20:], []byte{30, 4, 0x46, 2})
	for _, tc := range []struct {
		protocol byte
		pitch    music.Pitch
	}{
		{6, music.Do}, {17, music.Re}, {1, music.Mi}, {2, music.Fa},
		{47, music.Sol}, {89, music.La}, {132, music.Si},
	} {
		ip[9] = tc.protocol
		protocol, raw, ok := decodePacket(frame)
		if !ok || protocol != tc.protocol || raw != nil {
			t.Fatalf("protocol=%d raw=% x ok=%t", protocol, raw, ok)
		}
		event, ok := decodeEvent(protocol, raw)
		want := music.Data{Pitch: tc.pitch, Octave: 4, NoteDuration: music.Sixteenth, Dynamics: music.MezzoPiano}
		if !ok || !event.FromTraffic || event.Protocol != protocol || event.Data != want || event.Timing != nil {
			t.Errorf("unexpected traffic event: %+v, ok=%t", event, ok)
		}
	}
	if _, ok := decodeEvent(253, nil); ok {
		t.Error("unknown protocol interpreted as traffic note")
	}
}

func TestDecodeLoopback(t *testing.T) {
	frame := make([]byte, 4+24)
	binary.NativeEndian.PutUint32(frame, 2)
	ip := frame[4:]
	ip[0], ip[3], ip[9] = 0x46, 24, 17
	copy(ip[20:], []byte{30, 4, 0x46, 0x02})
	protocol, data, ok := decodeLoopback(frame)
	if !ok || protocol != 17 || !bytes.Equal(data, []byte{0x46, 0x02}) {
		t.Fatalf("protocol=%d data=% x ok=%t", protocol, data, ok)
	}
	if _, _, ok := decodeLoopback(frame[:3]); ok {
		t.Error("accepted truncated loopback header")
	}
	binary.NativeEndian.PutUint32(frame, 30)
	if _, _, ok := decodeLoopback(frame); ok {
		t.Error("accepted IPv6 address family")
	}
}

func TestPitchFromIPv4Protocol(t *testing.T) {
	frame := make([]byte, 14+24)
	frame[12] = 0x08
	ip := frame[14:]
	ip[0], ip[3] = 0x46, 24
	// 付点四分音符 + 付点八分休符、オクターブ4、シャープ、mf。
	copy(ip[20:], []byte{30, 4, 0x47, 0x96})
	for _, tc := range []struct {
		protocol byte
		pitch    music.Pitch
	}{
		{6, music.Do}, {17, music.Re}, {1, music.Mi}, {2, music.Fa},
		{47, music.Sol}, {89, music.La}, {132, music.Si},
	} {
		ip[9] = tc.protocol
		protocol, raw, ok := decodePacket(frame)
		if !ok {
			t.Fatalf("failed to decode protocol %d", tc.protocol)
		}
		got, ok := convert(protocol, raw)
		want := music.Data{
			Pitch: tc.pitch, Octave: 4, NoteDuration: music.Quarter, NoteDotted: true,
			RestDuration: music.Eighth, RestDotted: true, Accidental: music.Sharp, Dynamics: music.MezzoForte,
		}
		if !ok || got != want {
			t.Errorf("protocol %d: got %+v, ok=%t, want %+v", tc.protocol, got, ok, want)
		}
	}
}

func TestConvert(t *testing.T) {
	for _, tc := range []struct {
		raw  []byte
		want music.Data
	}{
		{[]byte{0, 0x60}, music.Data{RestDuration: music.Quarter}},
		{[]byte{0x46, 0x0b}, music.Data{Octave: 4, NoteDuration: music.Quarter, Accidental: music.Flat, Dynamics: music.Forte}},
		{[]byte{0x9f, 0xe0}, music.Data{Octave: 9, NoteDuration: music.SixtyFourth, NoteDotted: true, RestDuration: music.SixtyFourth}},
		{[]byte{0x42, 0x31}, music.Data{Octave: 4, NoteDuration: music.Whole, RestDuration: music.Whole, RestDotted: true, Dynamics: music.MezzoPiano}},
	} {
		got, ok := convert(6, tc.raw)
		if !ok || got != tc.want {
			t.Errorf("% x: got %+v, ok=%t, want %+v", tc.raw, got, ok, tc.want)
		}
	}
}

func TestRejectInvalidMusic(t *testing.T) {
	if _, ok := convert(253, []byte{0x46, 0}); ok {
		t.Error("unknown protocol interpreted as a note")
	}
	for _, raw := range [][]byte{nil, {0x46}, {0x46, 0, 0}, {0, 0}, {0xa6, 0}, {0x46, 0x0c}} {
		if _, ok := convert(6, raw); ok {
			t.Errorf("accepted invalid music data % x", raw)
		}
	}
}
