package main

func part2(program []rune) int {
	waypointsRunes := []rune("roygbv")
	lenWaypoints := len(waypointsRunes)

	counts := map[rune]int{}
	for _, color := range program {
		counts[color]++
	}

	position, distance := 0, 0
	for range len(program) {
		steps := lenWaypoints

		for counts[waypointsRunes[position]] == 0 {
			position = (position - 1 + lenWaypoints) % lenWaypoints
			steps--
		}

		counts[waypointsRunes[position]]--
		distance += steps
	}

	return distance
}
