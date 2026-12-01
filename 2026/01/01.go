package main

import (
	"cmp"
	"maps"
	"slices"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/ints"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
)

func parse(filename string) []int {
	return evil.SliceAtoi(load.Slice(filename))
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	ids := parse(filename)

	// Part 1
	counts := map[int]int{}
	for _, id := range ids {
		counts[id]++
	}

	sorted := slices.SortedFunc(
		maps.Keys(counts),
		func(a, b int) int { return -cmp.Compare(counts[a], counts[b]) },
	)

	log.Part1(ints.Product(sorted[:3]...))

	// Part 2
	log.Part2(ints.Product(sorted[len(sorted)-3:]...))
}
