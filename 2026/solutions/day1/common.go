// Package day1 solves puzzle available on https://adventofcode.com/2026/day/1
package day1

import (
	"slices"
	"strconv"

	"github.com/gombrii/Advent-of-code/shared/exit"
)

type thing struct {
	id    int
	count int
}

func summarize(lines []string) []thing {
	count := make(map[string]int, len(lines))
	for _, l := range lines {
		count[l]++
	}

	sort := make([]thing, 0)
	for idstr, c := range count {
		id, err := strconv.Atoi(idstr)
		exit.If(err)

		sort = append(sort, thing{id, c})
	}

	slices.SortFunc(sort, func(a, b thing) int { return b.count - a.count })
	return sort
}
