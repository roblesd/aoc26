package main

import "testing"

func TestPart1(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	got := solvePart1(input)
	want := 4268

	if got != want {
		t.Errorf("solvePart1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	got := solvePart2(input)
	want := 35332647

	if got != want {
		t.Errorf("solvePart2() = %d, want %d", got, want)
	}
}
