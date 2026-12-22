//go:build !linux && (!darwin || !cgo)

package music

import (
	"context"
	"errors"
)

func playPCM(ctx context.Context, _ func([]float64) int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.New("music: live output requires Linux or macOS with CGO_ENABLED=1")
}
