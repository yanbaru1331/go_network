package packet

import (
	"encoding/binary"
	"net"
	"testing"

	"go_network/internal/music"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

func TestEncodeTCP(t *testing.T) {
	src := net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 49152}
	dst := net.TCPAddr{IP: net.IPv4(127, 0, 0, 2), Port: 49153}
	header, err := encodeTCP(src, dst)
	if err != nil {
		t.Fatal(err)
	}
	if len(header) != 20 {
		t.Fatalf("TCP header length = %d, want 20", len(header))
	}
	var tcp layers.TCP
	if err := tcp.DecodeFromBytes(header, gopacket.NilDecodeFeedback); err != nil {
		t.Fatal(err)
	}
	if int(tcp.SrcPort) != src.Port || int(tcp.DstPort) != dst.Port || tcp.DataOffset != 5 || header[13] != 0x02 {
		t.Fatalf("unexpected TCP SYN: % x", header)
	}

	// IPv4 疑似ヘッダーとチェックサムを含む TCP ヘッダーを独立に検算する。
	pseudo := append([]byte{}, src.IP.To4()...)
	pseudo = append(pseudo, dst.IP.To4()...)
	pseudo = append(pseudo, 0, 6, 0, byte(len(header)))
	var sum uint32
	for b := append(pseudo, header...); len(b) > 0; b = b[2:] {
		sum += uint32(binary.BigEndian.Uint16(b))
	}
	for sum > 0xffff {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	if sum != 0xffff {
		t.Fatalf("invalid TCP checksum: sum = %#x", sum)
	}
}

func TestTCPNoteLoopback(t *testing.T) {
	ip := net.IPv4(127, 0, 0, 1)
	header, err := encodeTCP(net.TCPAddr{IP: ip, Port: 49152}, net.TCPAddr{IP: ip, Port: 49153})
	if err != nil {
		t.Fatal(err)
	}
	note := music.Data{Pitch: music.Do, Octave: 4, NoteDuration: music.Quarter, Dynamics: music.MezzoForte}
	option, err := encodeOption(note)
	if err != nil {
		t.Fatal(err)
	}
	protocol, ok := protocolByPitch(note.Pitch)
	if !ok || protocol != 6 {
		t.Fatalf("Do: protocol = %d, ok = %t", protocol, ok)
	}
	// テスト内で OS が付ける部分を補い、受信側に渡す。
	ipv4 := layers.IPv4{
		Version: 4, TTL: 64, Protocol: layers.IPProtocol(protocol),
		SrcIP: ip, DstIP: ip,
		Options: []layers.IPv4Option{{
			OptionType: option[0], OptionLength: option[1], OptionData: option[2:],
		}},
	}
	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}
	if err := gopacket.SerializeLayers(buf, opts, &ipv4, gopacket.Payload(header)); err != nil {
		t.Fatal(err)
	}
	if len(buf.Bytes()) != 44 {
		t.Fatalf("IPv4 packet length = %d, want 44", len(buf.Bytes()))
	}
	frame := binary.NativeEndian.AppendUint32(nil, 2)
	frame = append(frame, buf.Bytes()...)
	gotProtocol, raw, ok := decodeLoopback(frame)
	if !ok {
		t.Fatal("failed to decode loopback frame")
	}
	if got, ok := convert(gotProtocol, raw); !ok || got != note {
		t.Fatalf("got %+v, ok=%t, want %+v", got, ok, note)
	}
}

func TestEncodeTCPRejectsInvalidEndpoint(t *testing.T) {
	valid := net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 49152}
	for _, bad := range []net.TCPAddr{
		{IP: net.IPv6loopback, Port: valid.Port},
		{Port: valid.Port},
		{IP: valid.IP, Port: 0},
		{IP: valid.IP, Port: 65536},
	} {
		if _, err := encodeTCP(bad, valid); err == nil {
			t.Errorf("accepted source %v", bad)
		}
		if _, err := encodeTCP(valid, bad); err == nil {
			t.Errorf("accepted destination %v", bad)
		}
	}
}
