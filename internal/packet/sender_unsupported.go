//go:build !darwin && !linux

package packet

import (
	"errors"
	"net"
)

var errUnsupported = errors.New("packet: sending requires Linux or macOS")

func sendLoopback([musicOptionLen]byte) error {
	return errUnsupported
}

func sendRawPacket(byte, [musicOptionLen]byte, []byte, net.IP) error {
	return errUnsupported
}
