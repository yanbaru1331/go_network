package packet

import (
	"encoding/binary"

	"go_network/internal/music"
)

// decodePacket は Ethernet フレームから IPv4フレームを取り出す。
// 戻り値の音情報は受信バッファを参照するため、次の受信までに使う。
func decodePacket(frame []byte) (protocol byte, musicData []byte, ok bool) {
	if len(frame) < 14 || binary.BigEndian.Uint16(frame[12:14]) != 0x0800 {
		return 0, nil, false
	}

	return decodeIPv4(frame[14:])
}

// loは先頭が4byteのDLT_NULLヘッダで、IPv4パケットはその後に続く。
func decodeLoopback(frame []byte) (protocol byte, musicData []byte, ok bool) {
	const ipv4Family = 2
	if len(frame) < 4 || binary.NativeEndian.Uint32(frame) != ipv4Family {
		return 0, nil, false
	}
	return decodeIPv4(frame[4:])
}

func decodeIPv4(ip []byte) (protocol byte, musicData []byte, ok bool) {
	if len(ip) < 20 || ip[0]>>4 != 4 {
		return 0, nil, false
	}

	// IHL は4バイト単位。Total Length はペイロードを含むバイト数。
	headerLen := int(ip[0]&0x0f) * 4
	totalLen := int(binary.BigEndian.Uint16(ip[2:4]))
	if headerLen < 20 || headerLen > totalLen || totalLen > len(ip) {
		return 0, nil, false
	}

	// オプションなしは nil で示す。壊れた音符を通常通信として扱わない。
	if headerLen == 20 {
		return ip[9], nil, true
	}
	musicData, ok = parseOptions(ip[20:headerLen])
	return ip[9], musicData, ok
}

// parseOptions は先頭のオプションが Type 30 のときだけ、そのデータを返す。
func parseOptions(options []byte) ([]byte, bool) {
	if len(options) < 2 || options[0] != musicOptionType {
		return nil, false
	}

	// Length は Type と Length 自身の2バイトを含む。空の音情報は無視する。
	length := int(options[1])
	if length <= 2 || length > len(options) {
		return nil, false
	}
	return options[2:length:length], true
}

// convert は IPv4 の Protocol から音名を、Type 30 のデータから残りの音情報を復元する。
func convert(protocol byte, data []byte) (music.Data, bool) {
	// option は16bit =2byte
	if len(data) != 2 {
		return music.Data{}, false
	}

	// Protocol から音名を復元する。
	pitch, ok := pitchByProtocol[protocol]
	if !ok {
		return music.Data{}, false
	}

	// 上位ビットから順に、各バイトを分解する。
	// 0: オクターブ(4) | 音符(3) | 付点(1)
	// 1: 休符(3) | 付点(1) | 臨時記号(2) | 強弱(2)
	d := music.Data{
		Pitch:        pitch,
		Octave:       data[0] >> 4,
		NoteDuration: music.Duration((data[0] >> 1) & 0x07),
		NoteDotted:   data[0]&0x01 != 0,
		RestDuration: music.Duration(data[1] >> 5),
		RestDotted:   data[1]&0x10 != 0,
		Accidental:   music.Accidental((data[1] >> 2) & 0x03),
		Dynamics:     music.Dynamics(data[1] & 0x03),
	}
	if d.Octave > 9 || d.Accidental > music.Flat || (d.NoteDuration == music.None && d.RestDuration == music.None) {
		return music.Data{}, false
	}
	return d, true
}
