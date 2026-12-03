package aoc

import (
	"log"
	"os"
	"strconv"
	"strings"
)

func ReadInts(path string) []int {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}

	numbers := []int{}
	for word := range strings.FieldsSeq(string(data)) {
		number, err := strconv.Atoi(word)
		if err != nil {
			log.Fatalf("Got: %q", word)
		}
		numbers = append(numbers, number)
	}

	return numbers
}

func ReadInput(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}

	return string(data)
}

func ReadGrid(path string) [][]rune {
	grid := [][]rune{}
	for line := range strings.FieldsSeq(ReadInput(path)) {
		grid = append(grid, []rune(line))
	}

	return grid
}
