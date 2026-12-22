package packet

import (
	"fmt"
	"net"
	"syscall"
)

// Receive は lo で受信した IPv4 パケットから音情報を抽出して表示する。
func Receive() error {
	// Bind で lo と IPv4 を指定するまで受信を開始しない。
	fd, err := syscall.Socket(syscall.AF_PACKET, syscall.SOCK_RAW, 0)
	if err != nil {
		return err
	}

	defer syscall.Close(fd)

	// NICの取得
	iface, err := net.InterfaceByName("lo")
	if err != nil {
		return err
	}

	addr := &syscall.SockaddrLinklayer{
		Protocol: htons(syscall.ETH_P_IP),
		Ifindex:  iface.Index,
	}

	// ソケットにアドレスをバインド
	if err := syscall.Bind(fd, addr); err != nil {
		return err
	}

	buf := make([]byte, 14+65535) // Ethernet ヘッダー + 最大長の IPv4 パケット

	for {
		n, _, err := syscall.Recvfrom(fd, buf, 0)
		if err != nil {
			return err
		}

		protocol, raw, ok := decodePacket(buf[:n])
		if !ok {
			continue
		}
		note, ok := convert(protocol, raw)
		if !ok {
			continue
		}
		fmt.Printf("Protocol: %d, Music Data: %+v\n", protocol, note)
	}
}

func htons(value uint16) uint16 {
	// htons は16bit整数をネットワークバイトオーダーに変換
	// リトルエンディアン環境を前提に上位8bitと下位8bitを入れ替える
	return (value<<8)&0xff00 | value>>8
}
