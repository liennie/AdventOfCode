package main

import (
	"strings"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
)

func parse(filename string) []string {
	return strings.Split(load.Line(filename), "")
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	prog := parse(filename)

	// Part 1
	pattern := strings.Split("roygbv", "")
	pos := 0

	for _, pc := range prog {
		pos++
		for pattern[pos%len(pattern)] != pc {
			pos++
		}
	}

	log.Part1(pos)

	// Part 2
	log.Part2(nil)
}
