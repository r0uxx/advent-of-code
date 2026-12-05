package main

import (
	"fmt"

	"github.com/r0uxx/advent-of-code/internal/aoc"
)

func main() {
	buttons := parseButtons(aoc.ReadInput("input.txt"))
	fmt.Println("Part 1:", part1(buttons))
	fmt.Println("Part 2:", part2(buttons))
}
