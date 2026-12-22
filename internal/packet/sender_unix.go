//go:build darwin || linux

package packet

import (
	"fmt"
	"net"
	"syscall"

	"github.com/google/gopacket/layers"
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

func sendRawPacket(
	protocol byte,
	option [musicOptionLen]byte,
	payload []byte,
	targetIP net.IP,
) error {
	ip4 := targetIP.To4()
	if ip4 == nil {
		return fmt.Errorf("invalid IPv4 address: %v", targetIP)
	}

	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, int(protocol))
	if err != nil {
		return fmt.Errorf("create raw socket: %w", err)
	}
	defer syscall.Close(fd)

	options := string(option[:])
	if layers.IPProtocol(protocol) == layers.IPProtocolIGMP {
		// IGMPv2 の Router Alert は音符オプションの後ろに配置する。
		options += "\x94\x04\x00\x00"
	}
	if layers.IPProtocol(protocol) == layers.IPProtocolIGMP || layers.IPProtocol(protocol) == layers.IPProtocolOSPF {
		if err := syscall.SetsockoptInt(fd, syscall.IPPROTO_IP, syscall.IP_TTL, 1); err != nil {
			return fmt.Errorf("set IP_TTL: %w", err)
		}
	}
	if err := syscall.SetsockoptString(fd, syscall.IPPROTO_IP, syscall.IP_OPTIONS, options); err != nil {
		return fmt.Errorf("set IP_OPTIONS: %w", err)
	}

	sa := &syscall.SockaddrInet4{Addr: [4]byte(ip4)}
	if err := syscall.Sendto(fd, payload, 0, sa); err != nil {
		return fmt.Errorf("sendto: %w", err)
	}
	return nil
}
