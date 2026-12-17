package main

import (
	"fmt"
	"strings"

	"github.com/roblesd/aoc26/internal/aoc"
)

// Day 2 - Fulminating Farmland
// For Part 1, a robot travels between repeating colored waypoints using a program
// Waypoints appear in 6 colors in this order: red, orange, yellow, green, blue, violet
// So given a program, calculate how far the robot traveled
// Need to keep track of the current color so we can calculate the distance to the next color
// Also need a way to calculate the distance between colors
// could make a custom class with a color comparator
// or perhaps a hashmap that maps color -> int would suffice
// For Part 2, we need to find the waypoint frequencies, then greedily put them in the order rvbgyo
// Then we can simply call Part 1 to find the distance of the rearranged path

var colorVals = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4, // 2
	'v': 5, // 1
}

func solvePart1(input string) int {
	// iterate over the program string, calculating the distance traveled
	// from the current waypoint to the next
	// ex) obbvb
	totalDistance := 0
	curWaypoint := 'r'
	dist := 0
	for _, wp := range input {
		if curWaypoint == wp {
			dist = 6
		} else {
			// this distance can be negative if we are wrapping back around
			dist = colorVals[wp] - colorVals[curWaypoint]
			if dist < 0 {
				dist += 6
			}
		}
		curWaypoint = wp
		totalDistance += dist
	}
	return totalDistance
}

func solvePart2(input string) int {
	// We first need to grab the counts of each color
	// colors := [6]int{'r', 'o', 'y', 'g', 'b', 'v'}
	// roygbv
	counts := [6]int{}
	for _, wp := range input {
		counts[colorVals[wp]]++
	}
	// to maximize the distance, we'd put all the r's first, then v's, then b's, and so on
	// rvbgyo
	// Could hard code the index, but this is a little more flexible
	path := (strings.Repeat("r", counts[colorVals['r']]) +
		strings.Repeat("v", counts[colorVals['v']]) +
		strings.Repeat("b", counts[colorVals['b']]) +
		strings.Repeat("g", counts[colorVals['g']]) +
		strings.Repeat("y", counts[colorVals['y']]) +
		strings.Repeat("o", counts[colorVals['o']]))
	// could do this in one pass, but just reusing part 1 is simpler
	fmt.Println(path)
	return solvePart1(path)
}

func main() {
	input, err := aoc.ReadInput("days/day02/input.txt")
	if err != nil {
		panic(err)
	}

	data := string(input)

	fmt.Println("Part 1:", solvePart1(data))
	fmt.Println("Part 2:", solvePart2(data))
}
