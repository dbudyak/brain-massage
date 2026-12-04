package main

import (
	"strings"
	"testing"

	"aoc.test/io"
)

const day1Example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestDay1Claude(t *testing.T) {
	tests := []struct {
		name  string
		solve func(string) int
		input string
		want  int
	}{
		{"part 1", SolveDay1Claude, day1Example, 186276},
		{"part 2", SolveDay1Part2Claude, day1Example, 193050},
		{"part 1, trailing newline", SolveDay1Claude, day1Example + "\n", 186276},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.solve(tt.input); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDay1ClaudeAgreesWithUserOnRealInput(t *testing.T) {
	input, err := io.ReadInput(1)
	if err != nil {
		t.Skip(err)
	}
	input = strings.TrimSpace(input)

	if mine, yours := SolveDay1Claude(input), SolveDay1(input); mine != yours {
		t.Errorf("part 1: claude=%d, user=%d", mine, yours)
	}
	if mine, yours := SolveDay1Part2Claude(input), SolveDay1Part2(input); mine != yours {
		t.Errorf("part 2: claude=%d, user=%d", mine, yours)
	}
}
