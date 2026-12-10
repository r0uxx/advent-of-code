package main

import (
	"fmt"
	"strings"

	"github.com/r0uxx/advent-of-code/internal/aoc"
)

func main() {
	regions := []([][]rune){}
	for block := range strings.SplitSeq(strings.TrimSpace(aoc.ReadInput("input.txt")), "\n\n") {
		region := [][]rune{}
		for line := range strings.FieldsSeq(block) {
			region = append(region, []rune(line))
		}
		regions = append(regions, region)
	}

	fmt.Println("Part 1:", part1(regions))
}
