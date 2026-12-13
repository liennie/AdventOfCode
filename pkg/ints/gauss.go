package ints

import (
	"errors"
	"maps"
	"slices"

	"github.com/liennie/AdventOfCode/pkg/evil"
)

type Gauss struct {
	m [][]Frac
}

func NewGauss() *Gauss {
	return &Gauss{}
}

func (g *Gauss) AddRow(row ...int) {
	if len(g.m) > 0 {
		evil.Assert(len(row) == len(g.m[0]), "mismatched row length %d != %d", len(row), len(g.m))
	}

	frow := make([]Frac, len(row))
	for i, n := range row {
		frow[i] = Frac{N: n, D: 1}
	}
	g.m = append(g.m, frow)
}

func (g *Gauss) AddFracRow(row ...Frac) {
	if len(g.m) > 0 {
		evil.Assert(len(row) == len(g.m[0]), "mismatched row length %d != %d", len(row), len(g.m))
	}

	g.m = append(g.m, row)
}

var ErrNoSolution = errors.New("no solution")

func (g *Gauss) Solve() ([]Frac, error) {
	m := g.m
	if len(m) == 0 {
		return nil, nil
	}
	n := len(m[0]) - 1
	if len(m) < n {
		m = append(m, slices.Repeat([][]Frac{slices.Repeat([]Frac{{0, 1}}, n+1)}, n-len(m))...)
	}

	ro := 0
	for i := range n {
		slices.SortFunc(m[i-ro:], func(a, b []Frac) int {
			az := a[i].N == 0
			bz := b[i].N == 0
			switch {
			case az && !bz:
				return 1
			case !az && bz:
				return -1
			default:
				return 0
			}
		})

		if m[i-ro][i].N == 0 {
			ro++
			continue
		}

		for _, row := range m[i-ro+1:] {
			f := row[i].Div(m[i-ro][i]).Neg().Norm()
			for j := range row {
				row[j] = row[j].Add(m[i-ro][j].Mul(f)).Norm()
			}
		}
	}

	for _, row := range m[n-ro:] {
		if row[n].N != 0 {
			return nil, ErrNoSolution
		}
	}

	res := make([]Frac, n)
	for i, row := range slices.Backward(m[:n-ro]) {
		firstnz, lastnz := -1, -1
		for j, f := range row[:n] {
			if f.N != 0 {
				if firstnz == -1 {
					firstnz = j
				}
				lastnz = j
			}
		}

		if lastnz == -1 {
			if row[n].N == 0 {
				continue
			} else {
				return nil, ErrNoSolution
			}
		}

		if firstnz == lastnz {
			res[lastnz] = row[n].Div(row[lastnz]).Norm()
		}

		for _, backrow := range m[:i] {
			f := backrow[lastnz].Div(row[lastnz]).Neg().Norm()
			for j := range backrow {
				backrow[j] = backrow[j].Add(row[j].Mul(f)).Norm()
			}
		}
	}

	return res, nil
}

type namedGaussRow struct {
	values map[string]Frac
	eq     Frac
}

type NamedGauss struct {
	names map[string]int
	rows  []namedGaussRow
}

func NewNamedGauss() *NamedGauss {
	return &NamedGauss{
		names: map[string]int{},
	}
}

func (g *NamedGauss) AddRow(row map[string]int, eq int) {
	for name := range row {
		g.names[name] = 0
	}

	frow := make(map[string]Frac, len(row))
	for name, n := range row {
		frow[name] = Frac{N: n, D: 1}
	}
	g.rows = append(g.rows, namedGaussRow{
		values: frow,
		eq:     Frac{N: eq, D: 1},
	})
}

func (g *NamedGauss) AddFracRow(row map[string]Frac, eq Frac) {
	for name := range row {
		g.names[name] = 0
	}

	g.rows = append(g.rows, namedGaussRow{
		values: row,
		eq:     eq,
	})
}

func (g *NamedGauss) Solve() (map[string]Frac, error) {
	sortedNames := slices.Sorted(maps.Keys(g.names))
	for i, name := range sortedNames {
		g.names[name] = i
	}

	gg := NewGauss()
	for _, nrow := range g.rows {
		row := slices.Repeat([]Frac{{0, 1}}, len(g.names))
		for name, n := range nrow.values {
			row[g.names[name]] = n
		}
		row = append(row, nrow.eq)
		gg.AddFracRow(row...)
	}

	raw, err := gg.Solve()
	if err != nil {
		return nil, err
	}

	res := map[string]Frac{}
	for i, f := range raw {
		res[sortedNames[i]] = f
	}
	return res, nil
}
