// Package day2 solves puzzle available on https://adventofcode.com/2026/day/2
package day2

import (
	"slices"

	"github.com/gombrii/Advent-of-code/shared/parse"
)

func Part2(data []byte) any {
	path := parse.String(data)

	order := land[:1] + reverse(land[1:])

	lenSame := (len(path) - len(land)) * 6
	lenVar := length(order)

	return lenSame + lenVar
}

func reverse(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
}
