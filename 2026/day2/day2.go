package day2

import (
	"strings"
)

var (
	red    = 0
	orange = 1
	yellow = 2
	green  = 3
	blue   = 4
	violet = 5
)

var colorChar = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

type frequencies []int

type day2State struct {
	freqs frequencies
	sb    strings.Builder
	curr  int
}

var colors = map[rune]int{
	'r': red,
	'o': orange,
	'y': yellow,
	'g': green,
	'b': blue,
	'v': violet,
}

func mod(a, b int) int {
	return ((a % b) + b) % b
}

func DistanceTravelled(program string) int {
	out := 0
	curr := red

	for _, c := range program {
		value, ok := colors[c]
		if !ok {
			return out
		}

		if value == curr {
			out += 6
		} else {
			out += mod((value - curr), 6)
		}

		curr = value
	}

	return out
}

func OptimalOrdering(program string) string {
	f := characterFrequencies(program)
	sb := strings.Builder{}
	sb.Grow(len(program))
	curr := red
	f[0] -= 1

	for !f.empty() {
		i := f.findBestAvailableBefore(curr)
		if i > 6 {
			panic("i > 6")
		}
		for range f[i] {
			sb.WriteRune(colorChar[i])
		}
		f[i] = 0
	}

	return sb.String()
}

func characterFrequencies(str string) frequencies {
	out := frequencies{0, 0, 0, 0, 0, 0}
	for _, c := range str {
		out[colors[c]] += 1
	}
	return out
}

func (f frequencies) empty() bool {
	for i := range 6 {
		if f[i] != 0 {
			return false
		}
	}
	return true
}

func (f frequencies) findBestAvailableBefore(k int) int {
	for i := range 6 {
		if f[mod(k-i, 6)] != 0 {
			return mod(k-i, 6)
		}
	}
	return 7
}

func solveDay2Recursive(s *day2State) string {
	for i := range 6 {
		target := mod(s.curr-i, 6)
		for s.freqs[target] > 0 {
			s.sb.WriteRune(colorChar[target])
			s.freqs[target] -= 1
		}
	}
	return s.sb.String()
}
