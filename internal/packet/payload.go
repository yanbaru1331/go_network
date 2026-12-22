package packet

import (
	"encoding/binary"
	"fmt"
	"net"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

// encodeLoopbackPayload は外側の IPv4 ヘッダーに続く部分を作る。
// UDP はカーネルがヘッダーを付けるのでここを通らない。
func encodeLoopbackPayload(protocol byte, loopback net.IP) ([]byte, error) {
	const srcPort, dstPort = 49152, 49153
	switch layers.IPProtocol(protocol) {
	case layers.IPProtocolTCP:
		return encodeTCP(
			net.TCPAddr{IP: loopback, Port: srcPort},
			net.TCPAddr{IP: loopback, Port: dstPort},
		)
	case layers.IPProtocolICMPv4:
		return serialize(echoReply())
	case layers.IPProtocolIGMP:
		return igmpReport(), nil
	case layers.IPProtocolGRE:
		// GRE の内側にも IPv4 を入れる。音符オプションは外側だけに付ける。
		gre := layers.GRE{Protocol: layers.EthernetTypeIPv4}
		inner := layers.IPv4{
			Version: 4, TTL: 1, Protocol: layers.IPProtocolICMPv4,
			SrcIP: loopback, DstIP: loopback,
		}
		return serialize(&gre, &inner, echoReply())
	case layers.IPProtocolOSPF:
		return ospfHello(), nil
	case layers.IPProtocolSCTP:
		sctp := layers.SCTP{SrcPort: srcPort, DstPort: dstPort}
		initChunk := layers.SCTPInit{
			SCTPChunk:   layers.SCTPChunk{Type: layers.SCTPChunkTypeInit},
			InitiateTag: 1, AdvertisedReceiverWindowCredit: 65535,
			OutboundStreams: 1, InboundStreams: 1, InitialTSN: 1,
		}
		return serialize(&sctp, &initChunk)
	default:
		return nil, fmt.Errorf("unsupported IP protocol %d", protocol)
	}
}

func serialize(parts ...gopacket.SerializableLayer) ([]byte, error) {
	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}
	if err := gopacket.SerializeLayers(buf, opts, parts...); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Echo Reply を使い、送った音符に対する追加のエコー応答を避ける。
func echoReply() *layers.ICMPv4 {
	return &layers.ICMPv4{
		TypeCode: layers.CreateICMPv4TypeCode(layers.ICMPv4TypeEchoReply, 0),
		Id:       1, Seq: 1,
	}
}

// gopacket v1.1.19 は IGMP と OSPF のシリアライズに未対応。
func igmpReport() []byte {
	// IGMPv2 Membership Report。グループ欄は文書用アドレス。宛先はループバック。
	b := []byte{byte(layers.IGMPMembershipReportV2), 0, 0, 0, 233, 252, 0, 1}
	binary.BigEndian.PutUint16(b[2:4], internetChecksum(b))
	return b
}

func ospfHello() []byte {
	// OSPFv2 共通ヘッダー24バイトと、隣接ルーターなしの Hello 20バイト。
	b := make([]byte, 44)
	b[0], b[1] = 2, byte(layers.OSPFHello)
	binary.BigEndian.PutUint16(b[2:4], uint16(len(b)))
	copy(b[4:8], net.IPv4(127, 0, 0, 1).To4()) // Router ID
	b[24] = 0xff                               // ループバックのネットマスク /8
	binary.BigEndian.PutUint16(b[28:30], 10)   // HelloInterval
	b[30] = 0x02                               // E-bit
	binary.BigEndian.PutUint32(b[32:36], 40)   // RouterDeadInterval
	// 認証なし。チェックサム対象外の認証欄はすべて 0。
	binary.BigEndian.PutUint16(b[12:14], internetChecksum(b))
	return b
}

func internetChecksum(b []byte) uint16 {
	var sum uint32
	for len(b) >= 2 {
		sum += uint32(binary.BigEndian.Uint16(b))
		b = b[2:]
	}
	if len(b) == 1 {
		sum += uint32(b[0]) << 8
	}
	for sum > 0xffff {
		sum = sum&0xffff + sum>>16
	}
	return ^uint16(sum)
}
