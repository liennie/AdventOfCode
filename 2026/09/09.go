package main

import (
	"fmt"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/space"
)

func parse(filename string) map[space.Point]rune {
	res := map[space.Point]rune{}
	load.Grid(filename, func(p space.Point, r rune) {
		res[p] = r
	})
	return res
}

var printTimes = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func printTime(board map[space.Point]rune) int {
	total := 0
	for p, r := range board {
		total += printTimes[r] * (1 + p.Y + (1000 * p.X))
	}
	return total
}

const (
	RIGHT = 1 << iota
	UP
	LEFT
	DOWN
)

var dirToTrace = map[int]rune{
	UP | DOWN:    '|',
	LEFT | RIGHT: '-',
	DOWN | RIGHT: 'F',
	DOWN | LEFT:  '7',
	UP | RIGHT:   'L',
	UP | LEFT:    'J',
}

var traceToDir = map[rune]int{}

func init() {
	for d, t := range dirToTrace {
		traceToDir[t] = d
	}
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

func printBoard(board map[space.Point]rune) {
	for y := 0; board[space.Point{Y: y}] != 0; y++ {
		for x := 0; board[space.Point{X: x, Y: y}] != 0; x++ {
			fmt.Printf("%c", board[space.Point{X: x, Y: y}])
		}
		fmt.Println()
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

		for p, r := range board {
			if r != '.' {
				continue
			}

			forcedDir := 0
			availableDir := 0
			for v := range space.Orthogonal() {
				n := board[p.Add(v)]

				forcedDir |= oppositeDir[traceToDir[n]&oppositeDir[pointToDir[v]]]
				availableDir |= oppositeDir[traceToDir[n]&oppositeDir[pointToDir[v]]]
				if n == '.' {
					availableDir |= pointToDir[v]
				}
			}

			if r, ok := dirToTrace[forcedDir]; ok {
				board[p] = r
				changed = true
			} else if r, ok := dirToTrace[availableDir]; ok {
				board[p] = r
				changed = true
			}
		}
	}
	// printBoard(board)
	log.Part1(printTime(board))

	// Part 2
	log.Part2(nil)
}
