package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/set"
)

type instruction interface {
	apply(int) int
	rev(set.RangeSet) set.RangeSet
}

type addInstruction int

func (i addInstruction) apply(acc int) int {
	return acc + int(i)
}

func (i addInstruction) rev(acc set.RangeSet) set.RangeSet {
	res := set.RangeSet{}
	for r := range acc {
		res.Add(set.Range{
			Min: r.Min - int(i),
			Max: r.Max - int(i),
		})
	}
	return res
}

func (i addInstruction) String() string {
	return fmt.Sprintf("acc = acc + %d", int(i))
}

type subInstruction int

func (i subInstruction) apply(acc int) int {
	return int(i) - acc
}

func (i subInstruction) rev(acc set.RangeSet) set.RangeSet {
	res := set.RangeSet{}
	for r := range acc {
		res.Add(set.Range{
			Min: int(i) - r.Max,
			Max: int(i) - r.Min,
		})
	}
	return res
}

func (i subInstruction) String() string {
	return fmt.Sprintf("acc = %d - acc", int(i))
}

type ltInstruction struct {
	threshold int
	next      instruction
}

func (i ltInstruction) apply(acc int) int {
	if acc < i.threshold {
		return i.next.apply(acc)
	}
	return acc
}

func (i ltInstruction) rev(acc set.RangeSet) set.RangeSet {
	res := set.RangeSet{}
	for r := range acc {
		res.Add(r.Intersection(set.Range{Min: i.threshold, Max: math.MaxInt}))
	}
	for r := range i.next.rev(acc) {
		res.Add(r.Intersection(set.Range{Min: math.MinInt, Max: i.threshold - 1}))
	}
	res.Fuse()
	return res
}

func (i ltInstruction) String() string {
	return fmt.Sprintf("%s if acc < %d", i.next, i.threshold)
}

type gtInstruction struct {
	threshold int
	next      instruction
}

func (i gtInstruction) apply(acc int) int {
	if acc > i.threshold {
		return i.next.apply(acc)
	}
	return acc
}

func (i gtInstruction) rev(acc set.RangeSet) set.RangeSet {
	res := set.RangeSet{}
	for r := range acc {
		res.Add(r.Intersection(set.Range{Min: math.MinInt, Max: i.threshold}))
	}
	for r := range i.next.rev(acc) {
		res.Add(r.Intersection(set.Range{Min: i.threshold + 1, Max: math.MaxInt}))
	}
	res.Fuse()
	return res
}

func (i gtInstruction) String() string {
	return fmt.Sprintf("%s if acc > %d", i.next, i.threshold)
}

func parse(filename string) []instruction {
	instructions := []instruction{}
	for line := range load.File(filename) {
		line, cond, hasCond := strings.Cut(line, " if acc ")

		line, ok := strings.CutPrefix(line, "acc = ")
		evil.Assert(ok, "invalid instruction format %q", line)

		var i instruction
		if n, ok := strings.CutSuffix(line, " - acc"); ok {
			i = subInstruction(evil.Atoi(n))
		} else if n, ok := strings.CutPrefix(line, "acc + "); ok {
			i = addInstruction(evil.Atoi(n))
		} else {
			evil.Panic("unrecognized instruction %q", line)
		}

		if hasCond {
			if n, ok := strings.CutPrefix(cond, "< "); ok {
				i = ltInstruction{
					threshold: evil.Atoi(n),
					next:      i,
				}
			} else if n, ok := strings.CutPrefix(cond, "> "); ok {
				i = gtInstruction{
					threshold: evil.Atoi(n),
					next:      i,
				}
			} else {
				evil.Panic("unrecognized condition %q", cond)
			}
		}

		instructions = append(instructions, i)
	}
	return instructions
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	instructions := parse(filename)

	// Part 1
	acc := 2026
	for _, i := range instructions {
		acc = i.apply(acc)
	}
	log.Part1(acc)

	// Part 2
	loc := set.RangeSet{}
	loc.Add(set.Range{Min: 2026, Max: 2026})
	for j := len(instructions) - 1; j >= 0; j-- {
		log.Printf("instruction %d len %d, rcnt %d", j, loc.Len(), len(loc))
		i := instructions[j]
		loc = i.rev(loc)
	}
	log.Part2(loc.Len())
}
