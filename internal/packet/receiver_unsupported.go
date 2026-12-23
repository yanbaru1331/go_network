//go:build !linux && (!darwin || !cgo)

package packet

import (
	"context"
	"errors"
)

func capture(context.Context, string, func(byte, []byte) error) error {
	return errors.New("packet: capture requires Linux or macOS with CGO_ENABLED=1")
}
