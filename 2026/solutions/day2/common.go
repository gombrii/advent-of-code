// Package day2 solves puzzle available on https://adventofcode.com/2026/day/2
package day2

import "strings"

const land = "roygbv"

func length(path string) int {
	var pos, length int
	for _, wp := range path {
		wpPos := strings.IndexRune(land, wp)
		length += dist(pos, wpPos)
		pos = wpPos
	}

	return length
}

func dist(a, b int) int {
	if a == b {
		return len(land)
	}

	return (b + len(land) - a) % len(land)
}
