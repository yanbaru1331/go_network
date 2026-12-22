//go:build cgo

package packet

import (
	"context"
	"fmt"
	"time"

	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

// 先頭の IPv4 オプションが音情報のパケットだけを Go に渡す。
var musicFilter = fmt.Sprintf("ip and (ip[0] & 0x0f) >= 6 and ip[20] = %d and (ip[21] = %d or ip[21] = %d)",
	musicOptionType, musicOptionLen, scoreOptionLen)

func capture(ctx context.Context, emit func(byte, []byte) error) error {
	const device = "lo0"
	handle, err := pcap.OpenLive(device, 4+65535, false, 20*time.Millisecond)
	if err != nil {
		return fmt.Errorf("capture %s: %w", device, err)
	}
	defer handle.Close()
	if link := handle.LinkType(); link != layers.LinkTypeNull {
		return fmt.Errorf("capture %s: unexpected link type %s", device, link)
	}
	if err := handle.SetBPFFilter(musicFilter); err != nil {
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
		protocol, raw, ok := decodeLoopback(frame)
		if !ok {
			continue
		}
		if err := emit(protocol, raw); err != nil {
			return err
		}
	}
	return ctx.Err()
}
