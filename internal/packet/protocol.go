package packet

import "go_network/internal/music"

const (
	musicOptionType = 30
	musicOptionLen  = 4
	protocolUDP     = 17
)

// IPv4 ヘッダーの Protocol 番号と音名の対応。
var pitchByProtocol = map[byte]music.Pitch{
	6:           music.Do, // TCP
	protocolUDP: music.Re,
	1:           music.Mi,  // ICMP
	2:           music.Fa,  // IGMP
	47:          music.Sol, // GRE
	89:          music.La,  // OSPF
	132:         music.Si,  // SCTP
}

// ピッチから対応する IPv4 Protocol
func protocolByPitch(pitch music.Pitch) (byte, bool) {
	for protocol, p := range pitchByProtocol {
		if p == pitch {
			return protocol, true
		}
	}
	return 0, false
}
