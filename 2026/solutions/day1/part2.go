// Package day1 solves puzzle available on https://adventofcode.com/2026/day/1
package day1

import (
	"github.com/gombrii/Advent-of-code/shared/parse"
)

func Part2(data []byte) any {
	in := parse.Lines(data)

	sum := summarize(in)
	len := len(sum)
	
	return sum[len-1].id * sum[len-2].id * sum[len-3].id
}
