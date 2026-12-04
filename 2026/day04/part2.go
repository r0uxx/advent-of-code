package main

func part2(barcodes [][]rune) int {
	var all []rune
	for _, code := range barcodes {
		all = append(all, code...)
	}
	return shortestInstructions(all)
}
