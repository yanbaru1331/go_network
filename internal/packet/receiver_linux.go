package packet

import (
	"context"
	"fmt"
	"net"
	"syscall"
	"time"
)

func capture(ctx context.Context, device string, emit func(byte, []byte) error) error {
	iface, err := net.InterfaceByName(device)
	if err != nil {
		return fmt.Errorf("capture %s: %w", device, err)
	}

	// Bind でインターフェースと IPv4 を指定するまで受信を開始しない。
	fd, err := syscall.Socket(syscall.AF_PACKET, syscall.SOCK_RAW, 0)
	if err != nil {
		return err
	}

	defer syscall.Close(fd)

	addr := &syscall.SockaddrLinklayer{
		Protocol: htons(syscall.ETH_P_IP),
		Ifindex:  iface.Index,
	}

	// ソケットにアドレスをバインド
	if err := syscall.Bind(fd, addr); err != nil {
		return err
	}
	timeout := syscall.NsecToTimeval((100 * time.Millisecond).Nanoseconds())
	if err := syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &timeout); err != nil {
		return err
	}

	buf := make([]byte, 14+65535) // Ethernet ヘッダー + 最大長の IPv4 パケット

	for ctx.Err() == nil {
		n, _, err := syscall.Recvfrom(fd, buf, 0)
		if err == syscall.EAGAIN || err == syscall.EINTR {
			continue
		}
		if err != nil {
			return err
		}

		protocol, raw, ok := decodePacket(buf[:n])
		if !ok {
			continue
		}
		if err := emit(protocol, raw); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func htons(value uint16) uint16 {
	// htons は16bit整数をネットワークバイトオーダーに変換
	// リトルエンディアン環境を前提に上位8bitと下位8bitを入れ替える
	return (value<<8)&0xff00 | value>>8
}
