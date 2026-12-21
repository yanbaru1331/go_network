package music

import (
	"fmt"
	"math"
)

// Pitch は音名。オクターブと臨時記号は Data から受け取る。
type Pitch uint8

const (
	Do Pitch = iota
	Re
	Mi
	Fa
	Sol
	La
	Si
)

const (
	Natural Accidental = iota
	Sharp
	Flat
)

var semitones = [...]int{0, 2, 4, 5, 7, 9, 11}

// Frequency は A4 = 440 Hz の十二平均律で周波数を返す。
func (p Pitch) Frequency(octave uint8, accidental Accidental) (float64, error) {
	if p > Si || octave > 9 || accidental > Flat {
		return 0, fmt.Errorf("music: invalid pitch %d, octave %d or accidental %d", p, octave, accidental)
	}
	offset := (int(octave)-4)*12 + semitones[p] - semitones[La]
	switch accidental {
	case Sharp:
		offset++
	case Flat:
		offset--
	}
	return 440 * math.Exp2(float64(offset)/12), nil
}
