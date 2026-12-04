package main

func part1(barcodes [][]rune) int {
	total := 0
	for _, barcode := range barcodes {
		total += shortestInstructions(barcode)
	}
	return total
}

func shortestInstructions(barcode []rune) int {
	for shortest := 1; ; shortest++ {
		if fits(barcode, shortest) {
			return shortest
		}
	}
}

func fits(barcode []rune, shortest int) bool {
	mask := make([]rune, shortest)
	for i, letter := range barcode {
		if letter == '?' {
			continue
		}
		col := i % shortest
		if mask[col] == 0 {
			mask[col] = letter
		} else if mask[col] != letter {
			return false
		}
	}
	return true
}
