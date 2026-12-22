package packet

import (
	"errors"

	"go_network/internal/music"
)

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
