package main

import "math"

func part1(buttons []button) int {
	return sum(reachable(buttons, 3, math.MaxInt))
}

func reachable(buttons []button, maxPresses, largest int) map[int]bool {
	seen := map[int]bool{0: true}
	newest := []int{0}

	for presses := 0; presses < maxPresses && len(newest) > 0; presses++ {
		var next []int
		for _, screen := range newest {
			for _, press := range buttons {
				result := press(screen)
				if result <= largest && !seen[result] {
					seen[result] = true
					next = append(next, result)
				}
			}
		}
		newest = next
	}
	return seen
}

func sum(numbers map[int]bool) int {
	total := 0
	for n := range numbers {
		total += n
	}
	return total
}
