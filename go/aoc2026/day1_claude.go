package main

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// SolveDay1Claude multiplies the three IDs that appear most often.
func SolveDay1Claude(input string) int {
	ids := idsByFrequency(input)
	return product(ids[:3])
}

// SolveDay1Part2Claude multiplies the three IDs that appear least often.
func SolveDay1Part2Claude(input string) int {
	ids := idsByFrequency(input)
	return product(ids[len(ids)-3:])
}

// idsByFrequency returns each distinct ID once, most common first.
// IDs with equal counts are ordered by value, so the result is deterministic.
func idsByFrequency(input string) []int {
	count := map[int]int{}
	for _, field := range strings.Fields(input) {
		id, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		count[id]++
	}

	return slices.SortedFunc(maps.Keys(count), func(a, b int) int {
		return cmp.Or(
			cmp.Compare(count[b], count[a]),
			cmp.Compare(a, b),
		)
	})
}

func product(numbers []int) int {
	result := 1
	for _, n := range numbers {
		result *= n
	}
	return result
}
