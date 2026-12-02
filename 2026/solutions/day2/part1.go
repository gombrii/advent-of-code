// Package day2 solves puzzle available on https://adventofcode.com/2026/day/2
package day2

import (
	"github.com/gombrii/Advent-of-code/shared/parse"
)

func Part1(data []byte) any {
	path := parse.String(data)

	return length(path)
}
