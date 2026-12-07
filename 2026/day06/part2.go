package main

import "fmt"

type point struct{ x, y int }

func (p point) plus(q point) point {
	return point{p.x + q.x, p.y + q.y}
}

func (p point) minus(q point) point {
	return point{p.x - q.x, p.y - q.y}
}

func (p point) rotate() point {
	return point{-p.y, p.x}
}

func (p point) flip() point {
	return point{-p.x, p.y}
}

func (p point) String() string {
	return fmt.Sprintf("%d,%d", p.x, p.y)
}

func part2(w wires) point {
	pinned := map[string]point{"1": {47, 30}, "2": {29, 59}, "3": {56, 35}}
	return place(w, pinned, "2026")
}

func place(w wires, pinned map[string]point, target string) point {
	grid := w.layout()

	for range 2 {
		for range 4 {
			slide := pinned["1"].minus(grid["1"])
			if grid["2"].plus(slide) == pinned["2"] && grid["3"].plus(slide) == pinned["3"] {
				return grid[target].plus(slide)
			}
			turnAll(grid, point.rotate)
		}
		turnAll(grid, point.flip)
	}
	return point{}
}

func turnAll(grid map[string]point, turn func(point) point) {
	for light, p := range grid {
		grid[light] = turn(p)
	}
}
