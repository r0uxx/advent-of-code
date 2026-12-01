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
