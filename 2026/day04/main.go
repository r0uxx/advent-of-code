package main

import (
	"fmt"

	"github.com/r0uxx/advent-of-code/internal/aoc"
)

func main() {
	barcodes := aoc.ReadGrid("input.txt")
	fmt.Println("Part 1:", part1(barcodes))
	fmt.Println("Part 2:", part2(barcodes))
}
