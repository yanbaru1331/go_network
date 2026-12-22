package packet

import (
	"context"

	"go_network/internal/music"
)

// Receive はループバックで届いた音符を受信順に emit に渡す。
func Receive(ctx context.Context, emit func(byte, music.Data) error) error {
	return capture(ctx, func(protocol byte, raw []byte) error {
		note, ok := convert(protocol, raw)
		if !ok {
			return nil
		}
		return emit(protocol, note)
	})
}
