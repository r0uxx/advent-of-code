package main

type spot struct {
	row, col int
}

func part1(regions [][][]rune) int {
	product := 1
	for _, region := range regions {
		product *= fewestInstructions(region)
	}
	return product
}

func fewestInstructions(region [][]rune) int {
	total := 0
	for row := range region {
		for col := range region[row] {
			if region[row][col] == '@' {
				total += stepsToShelter(region, spot{row, col})
			}
		}
	}
	return total
}

func stepsToShelter(region [][]rune, robot spot) int {
	steps := map[spot]int{robot: 0}
	queue := []spot{robot}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if region[current.row][current.col] == 'S' {
			return steps[current]
		}

		for _, next := range []spot{
			{current.row - 1, current.col},
			{current.row + 1, current.col},
			{current.row, current.col - 1},
			{current.row, current.col + 1},
		} {
			if region[next.row][next.col] == '#' {
				continue
			}
			if _, visited := steps[next]; visited {
				continue
			}
			steps[next] = steps[current] + 1
			queue = append(queue, next)
		}
	}

	return 0
}
