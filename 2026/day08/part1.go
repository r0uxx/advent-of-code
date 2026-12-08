package main

func part1(p pass) string {
	end := p.start - 1 + p.length
	return string(extend(p.seed, end)[p.start-1 : end])
}
