package packet

import (
	"errors"
	"net"

	"github.com/google/gopacket/layers"
)

// encodeTCP はデータを持たない SYN の TCP ヘッダーを作る。
// チェックサムには実際に使う送信元・宛先の IPv4 アドレスが必要。
func encodeTCP(src, dst net.TCPAddr) ([]byte, error) {
	ip := layers.IPv4{SrcIP: src.IP.To4(), DstIP: dst.IP.To4()}
	if ip.SrcIP == nil || ip.DstIP == nil {
		return nil, errors.New("packet: TCP requires IPv4 addresses")
	}
	if src.Port < 1 || src.Port > 65535 || dst.Port < 1 || dst.Port > 65535 {
		return nil, errors.New("packet: TCP port out of range")
	}

	tcp := layers.TCP{
		SrcPort: layers.TCPPort(src.Port),
		DstPort: layers.TCPPort(dst.Port),
		SYN:     true,
		Window:  65535,
	}
	if err := tcp.SetNetworkLayerForChecksum(&ip); err != nil {
		return nil, err
	}

	// IPv4 ヘッダーと音符オプションはここでは書き込まない。
	return serialize(&tcp)
}
