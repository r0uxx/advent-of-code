package main

func part1(treeMap [][]rune) int {
	squares := 0
	for row := range treeMap {
		treeCols := findTrees(treeMap[row])
		squares += findSquares(treeMap, row, treeCols)
	}
	return squares
}

func findTrees(row []rune) []int {
	treeCols := []int{}
	for col, tile := range row {
		if tile == '#' {
			treeCols = append(treeCols, col)
		}
	}
	return treeCols
}

func findSquares(treeMap [][]rune, row int, treeCols []int) int {
	squaresFound := 0
	for i, left := range treeCols {
		for _, right := range treeCols[i+1:] {
			bottom := row + right - left
			if bottom >= len(treeMap) {
				break
			}
			if treeMap[bottom][left] == '#' && treeMap[bottom][right] == '#' {
				squaresFound++
			}
		}
	}
	return squaresFound
}
