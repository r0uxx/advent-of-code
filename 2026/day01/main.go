package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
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

	fmt.Println("Part 1:", part1(numbers))
	// fmt.Println("Part 2:", part2(numbers))
}
