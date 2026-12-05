package main

import (
	"strconv"
	"strings"
)

type button func(screen int) int

func parseButtons(input string) []button {
	var buttons []button
	for label := range strings.FieldsSeq(input) {
		buttons = append(buttons, parseButton(strings.Trim(label, "[]")))
	}
	return buttons
}

func parseButton(label string) button {
	switch {
	case label == "oct":
		return func(n int) int { return toInt(strconv.FormatInt(int64(n), 8)) }
	case label == "bksp":
		return func(n int) int { return n / 10 }
	case strings.HasPrefix(label, "*"):
		factor := toInt(label[1:])
		return func(n int) int { return n * factor }
	case strings.HasPrefix(label, "/"):
		divisor := toInt(label[1:])
		return func(n int) int { return n / divisor }
	case strings.Contains(label, "->"):
		from, to, _ := strings.Cut(label, "->")
		return func(n int) int { return toInt(strings.ReplaceAll(strconv.Itoa(n), from, to)) }
	default:
		return func(n int) int { return toInt(strconv.Itoa(n) + label) }
	}
}

func toInt(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		panic(err)
	}
	return n
}
