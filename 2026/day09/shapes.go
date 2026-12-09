package main

const (
	up    = 1
	right = 2
	down  = 4
	left  = 8
)

var shapeFor = map[int]rune{
	up + down:    '|',
	left + right: '-',
	down + right: 'F',
	down + left:  '7',
	up + right:   'L',
	up + left:    'J',
}

var directionsOf = map[rune][]int{
	'|': {up, down},
	'-': {left, right},
	'F': {down, right},
	'7': {down, left},
	'L': {up, right},
	'J': {up, left},
}

var cost = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func flip(direction int) int {
	switch direction {
	case up:
		return down
	case down:
		return up
	case left:
		return right
	}
	return left
}

func move(row, col, direction int) (int, int) {
	switch direction {
	case up:
		return row - 1, col
	case down:
		return row + 1, col
	case left:
		return row, col - 1
	}
	return row, col + 1
}

func addUp(directions map[int]bool) int {
	total := 0
	for direction := range directions {
		total += direction
	}
	return total
}
