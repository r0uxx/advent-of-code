package main

import "slices"

func part1(board [][]rune) int {
	height := len(board)
	width := len(board[0])
	total := 0

	for row := range height {
		for col := range width {
			total += printTime(board, row, col)
		}
	}

	if board[0][0] == '.' {
		board[0][0] = 'F'
		total += printTime(board, 0, 0)
	}
	if board[0][width-1] == '.' {
		board[0][width-1] = '7'
		total += printTime(board, 0, width-1)
	}
	if board[height-1][0] == '.' {
		board[height-1][0] = 'L'
		total += printTime(board, height-1, 0)
	}
	if board[height-1][width-1] == '.' {
		board[height-1][width-1] = 'J'
		total += printTime(board, height-1, width-1)
	}

	for {
		placedTrace := false
		for row := range height {
			for col := range width {
				if board[row][col] != '.' {
					continue
				}
				shape, found := deduce(board, row, col)
				if found {
					board[row][col] = shape
					total += printTime(board, row, col)
					placedTrace = true
				}
			}
		}
		if !placedTrace {
			break
		}
	}

	return total
}

func printTime(board [][]rune, row, col int) int {
	factor := 1 + row + 1000*col
	return cost[board[row][col]] * factor
}

func deduce(board [][]rune, row, col int) (rune, bool) {
	canConnect := map[int]bool{up: true, right: true, down: true, left: true}
	mustConnect := map[int]bool{}

	for _, direction := range []int{up, right, down, left} {
		nextRow, nextCol := move(row, col, direction)

		if nextRow < 0 || nextRow >= len(board) || nextCol < 0 || nextCol >= len(board[0]) {
			delete(canConnect, direction)
			continue
		}

		neighbour := board[nextRow][nextCol]
		if neighbour == '#' {
			delete(canConnect, direction)
			continue
		}
		if neighbour == '.' {
			continue
		}

		pointsBackAtMe := slices.Contains(directionsOf[neighbour], flip(direction))
		if pointsBackAtMe {
			mustConnect[direction] = true
		} else {
			delete(canConnect, direction)
		}
	}

	if len(mustConnect) == 2 {
		return shapeFor[addUp(mustConnect)], true
	}
	if len(canConnect) == 2 {
		return shapeFor[addUp(canConnect)], true
	}
	return 0, false
}
