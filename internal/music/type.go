package music

// 3bitで発音なし・全音符〜64分音符を表現する
type Duration uint8

// Accidental はナチュラル・シャープ・フラットを表す。
type Accidental uint8

// 2bitで強弱を表現する
type Dynamics uint8

// Data は1音と、その直後の休符を表す。休符だけなら Pitch は使わない。
type Data struct {
	Pitch        Pitch      // 音名（Do〜Si）
	Octave       uint8      // オクターブ
	NoteDuration Duration   // 音符の長さ
	RestDuration Duration   // 休符の長さ
	Accidental   Accidental // ♯・♭・ナチュラル
	NoteDotted   bool       // 音符に付点がある
	RestDotted   bool       // 休符に付点がある
	Dynamics     Dynamics   // 強弱
}
