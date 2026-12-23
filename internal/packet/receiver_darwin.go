//go:build cgo

package packet

import (
	"context"
	"fmt"
	"time"

	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

// 先頭の IPv4 オプションが音情報のパケットに一致する。
var musicFilter = fmt.Sprintf("ip and (ip[0] & 0x0f) >= 6 and ip[20] = %d and (ip[21] = %d or ip[21] = %d)",
	musicOptionType, musicOptionLen, scoreOptionLen)

// IHL=5 の通常通信も通し、音名に対応する Protocol は Go 側で選ぶ。
var captureFilter = "(ip and ip[0] = 0x45) or (" + musicFilter + ")"

func frameDecoder(link layers.LinkType) func([]byte) (byte, []byte, bool) {
	switch link {
	case layers.LinkTypeNull:
		return decodeLoopback
	case layers.LinkTypeEthernet:
		return decodePacket
	default:
		return nil
	}
}

func capture(ctx context.Context, device string, emit func(byte, []byte) error) error {
	handle, err := pcap.OpenLive(device, 14+65535, false, 20*time.Millisecond)
	if err != nil {
		return fmt.Errorf("capture %s: %w", device, err)
	}
	defer handle.Close()
	link := handle.LinkType()
	decode := frameDecoder(link)
	if decode == nil {
		return fmt.Errorf("capture %s: unexpected link type %s", device, link)
	}
	if err := handle.SetBPFFilter(captureFilter); err != nil {
		return fmt.Errorf("capture %s: set IPv4 filter: %w", device, err)
	}
	for ctx.Err() == nil {
		frame, _, err := handle.ZeroCopyReadPacketData()
		if err == pcap.NextErrorTimeoutExpired {
			continue
		}
		if err != nil {
			return fmt.Errorf("capture %s: %w", device, err)
		}
		protocol, raw, ok := decode(frame)
		if !ok {
			continue
		}
		if err := emit(protocol, raw); err != nil {
			return err
		}
	}
	return ctx.Err()
}
