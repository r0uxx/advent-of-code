package main

import (
	"fmt"

	"github.com/r0uxx/advent-of-code/internal/aoc"
)

func main() {
	l := parseLocations(aoc.ReadInput("input.txt"))
	shovel := part1(l)
	fmt.Printf("Part 1: %d,%d\n", shovel.x, shovel.y)
}
