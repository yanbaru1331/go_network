package packet

import (
	"encoding/binary"
	"fmt"
	"go_network/internal/music"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

func decodePacket(data []byte) (Packet, error) {
	// ヘッダーがあること || ipv4であること
	if len(data) < 14 || binary.BigEndian.Uint16(data[12:14]) != 0x0800 {
		return Packet{}, fmt.Errorf("invalid packet length")
	}

	var ip layers.IPv4
	// ethの剥がし
	if err := ip.DecodeFromBytes(data[14:], gopacket.NilDecodeFeedback); err != nil {
		return Packet{}, fmt.Errorf("failed to decode IPv4 header: %v", err)
	}

	convert(ip.Options) 
	// ARPパケットのチェック
	// IPヘッダーを取り出す

}

func convert(options []layers.IPv4Option) music.Data{
	if options == nil || len(options) == 0 {
		return music.Data{}
	}

	var data []byte
	for _, opt := range options {
		if opt.OptionType !=  30 {
			continue
		data = opt.OptionData
	}
	
	return music.Data{
		



}