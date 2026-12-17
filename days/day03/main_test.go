package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  int
	}{
		{
			name: "example 1",
			input: []string{"#...#",
				".....",
				".....",
				".....",
				"#...#"},
			want: 1,
		},
		{
			name: "example 2",
			input: []string{"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#"},
			want: 2,
		},
		{
			name: "example 3",
			input: []string{"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#"},
			want: 5,
		},
		{
			name: "example 4",
			input: []string{"#####",
				"#####",
				"#####",
				"#####",
				"#####"},
			want: 30,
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
		input []string
		want  int
	}{
		{
			name: "example 1",
			input: []string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#"},
			want: 1,
		},
		{
			name: "example 2",
			input: []string{
				"..#..",
				".....",
				"#...#",
				".....",
				"..#.."},
			want: 1,
		},
		{
			name: "example 3",
			input: []string{
				"..#....",
				"....#..",
				".#....#",
				"...#...",
				"#....#.",
				"..#....",
				"....#.."},
			want: 6,
		},
		{
			name: "example 4",
			input: []string{
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######"},
			want: 196,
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
