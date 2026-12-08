package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/ints"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/seq"
	"github.com/liennie/AdventOfCode/pkg/set"
	"github.com/liennie/AdventOfCode/pkg/space"
)

func parse(filename string) map[int]set.Set[int] {
	conns := map[int]set.Set[int]{}

	for line := range load.File(filename) {
		fromStr, toList, ok := strings.Cut(line, "-")
		evil.Assert(ok, "wrong line format %q", line)

		from := evil.Atoi(fromStr)
		to := evil.Split(toList, ",")
		for _, t := range to {
			if conns[from] == nil {
				conns[from] = set.New(t)
			} else {
				conns[from].Add(t)
			}

			if conns[t] == nil {
				conns[t] = set.New(from)
			} else {
				conns[t].Add(from)
			}
		}
	}

	return conns
}

func translate(system map[space.Point]int, v space.Point) map[space.Point]int {
	res := make(map[space.Point]int, len(system))
	for c, id := range system {
		res[c.Add(v)] = id
	}
	return res
}

func rotate(system map[space.Point]int, pivot space.Point) map[space.Point]int {
	res := make(map[space.Point]int, len(system))
	for c, id := range system {
		res[c.Sub(pivot).Rot90(1).Add(pivot)] = id
	}
	return res
}

func flip(system map[space.Point]int, pivot space.Point) map[space.Point]int {
	res := make(map[space.Point]int, len(system))
	for c, id := range system {
		res[c.Sub(pivot).Mul(space.Point{X: -1, Y: 1}).Add(pivot)] = id
	}
	return res
}

func correct(system map[space.Point]int, target map[int]space.Point) bool {
	for id, c := range target {
		if system[c] != id {
			return false
		}
	}
	return true
}

func reposition(system map[space.Point]int, target map[int]space.Point) map[space.Point]int {
	if len(target) == 0 {
		return system
	}

	pivot := space.Point{}
	pivotID := 0
	for id, c := range target {
		pivot = c
		pivotID = id
		break
	}

	for c, id := range system {
		if id == pivotID {
			system = translate(system, pivot.Sub(c))
			break
		}
	}

	if correct(system, target) {
		return system
	}

	for range 3 {
		system = rotate(system, pivot)
		if correct(system, target) {
			return system
		}
	}

	system = flip(system, pivot)
	if correct(system, target) {
		return system
	}

	for range 3 {
		system = rotate(system, pivot)
		if correct(system, target) {
			return system
		}
	}

	evil.Panic("could not find the correct position")
	return system
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	conns := parse(filename)

	// Part 1
	l := ints.Sqrt(len(conns))
	evil.Assert(l%2 == 1, "square side length is not odd")

	system := map[space.Point]int{}

	found := false
	for from, to := range conns {
		if len(to) == 2 {
			found = true
			system[space.Point{X: 0, Y: 0}] = from
			break
		}
	}
	evil.Assert(found, "found no corner for %v", space.Point{X: 0, Y: 0})

	for x := 1; x < l; x++ {
		found := false
		for c := range conns[system[space.Point{X: x - 1, Y: 0}]] {
			if c == system[space.Point{X: x - 2, Y: 0}] {
				continue
			}

			if len(conns[c]) == 3 || len(conns[c]) == 2 {
				found = true
				system[space.Point{X: x, Y: 0}] = c
				break
			}
		}
		evil.Assert(found, "found no light for %v", space.Point{X: x, Y: 0})
	}

	for y := 1; y < l; y++ {
		found := false
		for c := range conns[system[space.Point{X: 0, Y: y - 1}]] {
			if c == system[space.Point{X: 0, Y: y - 2}] {
				continue
			}
			if c == system[space.Point{X: y, Y: 0}] {
				continue
			}

			if len(conns[c]) == 3 || len(conns[c]) == 2 {
				found = true
				system[space.Point{X: 0, Y: y}] = c
				break
			}
		}
		evil.Assert(found, "found no light for %v", space.Point{X: 0, Y: y})
	}

	for y := 1; y < l; y++ {
		for x := 1; x < l; x++ {
			i := set.Intersection(conns[system[space.Point{X: x - 1, Y: y}]], conns[system[space.Point{X: x, Y: y - 1}]])
			i.Remove(system[space.Point{X: x - 1, Y: y - 1}])
			evil.Assert(len(i) == 1, "wrong number of candidates for %v: %v", space.Point{X: x, Y: y}, i)

			system[space.Point{X: x, Y: y}] = seq.First(i.All())
		}
	}

	log.Part1(system[space.Point{X: l / 2, Y: l / 2}])

	// Part 2
	target := map[int]space.Point{}
	targetID := 0
	switch filepath.Base(filename) {
	case "test.txt":
		target[1] = space.Point{X: 11, Y: 20}
		target[2] = space.Point{X: 10, Y: 22}
		target[3] = space.Point{X: 12, Y: 20}
		targetID = 7

	case "input.txt":
		target[1] = space.Point{X: 47, Y: 30}
		target[2] = space.Point{X: 29, Y: 59}
		target[3] = space.Point{X: 56, Y: 35}
		targetID = 2026
	}

	for c, id := range reposition(system, target) {
		if id == targetID {
			log.Part2(fmt.Sprintf("%d,%d", c.X, c.Y))
		}
	}
}
