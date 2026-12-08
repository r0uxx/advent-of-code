package main

func part2(p pass) string {
	start := p.start - 1 + 100000000000000
	end := start + p.length

	steps := 0
	for size := len(p.seed); size < end; size += steps {
		steps++
	}
	limit := 2 * steps

	s := []byte(p.seed)
	var password []byte
	size := len(s)
	for step := 1; size < end; step++ {
		if size >= limit && size+step <= start {
			size += step
			continue
		}
		for i := 2*step - 2; i >= step-1; i-- {
			if size < limit {
				s = append(s, s[i])
			}
			if size >= start && size < end {
				password = append(password, s[i])
			}
			size++
		}
	}
	return string(password)
}
