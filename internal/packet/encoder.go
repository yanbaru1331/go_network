package packet

import (
	"errors"

	"go_network/internal/music"
)

// encodeOption は音名以外を Type、Length、音情報2バイトの順に詰める。
func encodeOption(d music.Data) ([musicOptionLen]byte, error) {
	var option [musicOptionLen]byte
	if d.Octave > 9 || d.NoteDuration > music.SixtyFourth || d.RestDuration > music.SixtyFourth ||
		d.Accidental > music.Flat || d.Dynamics > music.Forte ||
		(d.NoteDuration == music.None && d.RestDuration == music.None) {
		return option, errors.New("packet: invalid music data")
	}
	option[0], option[1] = musicOptionType, musicOptionLen
	option[2] = d.Octave<<4 | byte(d.NoteDuration)<<1
	option[3] = byte(d.RestDuration)<<5 | byte(d.Accidental)<<2 | byte(d.Dynamics)
	if d.NoteDotted {
		option[2] |= 0x01
	}
	if d.RestDotted {
		option[3] |= 0x10
	}
	return option, nil
}
