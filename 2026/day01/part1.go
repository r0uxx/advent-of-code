package main

import (
	"cmp"
	"maps"
	"slices"
)

func part1(ids []int) int {
	idCounterMap := make(map[int]int)

	for _, id := range ids {
		idCounterMap[id]++
	}

	ranked := slices.Collect(maps.Keys(idCounterMap))
	slices.SortFunc(ranked, func(a, b int) int {
		return cmp.Compare(idCounterMap[b], idCounterMap[a])
	})

	res := 1
	topIDs := ranked[:min(3, len(ranked))]
	for _, id := range topIDs {
		res *= id
	}

	return res
}
