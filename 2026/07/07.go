package main

import (
	"fmt"
	"strings"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/space"
)

type location interface {
	point(string, locations) space.Point
}

type coordLocation space.Point

func (l coordLocation) point(string, locations) space.Point {
	return space.Point(l)
}

type offsetLocation struct {
	from   string
	offset space.Point
}

func (l offsetLocation) point(name string, locations locations) space.Point {
	p := locations.point(l.from).Add(l.offset)
	locations[name] = coordLocation(p)
	return p
}

type betweenlocation struct {
	a, b string
}

func (l betweenlocation) point(name string, locations locations) space.Point {
	a := locations.point(l.a)
	b := locations.point(l.b)

	s := a.Add(b)
	evil.Assert(s.X%2 == 0, "odd coord between %v %v", a, b)
	evil.Assert(s.Y%2 == 0, "odd coord between %v %v", a, b)

	p := s.Div(space.Point{X: 2, Y: 2})
	locations[name] = coordLocation(p)
	return p
}

type locations map[string]location

func (l locations) point(name string) space.Point {
	return l[name].point(name, l)
}

func parseCoords(coords string) space.Point {
	x, y, ok := strings.Cut(coords, ",")
	evil.Assert(ok, "invalid coords format %q", coords)
	return space.Point{
		X: evil.Atoi(x),
		Y: evil.Atoi(y),
	}
}

func parse(filename string) locations {
	res := locations{}

	for line := range load.File(filename) {
		name, loc, ok := strings.Cut(line, " is ")
		evil.Assert(ok, "invalid line format %q", line)

		if coords, ok := strings.CutPrefix(loc, "at "); ok {
			res[name] = coordLocation(parseCoords(coords))

		} else if offset, from, ok := strings.Cut(loc, " from "); ok {
			res[name] = offsetLocation{
				from:   from,
				offset: parseCoords(offset),
			}

		} else if between, ok := strings.CutPrefix(loc, "between "); ok {
			a, b, ok := strings.Cut(between, " and ")
			evil.Assert(ok, "invalid between format %q", between)
			res[name] = betweenlocation{
				a: a,
				b: b,
			}

		} else {
			evil.Panic("invalid line location %q", loc)
		}
	}

	return res
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	locations := parse(filename)

	// Part 1
	shovel := locations.point("SHOVEL")
	log.Part1(fmt.Sprintf("%d,%d", shovel.X, shovel.Y))

	// Part 2
	log.Part2(nil)
}
