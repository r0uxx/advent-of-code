package main

func part1(w wires) string {
	var fromCorners []map[string]int
	for _, corner := range w.corners() {
		fromCorners = append(fromCorners, w.stepsFrom(corner))
	}

	for light := range w {
		d := fromCorners[0][light]
		if fromCorners[1][light] == d && fromCorners[2][light] == d && fromCorners[3][light] == d {
			return light
		}
	}
	return ""
}
