package music

import "fmt"

// 0 は長さなし。休符も同じ表を使う。
const (
	None Duration = iota
	Whole
	Half
	Quarter
	Eighth
	Sixteenth
	ThirtySecond
	SixtyFourth
)

// 付点64分音符まで整数で扱うため、全音符を128等分する。
const TicksPerBeat = 32

func (d Duration) ticks(dotted bool) (int, error) {
	if d > SixtyFourth {
		return 0, fmt.Errorf("music: invalid duration %d", d)
	}
	if d == None {
		return 0, nil
	}
	t := (4 * TicksPerBeat) >> (d - Whole)
	if dotted {
		t += t / 2
	}
	return t, nil
}
