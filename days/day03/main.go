package main

import (
	"fmt"

	"github.com/roblesd/aoc26/internal/aoc"
)

// Day 3 - Foggy Forest
// For Part 1, we need to loop over the rows, then find a top left corner tree, then a top right corner tree,
// Then, if it is inbounds, check if we can complete the tree square
// For Part 2, we will need to do some geometry with pairs of diagonal points in a square
// We'll need to find their midpoint and use their vector to find the other corners

//   0 1 2 3 4
// 0 # . . . #
// 1 . . . . .
// 2 . . . . .
// 3 . . . . .
// 4 # . . . #

func solvePart1(grid []string) int {
	gridSize := len(grid)
	// loop over the rows
	// for a given row, first need to scan until you find a tree.
	// then, you need to scan for other possible trees in the same row
	// Based on the distance, you need to check the rows below the two trees found to see if a square forms
	numSquares := 0
	for row := 0; row < gridSize; row++ {
		for first := 0; first < gridSize; first++ {
			if grid[row][first] == '#' { // if we find a tree, look for a potential pair
				for second := first + 1; second < gridSize; second++ {
					if grid[row][second] == '#' { // if we find a top right corner tree, we can now check below
						length := second - first
						if (row+length < gridSize) && grid[row+length][first] == '#' && grid[row+length][second] == '#' {
							numSquares++
						}
					}
				}
			}
		}
	}
	return numSquares
}

func solvePart2(grid []string) int {
	// Need to bust out some geometry
	// Given two opposite corners of a square, we can then calculate the midpoint,
	// and flip the vector (half of it) connecting those two points by 90 degrees clockwise or
	// counter clockwise to get the other points
	// If those points are whole numbers, then they exist on the grid, and if they have trees,
	// we found a square
	// We don't need to half these values initially, can do it later to work with ints as long as possible
	// we need to loop over pairs of points, so flattening the grid feels cleaner
	type Point struct {
		X, Y int
	}
	trees := make(map[Point]bool) // tree lookup
	points := []Point{}           // flattened points

	for i, row := range grid {
		for j, c := range row {
			if c == '#' {
				p := Point{i, j}
				trees[p] = true
				points = append(points, p)
			}
		}
	}

	result := 0
	// Try every pair as opposite corners
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			a := points[i]
			b := points[j]

			// diagonal vector
			dx := b.X - a.X
			dy := b.Y - a.Y

			// rotate the vector (x,y) 90 degrees counterclockwise: (-y, x)
			// rotate the vector (x,y) 90 degrees clockwise: (y, -x)
			// Calculate the other corners
			// The midpoint is (x1 + x2) / 2, (y1 + y2) / 2
			x3 := a.X + b.X - dy
			y3 := a.Y + b.Y + dx

			x4 := a.X + b.X + dy
			y4 := a.Y + b.Y - dx

			if x3%2 != 0 || y3%2 != 0 ||
				x4%2 != 0 || y4%2 != 0 {
				// Need to land on actual integer spaces
				continue
			}
			c := Point{x3 / 2, y3 / 2}
			d := Point{x4 / 2, y4 / 2}

			if trees[c] && trees[d] {
				result++
			}
		}
	}
	// Every square has 2 diagonals, so we double counted
	return result / 2
}

func main() {
	grid, err := aoc.ReadLines("days/day03/input.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("Part 1:", solvePart1(grid))
	fmt.Println("Part 2:", solvePart2(grid))
}
