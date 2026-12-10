package main

import (
	"slices"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/path"
	"github.com/liennie/AdventOfCode/pkg/space"
)

type region struct {
	region   map[space.Point]rune
	robots   []space.Point
	shelters []space.Point
}

func parse(filename string) []*region {
	regions := []*region{}

	for block := range load.Blocks(filename) {
		region := &region{
			region: map[space.Point]rune{},
		}
		load.GridFromLines(block, func(p space.Point, r rune) {
			if r == 'S' {
				region.shelters = append(region.shelters, p)
				r = '.'
			} else if r == '@' {
				region.robots = append(region.robots, p)
				r = '.'
			}

			region.region[p] = r
		})
		regions = append(regions, region)
	}

	return regions
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	regions := parse(filename)

	// Part 1
	total := 1
	for _, region := range regions {
		sum := 0
		for _, robot := range region.robots {
			_, l, err := path.Shortest(
				path.GraphFunc[space.Point](func(n space.Point) (edges []path.Edge[space.Point]) {
					for d := range space.Orthogonal() {
						if region.region[n.Add(d)] == '.' {
							edges = append(edges, path.Edge[space.Point]{
								Len: 1,
								To:  n.Add(d),
							})
						}
					}
					return
				}),
				robot,
				path.EndFunc[space.Point](func(n space.Point) bool {
					return slices.Contains(region.shelters, n)
				}),
			)
			evil.Err(err)

			sum += l
		}
		total *= sum
	}
	log.Part1(total)

	// Part 2
	log.Part2(nil)
}
