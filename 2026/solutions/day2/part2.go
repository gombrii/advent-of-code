// Package day2 solves puzzle available on https://adventofcode.com/2026/day/2
package day2

import (
	"slices"
	"strings"

	"github.com/gombrii/Advent-of-code/shared/parse"
)

func Part2(data []byte) any {
	path := parse.String(data)

	return length(rearrange(path))
}

func rearrange(path string) string {
	count := make(map[rune]int)
	for _, wp := range path {
		count[wp]++
	}

	order := land[:1] + reverse(land[1:])

	var rearranged string
	for _, wp := range order {
		rearranged += strings.Repeat(string(wp), count[wp])
	}

	return rearranged
}

func reverse(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
}
