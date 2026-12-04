package main

import (
	"fmt"
	"strings"

	"aoc.test/io"
)

const TODAY = 1

func main() {
	days := map[int]string{
		1:  "Day 1: Dusty Shed",
	}

	fmt.Println(days[TODAY])
	fmt.Println()

	input := strings.TrimSpace(io.MustReadInput(TODAY))

	lines := strings.Split(input, "\n")
	fmt.Printf("Read %d lines from input1.txt\n", len(lines))
	fmt.Println()

	switch TODAY {
	case 1:
		{
			part1 := SolveDay1(input)
			fmt.Printf("Part 1: %d\n", part1)
			fmt.Println()

			part2 := SolveDay1Part2(input)
			fmt.Printf("Part 2: %d\n", part2)
			fmt.Println()
		}
	}
}
