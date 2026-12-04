package main

import (
	"testing"
)

func TestSolveDay1(t *testing.T) {
	input := "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76"
	want := 186276
	got := SolveDay1(input)

	if got != want {
		t.Errorf("SolveDay1() = %d, want %d", got, want)
	}
}

func TestSolveDay2(t *testing.T) {
	input := "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76"
	want := 193050
	got := SolveDay1Part2(input)

	if got != want {
		t.Errorf("SolveDay2() = %d, want %d", got, want)
	}
}
