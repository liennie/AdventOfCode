package main

import (
	"encoding/binary"
	"slices"
	"unsafe"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/ints"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/path"
	"github.com/liennie/AdventOfCode/pkg/space"
)

type region struct {
	region   map[space.Point]rune
	robots   []space.Point
	shelters []space.Point

	distances map[space.Point]int
}

func parse(filename string) []*region {
	regions := []*region{}

	for block := range load.Blocks(filename) {
		region := &region{
			region:    map[space.Point]rune{},
			distances: map[space.Point]int{},
		}
		load.GridFromLines(block, func(p space.Point, r rune) {
			switch r {
			case 'S':
				region.shelters = append(region.shelters, p)
				r = '.'
			case '@':
				region.robots = append(region.robots, p)
				r = '.'
			}

			region.region[p] = r
		})
		regions = append(regions, region)
	}

	return regions
}

func (r *region) setDist(p space.Point, dist int) {
	if prev, ok := r.distances[p]; ok && prev <= dist {
		return
	}

	r.distances[p] = dist
	for d := range space.Orthogonal() {
		if r.region[p.Add(d)] != '.' {
			continue
		}

		r.setDist(p.Add(d), dist+1)
	}
}

func (r *region) computeDistances() {
	for _, shelter := range r.shelters {
		r.setDist(shelter, 0)
	}
}

func encodeRobots(robots []space.Point) string {
	size := int(unsafe.Sizeof(int64(0)))
	state := make([]byte, len(robots)*2*size)
	for i, robot := range robots {
		binary.LittleEndian.PutUint64(state[i*2*size:i*2*size+size], uint64(robot.X))
		binary.LittleEndian.PutUint64(state[i*2*size+size:(i+1)*2*size], uint64(robot.Y))
	}
	return string(state)
}

func decodeRobots(s string) []space.Point {
	size := int(unsafe.Sizeof(int64(0)))
	state := []byte(s)
	robots := make([]space.Point, len(state)/(2*size))
	for i := range robots {
		robots[i].X = int(binary.LittleEndian.Uint64(state[i*2*size : i*2*size+size]))
		robots[i].Y = int(binary.LittleEndian.Uint64(state[i*2*size+size : (i+1)*2*size]))
	}
	return robots
}

type broadcastRegion region

var _ path.AStarGraph[string] = (*broadcastRegion)(nil)
var _ path.End[string] = (*broadcastRegion)(nil)

func (r *broadcastRegion) Edges(n string) (edges []path.Edge[string]) {
	for d := range space.Orthogonal() {
		robots := decodeRobots(n)
		for i, robot := range robots {
			if r.region[robot.Add(d)] == '.' {
				robots[i] = robot.Add(d)
			}
		}
		to := encodeRobots(robots)
		if to != n {
			edges = append(edges, path.Edge[string]{
				Len: 1,
				To:  to,
			})
		}
	}
	return
}

func (r *broadcastRegion) ShortestRemainigDist(n string) int {
	robots := decodeRobots(n)
	return ints.MaxFunc(func(p space.Point) int { return r.distances[p] }, robots...)
}

func (r *broadcastRegion) IsEnd(n string) bool {
	robots := decodeRobots(n)
	for _, robot := range robots {
		if !slices.Contains(r.shelters, robot) {
			return false
		}
	}
	return true
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	regions := parse(filename)

	// Part 1
	total := 1
	for _, region := range regions {
		region.computeDistances()

		sum := 0
		for _, robot := range region.robots {
			sum += region.distances[robot]
		}
		total *= sum
	}
	log.Part1(total)

	// Part 2
	total = 1
	for _, region := range regions {
		g := (*broadcastRegion)(region)
		_, l, err := path.Shortest(g, encodeRobots(region.robots), g)
		evil.Err(err)

		total *= l
	}
	log.Part2(total)
}
