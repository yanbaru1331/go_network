//go:build !darwin && !linux

package packet

import "errors"

func sendLoopback([musicOptionLen]byte) error {
	return errors.New("packet: sending requires Linux or macOS")
}
