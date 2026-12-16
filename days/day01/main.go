package main

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/roblesd/aoc26/internal/aoc"
)

// Day 1: Dusty Shed
// For day 1, we are given a list of IDs.
// For Part 1, we need to determine the 3 most frequent IDs, and multiply them together
// For Part 2, we need to determine the 3 least frequent IDs, and multiply them together
// We can use a hashmap, and sort it based on the frequency, or create a max/min heap
// Then hashmap approach is a bit easier to implement, so I'll go with that

type Entry struct {
	Id    int
	Value int
}

func getCounts(lines []string) []Entry {
	counts := make(map[int]int, len(lines))
	for _, line := range lines {
		// Solution
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		counts[id]++
	}
	// to sort the map, we need to make a slice of the id-frequency pairs
	entries := make([]Entry, 0, len(counts))
	for k, v := range counts {
		entries = append(entries, Entry{k, v})
	}
	return entries
}

func solvePart1(lines []string) int {
	// could use a hashmap or a heap to find the id frequencies
	entries := getCounts(lines)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Value > entries[j].Value
	})
	return entries[0].Id * entries[1].Id * entries[2].Id
}

func solvePart2(lines []string) int {
	// same thing, just least common ids instead
	// all that changes, is the sort order
	entries := getCounts(lines)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Value < entries[j].Value
	})
	return entries[0].Id * entries[1].Id * entries[2].Id
}

func main() {
	lines, err := aoc.ReadLines("days/day01/input.txt") // or ReadLines()
	if err != nil {
		panic(err)
	}

	fmt.Println("Part 1:", solvePart1(lines))
	fmt.Println("Part 2:", solvePart2(lines))
}
