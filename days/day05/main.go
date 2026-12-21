package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/roblesd/aoc26/internal/aoc"
)

// Day 5: Rhythmic Factory
// For Part 1, we need an instruction parser
// we could make a representation for the current number,
// but I think we can get away with using a string, and casting as needed
// Then, we also need to generate all permutations of 3 button presses

type Kind int

// button operation representation
const (
	Num Kind = iota
	Div
	Mul
	Replace
	Oct
	Bksp
)

type Button struct {
	Kind Kind
	A, B int
}

// Given a string, parse it into a button data representation
func parseButton(s string) (Button, error) {
	if len(s) < 3 || s[0] != '[' || s[len(s)-1] != ']' {
		return Button{}, fmt.Errorf("bad button %q", s)
	}
	body := s[1 : len(s)-1] // grab the important info
	switch body {
	case "oct":
		return Button{Kind: Oct}, nil
	case "bksp":
		return Button{Kind: Bksp}, nil
	}

	// A->B operator
	if a, b, ok := strings.Cut(body, "->"); ok {
		x, err1 := strconv.Atoi(a)
		y, err2 := strconv.Atoi(b)
		if err1 != nil || err2 != nil {
			return Button{}, fmt.Errorf("bad replace")
		}
		return Button{Kind: Replace, A: x, B: y}, nil
	}

	// prefix ops
	switch body[0] {
	case '/', '*':
		n, err := strconv.Atoi(body[1:])
		if err != nil {
			return Button{}, fmt.Errorf("bad operand in %q", s)
		}
		k := Div
		if body[0] == '*' {
			k = Mul
		}
		return Button{Kind: k, A: n}, nil
	}

	// [A] button case
	n, err := strconv.Atoi(body)
	if err != nil {
		return Button{}, fmt.Errorf("unknown button %q", s)
	}
	return Button{Kind: Num, A: n}, nil
}

// apply the button press to a number, if valid
func (b Button) Apply(x int) (int, bool) {
	switch b.Kind {
	case Num:
		return x*10 + b.A, true
	case Mul:
		return x * b.A, true
	case Div:
		return x / b.A, true
	case Bksp:
		return x / 10, true
	case Oct:
		s := strconv.FormatInt(int64(x), 8)
		n, err := strconv.Atoi(s)
		if err != nil {
			return x, false // overflow
		}
		return n, true
	case Replace:
		s := strconv.Itoa(x)
		s = strings.ReplaceAll(s, strconv.Itoa(b.A), strconv.Itoa(b.B))
		n, err := strconv.Atoi(s)
		if err != nil {
			return x, false //overflow
		}
		return n, true
	}
	return x, false
}

func processInput(input string) []Button {
	raw := strings.Fields(input)
	buttons := make([]Button, 0, len(raw))
	// parse the strings into buttons
	for _, s := range raw {
		b, err := parseButton(s)
		if err != nil {
			log.Fatal(err)
		}
		buttons = append(buttons, b)
	}
	return buttons
}

func solvePart1(input string) int {
	buttons := processInput(input)

	set := make(map[int]struct{})
	maxSeq := 3

	var walk func(val, depth int)

	walk = func(val, depth int) {
		if depth == maxSeq {
			return
		}
		for _, b := range buttons {
			next, ok := b.Apply(val)
			if !ok {
				continue // invalid press, prune subtree
			}
			set[next] = struct{}{}
			walk(next, depth+1)
		}
	}

	walk(0, 0)
	total := 0
	for k, _ := range set {
		total += k
	}
	return total
}

func solvePart2(input string) int {
	buttons := processInput(input)

	seen := make(map[int]struct{})

	var walk func(val int)

	walk = func(val int) {
		for _, b := range buttons {
			next, ok := b.Apply(val)
			if !ok {
				continue // invalid press, prune subtree
			}
			if next > 9999 || next == 0 { // more than 4 digits not allowed
				continue
			}
			if _, dup := seen[next]; dup {
				continue // already explored from here
			}
			seen[next] = struct{}{}
			walk(next)
		}
	}

	walk(0)
	total := 0
	for k := range seen {
		total += k
	}
	return total
}

func main() {
	input, err := aoc.ReadInput("days/day05/input.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("Part 1:", solvePart1(input))
	fmt.Println("Part 2:", solvePart2(input))
}
