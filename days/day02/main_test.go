package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example 1",
			input: `obbvb`,
			want:  16,
		},
		{
			name:  "example 2",
			input: `roygbv`,
			want:  11,
		},
		{
			name:  "example 3",
			input: `vbgyor`,
			want:  30,
		},
		{
			name:  "example 4",
			input: `vvvvvv`,
			want:  35,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := solvePart1(tt.input)

			if got != tt.want {
				t.Errorf("solvePart1() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "example 1",
			input: `rybryb`,
			want:  32,
		},
		{
			name:  "example 2",
			input: `vrvbvg`,
			want:  33,
		},
		{
			name:  "example 3",
			input: `groovyyoyo`,
			want:  55,
		},
		{
			name:  "example 4",
			input: `roygbvroygbvroygbv`,
			want:  103,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := solvePart2(tt.input)

			if got != tt.want {
				t.Errorf("solvePart2() = %d, want %d", got, tt.want)
			}
		})
	}
}
