package main

import (
	"math"
	"strings"

	"github.com/liennie/AdventOfCode/pkg/channel"
	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
)

type password struct {
	seed   string
	start  int
	length int
}

func (p password) sourcePos(dst int) int {
	n := int(math.Ceil((math.Sqrt(1+8*float64(dst-len(p.seed))) - 1) / 2))
	l := (n*n+n)/2 + len(p.seed)
	return n + (l - dst)
}

func (p password) letterAt(n int) rune {
	if (n - 1) < len(p.seed) {
		return rune(p.seed[n-1])
	}
	return p.letterAt(p.sourcePos(n))
}

func (p password) compute() string {
	res := make([]rune, p.length)
	for i := range res {
		res[i] = p.letterAt(p.start + i)
	}
	return string(res)
}

func parse(filename string) password {
	ch := load.File(filename)
	defer channel.Drain(ch)

	line := <-ch
	seed, ok := strings.CutPrefix(line, "Seed: ")
	evil.Assert(ok, "invalid line format %q", line)

	line = <-ch
	ss, ok := strings.CutPrefix(line, "Password start: ")
	evil.Assert(ok, "invalid line format %q", line)
	start := evil.Atoi(ss)

	line = <-ch
	ll, ok := strings.CutPrefix(line, "Password length: ")
	evil.Assert(ok, "invalid line format %q", line)
	length := evil.Atoi(ll)

	return password{
		seed:   seed,
		start:  start,
		length: length,
	}
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	password := parse(filename)

	// Part 1
	log.Part1(password.compute())

	// Part 2
	password.start += 100000000000000
	log.Part2(password.compute())
}
