package main

import (
	"fmt"

	"github.com/r0uxx/advent-of-code/internal/aoc"
)

func main() {
	numbers := aoc.ReadInts("input.txt")

	fmt.Println("Part 1:", part1(numbers))
	fmt.Println("Part 2:", part2(numbers))
}
