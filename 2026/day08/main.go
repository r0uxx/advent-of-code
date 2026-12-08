package main

import (
	"fmt"

	"github.com/r0uxx/advent-of-code/internal/aoc"
)

func main() {
	p := parsePass(aoc.ReadInput("input.txt"))
	fmt.Println("Part 1:", part1(p))
}
