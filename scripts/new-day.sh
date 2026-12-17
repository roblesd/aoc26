
#!/usr/bin/env bash

set -e

# Validate arguments
if [[ $# -ne 1 || ! "$1" =~ ^[0-9]+$ ]]; then
    echo "Usage: $0 <day>"
    exit 1
fi

DAY=$((10#$1))

if (( DAY < 1 || DAY > 25 )); then
    echo "Day must be between 1 and 25."
    exit 1
fi

DAY_PADDED=$(printf "%02d" "$DAY")
DAY_DIR="days/day${DAY_PADDED}"

# Prevent overwriting existing work
if [[ -d "$DAY_DIR" ]]; then
    echo "Error: $DAY_DIR already exists."
    exit 1
fi

mkdir -p "$DAY_DIR"

# Generate main.go
cat > "$DAY_DIR/main.go" <<EOF
package main

import (
    "fmt"
    "strings"

    "github.com/roblesd/aoc26/internal/aoc"
)

func solvePart1(input string) int {
    lines := strings.Split(strings.TrimSpace(input), "\\n")

    result := 0

    for _, line := range lines {
        // Solution
        _ = line
    }

    return result
}

func solvePart2(input string) int {
    return 0
}

func main() {
    input, err := aoc.ReadInput("${DAY_DIR}/input.txt")
    if err != nil {
        panic(err)
    }

    data := string(input)

    fmt.Println("Part 1:", solvePart1(data))
    fmt.Println("Part 2:", solvePart2(data))
}
EOF

# # Generate input.txt
# touch "$DAY_DIR/input.txt"

# # Generate example.txt
# touch "$DAY_DIR/example.txt"

# Generate main_test.go
cat > "$DAY_DIR/main_test.go" <<'EOF'
package main

import "testing"

func TestPart1(t *testing.T) {
    input := ``
    got := solvePart1(input)
    want := 0

    if got != want {
        t.Errorf("solvePart1() = %d, want %d", got, want)
    }
}

func TestPart2(t *testing.T) {
    input := ``
    got := solvePart2(input)
    want := 0

    if got != want {
        t.Errorf("solvePart2() = %d, want %d", got, want)
    }
}
EOF

echo "Created $DAY_DIR successfully!"
