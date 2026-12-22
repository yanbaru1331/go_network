package packet

import (
	"context"

	"go_network/internal/music"
)

type Event struct {
	Protocol byte
	Data     music.Data
	Timing   *Timing // 単音と音階では nil
}

// Receive はループバックで届いた音符を受信順に emit に渡す。
func Receive(ctx context.Context, emit func(Event) error) error {
	return capture(ctx, func(protocol byte, raw []byte) error {
		event, ok := decodeEvent(protocol, raw)
		if !ok {
			return nil
		}
		return emit(event)
	})
}
