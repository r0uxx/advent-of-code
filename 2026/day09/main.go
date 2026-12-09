package main

import (
	"fmt"

	"github.com/r0uxx/advent-of-code/internal/aoc"
)

func main() {
	grid := aoc.ReadGrid("input.txt")
	fmt.Println("Part 1:", part1(grid))
}
