package aoc

import (
	"os"
	"strings"
)

func ReadInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\n"), nil
}

func ReadLines(path string) ([]string, error) {
	input, err := ReadInput(path)
	if err != nil {
		return nil, err
	}

	return strings.Split(input, "\n"), nil
}
