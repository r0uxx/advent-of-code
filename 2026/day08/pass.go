package main

import (
	"strconv"
	"strings"
)

type pass struct {
	seed          string
	start, length int
}

func parsePass(input string) pass {
	var values []string
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		_, value, _ := strings.Cut(line, ": ")
		values = append(values, value)
	}
	start, _ := strconv.Atoi(values[1])
	length, _ := strconv.Atoi(values[2])
	return pass{values[0], start, length}
}

func extend(seed string, n int) []byte {
	s := []byte(seed)
	for step := 1; len(s) < n; step++ {
		for i := 2*step - 2; i >= step-1; i-- {
			s = append(s, s[i])
		}
	}
	return s
}
