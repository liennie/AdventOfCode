package main

import (
	"slices"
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
	pwd := password.seed
	for n := 0; len(pwd) < password.start+password.length-1; n++ {
		cut := []rune(pwd[n : n+1+n])
		slices.Reverse(cut)
		pwd = pwd + string(cut)
	}
	log.Part1(pwd[password.start-1 : password.start+password.length-1])

	// Part 2
	log.Part2(nil)
}
