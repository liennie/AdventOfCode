package main

import (
	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/space"
)

func parse(filename string) (map[space.Point]rune, []space.Point) {
	grid := map[space.Point]rune{}
	trees := []space.Point{}

	load.Grid(filename, func(p space.Point, r rune) {
		grid[p] = r
		if r == '#' {
			trees = append(trees, p)
		}
	})

	return grid, trees
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	grid, trees := parse(filename)

	// Part 1
	squares := 0
	for _, tree := range trees {
		min := tree
		max := tree.Add(space.Point{X: 1, Y: 1})

		for grid[max] != 0 {
			if grid[max] == '#' && grid[space.Point{X: min.X, Y: max.Y}] == '#' && grid[space.Point{X: max.X, Y: min.Y}] == '#' {
				squares++
			}
			max = max.Add(space.Point{X: 1, Y: 1})
		}
	}
	log.Part1(squares)

	// Part 2
	log.Part2(nil)
}
