package packet

import (
	"context"

	"go_network/internal/music"
)

type Event struct {
	Protocol    byte
	Data        music.Data
	Timing      *Timing // 単音と音階では nil
	FromTraffic bool    // オプションのない通常通信から補った音
}

// Receive は指定したインターフェースに届いた音符を受信順に emit に渡す。
func Receive(ctx context.Context, device string, emit func(Event) error) error {
	return capture(ctx, device, func(protocol byte, raw []byte) error {
		event, ok := decodeEvent(protocol, raw)
		if !ok {
			return nil
		}
		return emit(event)
	})
}
