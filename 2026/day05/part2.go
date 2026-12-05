package main

import "math"

func part2(buttons []button) int {
	return sum(reachable(buttons, math.MaxInt, 9999))
}
