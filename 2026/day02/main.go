package main

import (
	"fmt"

	"github.com/r0uxx/advent-of-code/internal/aoc"
)

func main() {
	robotProgram := aoc.ReadInput("input.txt")
	robotProgramRunes := []rune(robotProgram)
	fmt.Println("Part 1:", part1(robotProgramRunes))
	fmt.Println("Part 2:", part2(robotProgramRunes))
}
