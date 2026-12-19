package main

import (
	"fmt"
	"strings"

	"github.com/roblesd/aoc26/internal/aoc"
)

// Day 4: Perilous Pier
// For Part 1, we need to check all possible substrings from size 1 to n using a bfs
// to see if repeating them causes any mismatches with the remainder of the barcode,
// with ? serving as a wildcard
// Then, we can return the minimum
// For Part 2, we need to be more clever, as bfs is too slow
// Recognize that within the barcode, the indexes at i % len(instruction) must match each other
// As we pass over the barcode, we constrain the instruction, and if we find an mismatch, we know
// that length instruction is not possible, and move on

// would the proposed instruction string be viable?
// does it match to start out?
func promising(s string, barcode string) bool {
	for i := range s {
		if barcode[i] != '?' && s[i] != barcode[i] {
			return false
		}
	}
	return true
}

func matches(s string, barcode string) bool {
	if s == "" {
		return false
	}
	for i := range barcode {
		if barcode[i] != '?' && s[i%len(s)] != barcode[i] {
			return false
		}
	}
	return true
}

func bfs(barcode string) string {
	chars := "roygbv"

	queue := []string{""}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		if matches(current, barcode) {
			return current
		}
		// Generate next possible chars
		for _, c := range chars {
			next := current + string(c)

			// Prune branches that cannot possibly work
			if promising(next, barcode) {
				queue = append(queue, next)
			}
		}
	}
	return ""
}

func solvePart1(lines []string) int {
	total := 0
	for _, barcode := range lines {
		minInstruction := bfs(barcode)
		total += len(minInstruction)
		// fmt.Println(barcode, " : ", minInstruction, ", length: ", len(minInstruction))
	}
	return total
}

func solvePart2(lines []string) int {
	barcode := strings.Join(lines, "")

	// We will try to make an instruction of size 1 -> len(barcode)
	// in the barcode, the i%len(instr) indexes must match to satisfy the contraint
	// if they don't, then we know that length is not possible and move on
	for length := 1; length <= len(barcode); length++ {
		instruction := make([]byte, length)
		valid := true

		// constrain the instruction using the barcode (i % length)
		for i := 0; i < len(barcode); i++ {
			c := barcode[i]
			if c == '?' {
				continue
			}
			idx := i % length

			if instruction[idx] == 0 {
				instruction[idx] = c
			} else if instruction[idx] != c {
				valid = false
				break
			}
		}

		if !valid {
			continue
		}
		// you could fill the unconstrained positions with a char,
		// but we only need the length so no need
		return length
	}
	return 0
}

func main() {
	lines, err := aoc.ReadLines("days/day04/input.txt")
	if err != nil {
		panic(err)
	}

	// fmt.Println("rgb matches rgbrgbr: ", match("r", "????"))

	fmt.Println("Part 1:", solvePart1(lines))
	fmt.Println("Part 2:", solvePart2(lines))
}
