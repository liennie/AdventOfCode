package main

import (
	"errors"
	"math"
	"strings"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/path"
	"github.com/liennie/AdventOfCode/pkg/space"
)

type room struct {
	recursive [][]rune
	mundane   [][]rune
}

func parse(filename string) map[rune]room {
	rooms := map[rune]room{}

	blocks := load.Blocks(filename)
	for namech, ok := <-blocks; ok; namech, ok = <-blocks {
		var name rune
		for line := range namech {
			n, ok := strings.CutPrefix(line, "Room \"")
			evil.Assert(ok, "invalid line format %q", line)

			n, ok = strings.CutSuffix(n, "\":")
			evil.Assert(ok, "invalid line format %q", line)

			evil.Assert(len(n) == 1, "invalid line format %q", line)
			name = rune(n[0])
		}

		recch, ok := <-blocks
		evil.Assert(ok, "missing recursive block for name %c", name)
		recursive := [][]rune{}
		for line := range recch {
			recursive = append(recursive, []rune(line))
		}

		munch, ok := <-blocks
		evil.Assert(ok, "missing mundane block for name %c", name)
		mundane := [][]rune{}
		for line := range munch {
			mundane = append(mundane, []rune(line))
		}

		rooms[name] = room{
			recursive: recursive,
			mundane:   mundane,
		}
	}

	return rooms
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	rooms := parse(filename)

	size := -1
	for _, room := range rooms {
		if size == -1 {
			size = len(room.mundane)
		} else {
			evil.Assert(len(room.mundane) == size, "inconsistent height")
		}
		evil.Assert(len(room.recursive) == size, "inconsistent height")

		for _, row := range room.mundane {
			evil.Assert(len(row) == size, "inconsistent width")
		}
		for _, row := range room.recursive {
			evil.Assert(len(row) == size, "inconsistent width")
		}
	}

	dist := map[rune]map[space.Point][]path.Edge[space.Point]{}
	for name, room := range rooms {
		dist[name] = map[space.Point][]path.Edge[space.Point]{}

		edges := []space.Point{}
		for _, y := range []int{0, size - 1} {
			for x := range room.mundane[y] {
				if room.mundane[y][x] == '.' {
					edges = append(edges, space.Point{X: x, Y: y})
				}
			}
		}
		for y := range room.mundane {
			for _, x := range []int{0, size - 1} {
				if room.mundane[y][x] == '.' {
					edges = append(edges, space.Point{X: x, Y: y})
				}
			}
		}

		for i, start := range edges[:len(edges)-1] {
			for _, end := range edges[i+1:] {
				_, d, err := path.Shortest(path.GraphFunc[space.Point](func(n space.Point) (edges []path.Edge[space.Point]) {
					for dir := range space.Orthogonal() {
						next := n.Add(dir)
						if next.Y < 0 || next.Y >= size {
							continue
						}
						if next.X < 0 || next.X >= size {
							continue
						}
						if room.mundane[next.Y][next.X] != '.' {
							continue
						}
						edges = append(edges, path.Edge[space.Point]{
							Len: 1,
							To:  next,
						})
					}
					return
				}), start, path.EndConst(end))
				if errors.Is(err, path.ErrNotFound) {
					continue
				}
				evil.Err(err)

				dist[name][start] = append(dist[name][start], path.Edge[space.Point]{
					Len: d,
					To:  end,
				})
				dist[name][end] = append(dist[name][end], path.Edge[space.Point]{
					Len: d,
					To:  start,
				})
			}
		}
	}

	expandedSize := space.Point{X: size, Y: size}
	for range 9 {
		expand := map[rune]map[space.Point][]path.Edge[space.Point]{}
		for name, room := range rooms {
			expand[name] = map[space.Point][]path.Edge[space.Point]{}

			edges := []space.Point{}
			for _, y := range []int{0, size - 1} {
				for x := range room.recursive[y] {
					for start := range dist[room.recursive[y][x]] {
						if (y == 0 && start.Y == 0) || (y == size-1 && start.Y == expandedSize.Y-1) {
							edges = append(edges, space.Point{X: x, Y: y}.Mul(expandedSize).Add(start))
						}
					}
				}
			}
			for y := range room.recursive {
				for _, x := range []int{0, size - 1} {
					for start := range dist[room.recursive[y][x]] {
						if (x == 0 && start.X == 0) || (x == size-1 && start.X == expandedSize.X-1) {
							edges = append(edges, space.Point{X: x, Y: y}.Mul(expandedSize).Add(start))
						}
					}
				}
			}

			for i, start := range edges[:len(edges)-1] {
				for _, end := range edges[i+1:] {
					_, d, err := path.Shortest(path.GraphFunc[space.Point](func(n space.Point) (edges []path.Edge[space.Point]) {
						r := n.Div(expandedSize)
						p := n.Mod(expandedSize)
						for _, end := range dist[room.recursive[r.Y][r.X]][p] {
							edges = append(edges, path.Edge[space.Point]{
								Len: end.Len,
								To:  r.Mul(expandedSize).Add(end.To),
							})
						}

						if r.X > 0 && p.X == 0 {
							edges = append(edges, path.Edge[space.Point]{
								Len: 1,
								To:  n.Add(space.Point{X: -1}),
							})
						}
						if r.X < size-1 && p.X == expandedSize.X-1 {
							edges = append(edges, path.Edge[space.Point]{
								Len: 1,
								To:  n.Add(space.Point{X: 1}),
							})
						}
						if r.Y > 0 && p.Y == 0 {
							edges = append(edges, path.Edge[space.Point]{
								Len: 1,
								To:  n.Add(space.Point{Y: -1}),
							})
						}
						if r.Y < size-1 && p.Y == expandedSize.Y-1 {
							edges = append(edges, path.Edge[space.Point]{
								Len: 1,
								To:  n.Add(space.Point{Y: 1}),
							})
						}

						return
					}), start, path.EndConst(end))
					if errors.Is(err, path.ErrNotFound) {
						continue
					}
					evil.Err(err)

					expand[name][start] = append(expand[name][start], path.Edge[space.Point]{
						Len: d,
						To:  end,
					})
					expand[name][end] = append(expand[name][end], path.Edge[space.Point]{
						Len: d,
						To:  start,
					})
				}
			}
		}
		dist = expand
		expandedSize = expandedSize.Scale(size)
	}

	// Part 1
	min := math.MaxInt
	for start, ends := range dist['T'] {
		if start.X != 0 {
			continue
		}

		for _, end := range ends {
			if end.To.X != expandedSize.X-1 {
				continue
			}

			min = end.Len
		}
	}
	log.Part1(min)
}
