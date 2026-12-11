package main

import (
	"strings"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
)

type instruction interface {
	apply(int) int
}

type addInstruction int

func (i addInstruction) apply(acc int) int {
	return acc + int(i)
}

type subInstruction int

func (i subInstruction) apply(acc int) int {
	return int(i) - acc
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
	log.Part2(nil)
}
