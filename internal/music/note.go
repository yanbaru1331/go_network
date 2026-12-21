package music

import (
	"fmt"
	"math"
)

const (
	Piano Dynamics = iota
	MezzoPiano
	MezzoForte
	Forte
)

type event struct {
	step, gain  float64
	sound, rest int // 1拍 = 32 ticks
}

func (d Data) compile() (event, error) {
	sound, err := d.NoteDuration.ticks(d.NoteDotted)
	if err != nil {
		return event{}, err
	}
	rest, err := d.RestDuration.ticks(d.RestDotted)
	if err != nil {
		return event{}, err
	}
	if sound == 0 {
		if rest == 0 {
			return event{}, fmt.Errorf("music: empty note and rest")
		}
		return event{rest: rest}, nil
	}
	hz, err := d.Pitch.Frequency(d.Octave, d.Accidental)
	if err != nil {
		return event{}, err
	}
	if d.Dynamics > Forte {
		return event{}, fmt.Errorf("music: invalid dynamics %d", d.Dynamics)
	}
	gain := [...]float64{0.07, 0.12, 0.19, 0.29}[d.Dynamics]
	return event{step: 2 * math.Pi * hz / SampleRate, gain: gain, sound: sound, rest: rest}, nil
}

// Ticks は発音と後続の休符を合わせた長さを返す。
func (d Data) Ticks() (uint32, error) {
	e, err := d.compile()
	return uint32(e.sound + e.rest), err
}

// add は発音部分だけを加算し、立ち上がりと末尾を滑らかにする。
func (e event) add(dst []float64, offset, frames int) {
	for j := 0; j < len(dst) && offset+j < frames; j++ {
		i := offset + j
		attack := float64(i) / (SampleRate * 0.004)
		release := float64(frames-1-i) / (SampleRate * 0.012)
		dst[j] += e.gain * min(1.0, attack, release) * math.Sin(float64(i)*e.step)
	}
}
