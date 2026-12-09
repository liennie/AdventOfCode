package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/set"
	"github.com/liennie/AdventOfCode/pkg/space"
)

const (
	RIGHT = 1 << iota
	UP
	LEFT
	DOWN

	ANY = UP | DOWN | LEFT | RIGHT
)

var traceToDir = map[rune]int{
	'|': UP | DOWN,
	'-': LEFT | RIGHT,
	'F': DOWN | RIGHT,
	'7': DOWN | LEFT,
	'L': UP | RIGHT,
	'J': UP | LEFT,
}

var validTraces = set.Collect(maps.Values(traceToDir))

type trace struct {
	id        int
	printed   int
	available int
}

func (t *trace) notNil() *trace {
	if t != nil {
		return t
	}
	return &trace{}
}

var traceSymbols = [16][16]string{ // available, printed
	/*         |    |R   | U  |RU  |  L |R L | UL |RUL |   D|R  D| U D|RU D|  LD|R LD| ULD|RULD|*/
	/*      */ {"╳", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?"},
	/* R    */ {"╶", "╺", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?"},
	/*  U   */ {"╵", "?", "╹", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?"},
	/* RU   */ {"└", "┕", "┖", "┗", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?"},
	/*   L  */ {"╴", "?", "?", "?", "╸", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?"},
	/* R L  */ {"─", "╼", "?", "?", "╾", "━", "?", "?", "?", "?", "?", "?", "?", "?", "?", "?"},
	/*  UL  */ {"┘", "?", "┚", "?", "┙", "?", "┛", "?", "?", "?", "?", "?", "?", "?", "?", "?"},
	/* RUL  */ {"┴", "┶", "┸", "┺", "┵", "┷", "┹", "┻", "?", "?", "?", "?", "?", "?", "?", "?"},
	/*    D */ {"╷", "?", "?", "?", "?", "?", "?", "?", "╻", "?", "?", "?", "?", "?", "?", "?"},
	/* R  D */ {"┌", "┍", "?", "?", "?", "?", "?", "?", "┎", "┏", "?", "?", "?", "?", "?", "?"},
	/*  U D */ {"│", "?", "╿", "?", "?", "?", "?", "?", "╽", "?", "┃", "?", "?", "?", "?", "?"},
	/* RU D */ {"├", "┝", "┞", "┡", "?", "?", "?", "?", "┟", "┢", "┠", "┣", "?", "?", "?", "?"},
	/*   LD */ {"┐", "?", "?", "?", "┑", "?", "?", "?", "┒", "?", "?", "?", "┓", "?", "?", "?"},
	/* R LD */ {"┬", "┮", "?", "?", "┭", "┯", "?", "?", "┰", "┲", "?", "?", "┱", "┳", "?", "?"},
	/*  ULD */ {"┤", "?", "┦", "?", "┥", "?", "┩", "?", "┧", "?", "┨", "?", "┪", "?", "┫", "?"},
	/* RULD */ {"┼", "┾", "╀", "╄", "┽", "┿", "╃", "╇", "╁", "╆", "╂", "╊", "╅", "╈", "╉", "╋"},
}

func (t *trace) String() string {
	sym := traceSymbols[t.available][t.printed]
	if sym == "?" {
		return "\033[41m?\033[0m"
	}
	color := t.id%7 + 31
	if t.available != t.printed {
		return fmt.Sprintf("\033[%d;44m%s\033[0m", color, sym)
	}
	return fmt.Sprintf("\033[%dm%s\033[0m", color, sym)
}

func parse(filename string) map[space.Point]*trace {
	res := map[space.Point]*trace{}
	load.Grid(filename, func(p space.Point, r rune) {
		t := &trace{
			printed:   traceToDir[r],
			available: traceToDir[r],
		}
		if r == '.' {
			t.available = ANY
		}

		res[p] = t
	})
	return res
}

var printTimes = map[int]int{
	UP | DOWN:    2,
	LEFT | RIGHT: 3,
	DOWN | RIGHT: 5,
	DOWN | LEFT:  7,
	UP | RIGHT:   11,
	UP | LEFT:    13,
}

func printTime(board map[space.Point]*trace) int {
	total := 0
	for p, r := range board {
		total += printTimes[r.printed] * (1 + p.Y + (1000 * p.X))
	}
	return total
}

var pointToDir = map[space.Point]int{
	{X: 1}:  RIGHT,
	{Y: -1}: UP,
	{X: -1}: LEFT,
	{Y: 1}:  DOWN,
}

var oppositeDir = map[int]int{
	UP:    DOWN,
	DOWN:  UP,
	LEFT:  RIGHT,
	RIGHT: LEFT,
}

func has[K comparable, V any](m map[K]V, k K) bool {
	_, ok := m[k]
	return ok
}

func printBoard(board map[space.Point]*trace, changed ...space.Point) {
	for y := 0; has(board, space.Point{Y: y}); y++ {
		for x := 0; has(board, space.Point{X: x, Y: y}); x++ {
			ch := slices.Contains(changed, space.Point{X: x, Y: y})
			if ch {
				fmt.Print("\033[45m")
			}

			fmt.Printf("%v", board[space.Point{X: x, Y: y}])

			if ch {
				fmt.Print("\033[0m")
			}
		}
		fmt.Println()
	}
}

func index(board map[space.Point]*trace, p space.Point, id int) {
	t := board[p]
	if t == nil || t.id == id {
		return
	}

	t.id = id
	for v := range space.Orthogonal() {
		d := p.Add(v)
		n := board[d].notNil()

		if t.printed&pointToDir[v] != 0 && n.printed&oppositeDir[pointToDir[v]] != 0 {
			index(board, p.Add(v), id)
		}
	}
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	board := parse(filename)

	// Part 1
	changed := true
	for changed {
		changed = false

		for p, t := range board {
			if validTraces.Contains(t.printed) || t.available == 0 {
				continue
			}

			old := *t

			for v := range space.Orthogonal() {
				n := board[p.Add(v)].notNil()
				d := pointToDir[v]
				o := oppositeDir[d]

				if n.available&o == 0 {
					t.available &= ^d
				}
				if n.printed&o != 0 {
					t.printed |= d
				}
			}

			if t.printed != t.available {
				if validTraces.Contains(t.available) {
					t.printed = t.available
				} else if validTraces.Contains(t.printed) {
					t.available = t.printed
				}
			}

			if *t != old {
				changed = true
			}
		}
	}
	log.Part1(printTime(board))

	// Part 2
	id := 0
	for p, r := range board {
		if r.available == 0 || r.printed == 0 || r.id != 0 {
			continue
		}

		id++
		index(board, p, id)
	}
	remaining := id
	printBoard(board)
	fmt.Println()

	steps := 0
	changed = true
	for changed {
		changed = false

		for p, t := range board {
			if validTraces.Contains(t.printed) || t.available == 0 {
				continue
			}

			old := *t

			for v := range space.Orthogonal() {
				n := board[p.Add(v)].notNil()
				d := pointToDir[v]
				o := oppositeDir[d]

				if n.available&o == 0 {
					t.available &= ^d
				}
				if t.id != 0 && remaining > 1 && n.id == t.id && t.printed&d == 0 {
					t.available &= ^d
				}
				if n.printed&o != 0 && t.printed&d == 0 {
					t.printed |= d

					if n.id != t.id {
						if t.id != 0 {
							remaining--
						}
						index(board, p, n.id)
					}
				}
			}

			if t.printed != t.available {
				if validTraces.Contains(t.available) {
					t.printed = t.available
					if t.id == 0 {
						id++
						remaining++
						t.id = id
					}
				} else if validTraces.Contains(t.printed) {
					t.available = t.printed
				}
			}

			if *t != old {
				steps++
				changed = true
			}
		}
	}
	printBoard(board)
	log.Print(steps)
	log.Part2(printTime(board))
}
