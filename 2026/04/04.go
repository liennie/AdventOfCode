package main

import (
	"slices"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
)

const (
	UNSET  = '?'
	RED    = 'r'
	ORANGE = 'o'
	YELLOW = 'y'
	GREEN  = 'g'
	BLUE   = 'b'
	VIOLET = 'v'
)

func parse(filename string) [][]rune {
	return load.Parse(filename, func(line string) []rune {
		return []rune(line)
	})
}

func shortestSeq(code []rune) []rune {
length:
	for l := 1; l <= len(code); l++ {
		seq := slices.Repeat([]rune{'?'}, l)

		for i, r := range code {
			if r == '?' {
				continue
			}

			if seq[i%len(seq)] == '?' {
				seq[i%len(seq)] = r
				continue
			}

			if seq[i%len(seq)] == r {
				continue
			}

			continue length
		}

		// log.Printf("%s %d %s", string(code), l, string(seq))
		return seq
	}

	evil.Panic("this should not happen")
	return nil
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	codes := parse(filename)

	// Part 1
	total := 0
	for _, code := range codes {
		total += len(shortestSeq(code))
	}
	log.Part1(total)

	// Part 2
	log.Part2(len(shortestSeq(slices.Concat(codes...))))
}
