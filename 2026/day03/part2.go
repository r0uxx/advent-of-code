package main

func part2(treeMap [][]rune) int {
	treeColsByRow := [][]int{}
	for _, row := range treeMap {
		treeColsByRow = append(treeColsByRow, findTrees(row))
	}

	squares := 0
	for row, treeCols := range treeColsByRow {
		for _, col := range treeCols {
			squares += findRotatedSquares(treeMap, treeColsByRow, row, col)
		}
	}
	return squares
}

func findRotatedSquares(treeMap [][]rune, treeColsByRow [][]int, row int, col int) int {
	squaresFound := 0
	for cornerRow := row; cornerRow < len(treeColsByRow); cornerRow++ {
		for _, cornerCol := range treeColsByRow[cornerRow] {
			if cornerCol <= col {
				continue
			}
			down := cornerRow - row
			right := cornerCol - col
			if isTree(treeMap, row+right, col-down) &&
				isTree(treeMap, cornerRow+right, cornerCol-down) {
				squaresFound++
			}
		}
	}
	return squaresFound
}

func isTree(treeMap [][]rune, row int, col int) bool {
	return row >= 0 && row < len(treeMap) &&
		col >= 0 && col < len(treeMap[row]) &&
		treeMap[row][col] == '#'
}
