package main

import (
	"fmt"
	"strings"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/ints"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/set"
	"github.com/liennie/AdventOfCode/pkg/space"
)

type location interface {
	point(string, locations) space.Point
	xrow(string) (map[string]int, int)
	yrow(string) (map[string]int, int)
}

type coordLocation space.Point

func (l coordLocation) point(string, locations) space.Point {
	return space.Point(l)
}

func (l coordLocation) xrow(name string) (map[string]int, int) {
	return map[string]int{name: 1}, l.X
}

func (l coordLocation) yrow(name string) (map[string]int, int) {
	return map[string]int{name: 1}, l.Y
}

type offsetLocation struct {
	from   string
	offset space.Point
}

func (l offsetLocation) point(name string, locations locations) space.Point {
	p := locations.point(l.from).Add(l.offset)
	locations[name] = append([]location{coordLocation(p)}, locations[name]...)
	return p
}

func (l offsetLocation) xrow(name string) (map[string]int, int) {
	return map[string]int{name: 1, l.from: -1}, l.offset.X
}

func (l offsetLocation) yrow(name string) (map[string]int, int) {
	return map[string]int{name: 1, l.from: -1}, l.offset.Y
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
	locations[name] = append([]location{coordLocation(p)}, locations[name]...)
	return p
}

func (l betweenlocation) xrow(name string) (map[string]int, int) {
	return map[string]int{name: 2, l.a: -1, l.b: -1}, 0
}

func (l betweenlocation) yrow(name string) (map[string]int, int) {
	return map[string]int{name: 2, l.a: -1, l.b: -1}, 0
}

type locations map[string][]location

func (l locations) point(name string) space.Point {
	return l[name][0].point(name, l)
}

func parseCoords(coords string) space.Point {
	x, y, ok := strings.Cut(coords, ",")
	evil.Assert(ok, "invalid coords format %q", coords)
	return space.Point{
		X: evil.Atoi(x),
		Y: evil.Atoi(y),
	}
}

type dependencies map[string]set.String

func (d dependencies) oneWayAdd(a, b string) {
	s := d[a]
	if s == nil {
		s = set.New(b)
		d[a] = s
	} else {
		d[a].Add(b)
	}
}

func (d dependencies) add(a, b string) {
	d.oneWayAdd(a, b)
	d.oneWayAdd(b, a)
}

func (d dependencies) allDepsFor(name string) set.String {
	res := set.String{}
	toAdd := set.New(name)
	for len(toAdd) > 0 {
		n, _ := toAdd.Pop()
		if res.Contains(n) {
			continue
		}

		res.Add(n)
		toAdd.AddSeq(d[n].All())
	}
	return res
}

func parse(filename string) (locations, dependencies) {
	res := locations{}
	deps := dependencies{}

	for line := range load.File(filename) {
		name, loc, ok := strings.Cut(line, " is ")
		evil.Assert(ok, "invalid line format %q", line)

		if coords, ok := strings.CutPrefix(loc, "at "); ok {
			res[name] = append(res[name], coordLocation(parseCoords(coords)))

		} else if offset, from, ok := strings.Cut(loc, " from "); ok {
			res[name] = append(res[name], offsetLocation{
				from:   from,
				offset: parseCoords(offset),
			})
			deps.add(name, from)

		} else if between, ok := strings.CutPrefix(loc, "between "); ok {
			a, b, ok := strings.Cut(between, " and ")
			evil.Assert(ok, "invalid between format %q", between)
			res[name] = append(res[name], betweenlocation{
				a: a,
				b: b,
			})
			deps.add(name, a)
			deps.add(name, b)
			deps.add(a, b)

		} else {
			evil.Panic("invalid line location %q", loc)
		}
	}

	return res, deps
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	locations, deps := parse(filename)

	// Part 1
	shovel := locations.point("SHOVEL")
	log.Part1(fmt.Sprintf("%d,%d", shovel.X, shovel.Y))

	// Part 2
	d := deps.allDepsFor("X")
	for k := range locations {
		if !d.Contains(k) {
			delete(locations, k)
		}
	}

	g := ints.NewNamedGauss()
	for name, ll := range locations {
		for _, l := range ll {
			g.AddRow(l.xrow(name))
		}
	}
	xres, err := g.Solve()
	evil.Err(err)

	g = ints.NewNamedGauss()
	for name, ll := range locations {
		for _, l := range ll {
			g.AddRow(l.yrow(name))
		}
	}
	yres, err := g.Solve()
	evil.Err(err)

	evil.Assert(xres["X"].D == 1, "fractional x result, %v", xres["X"])
	evil.Assert(yres["X"].D == 1, "fractional y result, %v", yres["X"])

	log.Part2(fmt.Sprintf("%d,%d", xres["X"].N, yres["X"].N))
}
