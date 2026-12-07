package main

import (
	"slices"
	"strings"
)

type wires map[string][]string

func parseWires(input string) wires {
	w := wires{}
	for line := range strings.FieldsSeq(input) {
		light, others, _ := strings.Cut(line, "-")
		for other := range strings.SplitSeq(others, ",") {
			if !slices.Contains(w[light], other) {
				w[light] = append(w[light], other)
				w[other] = append(w[other], light)
			}
		}
	}
	return w
}

func (w wires) stepsFrom(start string) map[string]int {
	steps := map[string]int{start: 0}
	queue := []string{start}
	for len(queue) > 0 {
		light := queue[0]
		queue = queue[1:]
		for _, next := range w[light] {
			if _, seen := steps[next]; !seen {
				steps[next] = steps[light] + 1
				queue = append(queue, next)
			}
		}
	}
	return steps
}

func (w wires) corners() []string {
	var corners []string
	for light, neighbours := range w {
		if len(neighbours) == 2 {
			corners = append(corners, light)
		}
	}
	return corners
}

func (w wires) layout() map[string]point {
	corners := w.corners()
	fromA := w.stepsFrom(corners[0])

	edge := 0
	for _, steps := range fromA {
		edge = max(edge, steps)
	}
	edge /= 2

	var fromB map[string]int
	for _, corner := range corners[1:] {
		if fromA[corner] == edge {
			fromB = w.stepsFrom(corner)
			break
		}
	}

	layout := map[string]point{}
	for light, a := range fromA {
		col := (a - fromB[light] + edge) / 2
		layout[light] = point{a - col, col}
	}
	return layout
}
