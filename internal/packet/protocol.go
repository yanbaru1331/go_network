package packet

import "go_network/internal/music"

const musicOptionType = 30

// IPv4 ヘッダーの Protocol 番号と音名の対応。
var pitchByProtocol = map[byte]music.Pitch{
	6:   music.Do,  // TCP
	17:  music.Re,  // UDP
	1:   music.Mi,  // ICMP
	2:   music.Fa,  // IGMP
	47:  music.Sol, // GRE
	89:  music.La,  // OSPF
	132: music.Si,  // SCTP
}
