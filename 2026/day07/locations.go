package main

import (
	"strconv"
	"strings"
)

type point struct{ x, y int }

type locations struct {
	notes map[string][]string
	found map[string]point
}

func parseLocations(input string) locations {
	l := locations{notes: map[string][]string{}, found: map[string]point{}}
	for line := range strings.SplitSeq(strings.TrimSpace(input), "\n") {
		words := strings.Fields(line)
		l.notes[words[0]] = words[2:]
	}
	return l
}

func (l locations) find(name string) point {
	if p, ok := l.found[name]; ok {
		return p
	}

	note := l.notes[name]
	var p point
	switch note[0] {
	case "at":
		p = parsePoint(note[1])
	case "between":
		a, b := l.find(note[1]), l.find(note[3])
		p = point{(a.x + b.x) / 2, (a.y + b.y) / 2}
	default:
		start, move := l.find(note[2]), parsePoint(note[0])
		p = point{start.x + move.x, start.y + move.y}
	}

	l.found[name] = p
	return p
}

func parsePoint(text string) point {
	x, y, _ := strings.Cut(text, ",")
	px, _ := strconv.Atoi(x)
	py, _ := strconv.Atoi(y)
	return point{px, py}
}
