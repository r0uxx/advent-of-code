package main

import (
	"fmt"

	"github.com/r0uxx/advent-of-code/internal/aoc"
)

func main() {
	treeMap := aoc.ReadGrid("input.txt")
	fmt.Println("Part 1:", part1(treeMap))
	// fmt.Println("Part 2:", part2(robotProgramRunes))
}
