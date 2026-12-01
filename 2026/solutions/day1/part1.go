// Package day1 solves puzzle available on https://adventofcode.com/2026/day/1
package day1

import (
	"github.com/gombrii/Advent-of-code/shared/parse"
)

func Part1(data []byte) any {
	in := parse.Lines(data)

	sum := summarize(in)

	return sum[0].id * sum[1].id * sum[2].id
}
