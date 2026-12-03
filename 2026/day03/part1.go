package main

import "fmt"

func part1(treeMap [][]rune) int {
	squares := 0
	for i, row := range treeMap {
		for j, col := range row {
			if col == '#' {
				squares += findSquares(treeMap, i, j)
				fmt.Println(squares)
			}
		}
	}
	return squares
}

func findSquares(treeMap [][]rune, row int, col int) int {
	squaresFound := 0
	for size := 1; row+size < len(treeMap) && col+size < len(treeMap[row]); size++ {
		if treeMap[row][col+size] == '#' &&
			treeMap[row+size][col] == '#' &&
			treeMap[row+size][col+size] == '#' {
			squaresFound++
		}
	}
	return squaresFound
}
