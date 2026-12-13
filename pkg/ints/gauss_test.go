package ints

import (
	"reflect"
	"testing"
)

func TestGaussSolve(t *testing.T) {
	tests := []struct {
		name    string
		rows    [][]int
		want    []Frac
		wantErr error
	}{
		{
			// https://mathworld.wolfram.com/GaussianElimination.html
			name: "example 1",
			rows: [][]int{
				{9, 3, 4, 7},
				{4, 3, 4, 8},
				{1, 1, 1, 3},
			},
			want: []Frac{
				{-1, 5},
				{4, 1},
				{-4, 5},
			},
		},
		{
			// https://en.wikipedia.org/wiki/Gaussian_elimination#Example_of_the_algorithm
			name: "example 2",
			rows: [][]int{
				{2, 1, -1, 8},
				{-3, -1, 2, -11},
				{-2, 1, 2, -3},
			},
			want: []Frac{
				{2, 1},
				{3, 1},
				{-1, 1},
			},
		},

		{
			name: "row swap",
			rows: [][]int{
				{0, 2, 4},
				{3, 5, 11},
			},
			want: []Frac{
				{1, 3},
				{2, 1},
			},
		},
		{
			name: "no solutions",
			rows: [][]int{
				{1, 2, 3},
				{2, 4, 10},
			},
			wantErr: ErrNoSolution,
		},
		{
			name: "many solutions",
			rows: [][]int{
				{1, 1, 1, 6},
				{2, 2, 2, 12},
				{1, 2, 3, 14},
			},
			want: []Frac{
				{0, 0},
				{0, 0},
				{0, 0},
			},
		},
		{
			name: "overspecified",
			rows: [][]int{
				{9, 3, 4, 7},
				{4, 3, 4, 8},
				{1, 1, 1, 3},
				{4, 4, 4, 12},
				{9, 4, 4, 11},
			},
			want: []Frac{
				{-1, 5},
				{4, 1},
				{-4, 5},
			},
		},

		{
			name: "partial first",
			rows: [][]int{
				{1, 0, 0, 5},
				{0, 1, 1, 6},
			},
			want: []Frac{
				{5, 1},
				{0, 0},
				{0, 0},
			},
		},
		{
			name: "partial last",
			rows: [][]int{
				{0, 0, 1, 5},
				{1, 1, 0, 6},
			},
			want: []Frac{
				{0, 0},
				{0, 0},
				{5, 1},
			},
		},
		{
			name: "partial",
			rows: [][]int{
				{1, 1, 1, 1, 1, 1, 5},
				{1, 2, 1, 2, 1, 2, 8},
				{1, 1, 1, 2, 1, 1, 6},
				{1, 1, 1, 2, 1, 2, 7},
				{1, 1, 1, 1, 1, 1, 5},
			},
			want: []Frac{
				{0, 0},
				{1, 1},
				{0, 0},
				{1, 1},
				{0, 0},
				{1, 1},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewGauss()
			for _, row := range test.rows {
				g.AddRow(row...)
			}

			res, err := g.Solve()
			if err != test.wantErr {
				t.Errorf("error want: %v, have: %v", test.wantErr, err)
			}
			if !reflect.DeepEqual(res, test.want) {
				t.Errorf("resul want: %v, have: %v", test.want, res)
			}
		})
	}
}

func TestNamedGaussSolve(t *testing.T) {
	tests := []struct {
		name    string
		rows    []map[string]int
		eqs     []int
		want    map[string]Frac
		wantErr error
	}{
		{
			// https://mathworld.wolfram.com/GaussianElimination.html
			name: "example 1",
			rows: []map[string]int{
				{"X": 9, "Y": 3, "Z": 4},
				{"X": 4, "Y": 3, "Z": 4},
				{"X": 1, "Y": 1, "Z": 1},
			},
			eqs: []int{7, 8, 3},
			want: map[string]Frac{
				"X": {-1, 5},
				"Y": {4, 1},
				"Z": {-4, 5},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewNamedGauss()
			for i, row := range test.rows {
				g.AddRow(row, test.eqs[i])
			}

			res, err := g.Solve()
			if err != test.wantErr {
				t.Errorf("error want: %v, have: %v", test.wantErr, err)
			}
			if !reflect.DeepEqual(res, test.want) {
				t.Errorf("resul want: %v, have: %v", test.want, res)
			}
		})
	}
}
