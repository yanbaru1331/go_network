//go:build darwin || linux

package packet

import (
	"fmt"
	"net"
	"syscall"
)

func sendLoopback(option [musicOptionLen]byte) error {
	// 自分の一時ポート宛てに送り、他のアプリへの配送や ICMP Port Unreachable を避ける。
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return err
	}
	defer conn.Close()

	raw, err := conn.SyscallConn()
	if err != nil {
		return err
	}
	var optErr error
	if err := raw.Control(func(fd uintptr) {
		optErr = syscall.SetsockoptString(int(fd), syscall.IPPROTO_IP, syscall.IP_OPTIONS, string(option[:]))
	}); err != nil {
		return err
	}
	if optErr != nil {
		return fmt.Errorf("set IP_OPTIONS: %w", optErr)
	}

	// 音情報は IPv4 ヘッダー内にあるので UDP ペイロードは空でよい。
	_, err = conn.WriteToUDP(nil, conn.LocalAddr().(*net.UDPAddr))
	return err
}
