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
	return send(note, nil)
}

// SendTimed は曲中の1イベントを時刻情報付きで送る。
func SendTimed(note music.Data, timing Timing) error {
	if !timing.valid(note) {
		return errors.New("packet: invalid score event")
	}
	return send(note, &timing)
}

func send(note music.Data, timing *Timing) error {
	option, err := encodeOption(note)
	if err != nil {
		return err
	}
	options := option[:]
	if timing != nil {
		options = timing.option(option)
	}
	if note.NoteDuration == music.None {
		return sendLoopback(options)
	}
	protocol, ok := protocolByPitch(note.Pitch)
	if !ok {
		return fmt.Errorf("packet: unknown pitch %d", note.Pitch)
	}
	if protocol == protocolUDP {
		return sendLoopback(options)
	}
	loopback := net.IPv4(127, 0, 0, 1)
	payload, err := encodeLoopbackPayload(protocol, loopback)
	if err != nil {
		return fmt.Errorf("encode protocol %d: %w", protocol, err)
	}
	if err := sendRawPacket(protocol, options, payload, loopback); err != nil {
		return fmt.Errorf("send protocol %d: %w", protocol, err)
	}
	return nil
}

// SendUDP はループバックに音符を1件送る。音名は IPv4 Protocol 17 でレに決まる。
func SendUDP(note music.Data) error {
	if note.NoteDuration != music.None && note.Pitch != pitchByProtocol[protocolUDP] {
		return errors.New("packet: UDP can only send Re or a rest")
	}
	return Send(note)
}
