//go:build !darwin && !linux

package packet

import (
	"errors"
	"net"
)

var errUnsupported = errors.New("packet: sending requires Linux or macOS")

func sendLoopback([]byte) error {
	return errUnsupported
}

func sendRawPacket(byte, []byte, []byte, net.IP) error {
	return errUnsupported
}
