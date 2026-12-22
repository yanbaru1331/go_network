package packet

import (
	"errors"
	"fmt"
	"net"

	"go_network/internal/music"
)

// Send は音名に対応するプロトコルでループバックに1音送る。
// 休符だけのときは音名を使わず、通常の UDP ソケットで送る。
func Send(note music.Data) error {
	if note.NoteDuration == music.None {
		return SendUDP(note)
	}
	protocol, ok := protocolByPitch(note.Pitch)
	if !ok {
		return fmt.Errorf("packet: unknown pitch %d", note.Pitch)
	}
	if protocol == protocolUDP {
		return SendUDP(note)
	}
	option, err := encodeOption(note)
	if err != nil {
		return err
	}
	loopback := net.IPv4(127, 0, 0, 1)
	payload, err := encodeLoopbackPayload(protocol, loopback)
	if err != nil {
		return fmt.Errorf("encode protocol %d: %w", protocol, err)
	}
	if err := sendRawPacket(protocol, option, payload, loopback); err != nil {
		return fmt.Errorf("send protocol %d: %w", protocol, err)
	}
	return nil
}

// SendUDP はループバックに音符を1件送る。音名は IPv4 Protocol 17 でレに決まる。
func SendUDP(note music.Data) error {
	if note.NoteDuration != music.None && note.Pitch != pitchByProtocol[protocolUDP] {
		return errors.New("packet: UDP can only send Re or a rest")
	}
	option, err := encodeOption(note)
	if err != nil {
		return err
	}
	return sendLoopback(option)
}
