package set

import (
	"reflect"
	"testing"
)

func TestRangeSetAdd(t *testing.T) {
	tests := []struct {
		name string
		rs   []Range
		add  Range
		want []Range
	}{
		{
			name: "empty",
			rs:   []Range{},
			add:  Range{0, 10},
			want: []Range{{0, 10}},
		},
		{
			name: "overlap min",
			rs:   []Range{{0, 10}, {45, 55}, {90, 100}},
			add:  Range{5, 15},
			want: []Range{{0, 15}, {45, 55}, {90, 100}},
		},
		{
			name: "overlap max",
			rs:   []Range{{0, 10}, {45, 55}, {90, 100}},
			add:  Range{85, 95},
			want: []Range{{0, 10}, {45, 55}, {85, 100}},
		},
		{
			name: "overlap around",
			rs:   []Range{{0, 10}, {45, 55}, {90, 100}},
			add:  Range{40, 60},
			want: []Range{{0, 10}, {40, 60}, {90, 100}},
		},
		{
			name: "overlap two",
			rs:   []Range{{0, 10}, {45, 55}, {90, 100}},
			add:  Range{5, 50},
			want: []Range{{0, 55}, {90, 100}},
		},
		{
			name: "overlap three",
			rs:   []Range{{0, 10}, {45, 55}, {90, 100}},
			add:  Range{5, 95},
			want: []Range{{0, 100}},
		},
		{
			name: "overlap inside",
			rs:   []Range{{0, 10}, {45, 55}, {90, 100}},
			add:  Range{49, 51},
			want: []Range{{0, 10}, {45, 55}, {90, 100}},
		},
		{
			name: "overlap exact min",
			rs:   []Range{{0, 10}, {45, 55}, {90, 100}},
			add:  Range{45, 50},
			want: []Range{{0, 10}, {45, 55}, {90, 100}},
		},
		{
			name: "overlap exact max",
			rs:   []Range{{0, 10}, {45, 55}, {90, 100}},
			add:  Range{50, 55},
			want: []Range{{0, 10}, {45, 55}, {90, 100}},
		},
		{
			name: "overlap exact",
			rs:   []Range{{0, 10}, {45, 55}, {90, 100}},
			add:  Range{45, 55},
			want: []Range{{0, 10}, {45, 55}, {90, 100}},
		},
		{
			name: "disjunct",
			rs:   []Range{{0, 10}, {45, 55}, {90, 100}},
			add:  Range{15, 40},
			want: []Range{{0, 10}, {15, 40}, {45, 55}, {90, 100}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rs := NewRangeSet(test.rs...)
			rs.Add(test.add)
			if !reflect.DeepEqual(rs.ranges, test.want) {
				t.Errorf("have %v, want %v", rs.ranges, test.want)
			}
		})
	}
}

func TestRangeSetRemove(t *testing.T) {
	tests := []struct {
		name   string
		rs     []Range
		remove Range
		want   []Range
	}{
		{
			name:   "empty",
			rs:     []Range{},
			remove: Range{0, 10},
			want:   []Range{},
		},
		{
			name:   "overlap min",
			rs:     []Range{{0, 10}, {45, 55}, {90, 100}},
			remove: Range{5, 15},
			want:   []Range{{0, 4}, {45, 55}, {90, 100}},
		},
		{
			name:   "overlap max",
			rs:     []Range{{0, 10}, {45, 55}, {90, 100}},
			remove: Range{85, 95},
			want:   []Range{{0, 10}, {45, 55}, {96, 100}},
		},
		{
			name:   "overlap around",
			rs:     []Range{{0, 10}, {45, 55}, {90, 100}},
			remove: Range{40, 60},
			want:   []Range{{0, 10}, {90, 100}},
		},
		{
			name:   "overlap two",
			rs:     []Range{{0, 10}, {45, 55}, {90, 100}},
			remove: Range{5, 50},
			want:   []Range{{0, 4}, {51, 55}, {90, 100}},
		},
		{
			name:   "overlap three",
			rs:     []Range{{0, 10}, {45, 55}, {90, 100}},
			remove: Range{5, 95},
			want:   []Range{{0, 4}, {96, 100}},
		},
		{
			name:   "overlap inside",
			rs:     []Range{{0, 10}, {45, 55}, {90, 100}},
			remove: Range{49, 51},
			want:   []Range{{0, 10}, {45, 48}, {52, 55}, {90, 100}},
		},
		{
			name:   "overlap exact min",
			rs:     []Range{{0, 10}, {45, 55}, {90, 100}},
			remove: Range{45, 50},
			want:   []Range{{0, 10}, {51, 55}, {90, 100}},
		},
		{
			name:   "overlap exact max",
			rs:     []Range{{0, 10}, {45, 55}, {90, 100}},
			remove: Range{50, 55},
			want:   []Range{{0, 10}, {45, 49}, {90, 100}},
		},
		{
			name:   "overlap exact",
			rs:     []Range{{0, 10}, {45, 55}, {90, 100}},
			remove: Range{45, 55},
			want:   []Range{{0, 10}, {90, 100}},
		},
		{
			name:   "disjunct",
			rs:     []Range{{0, 10}, {45, 55}, {90, 100}},
			remove: Range{15, 40},
			want:   []Range{{0, 10}, {45, 55}, {90, 100}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rs := NewRangeSet(test.rs...)
			rs.Remove(test.remove)
			if !reflect.DeepEqual(rs.ranges, test.want) {
				t.Errorf("have %v, want %v", rs.ranges, test.want)
			}
		})
	}
}

func TestRangeSetClamp(t *testing.T) {
	tests := []struct {
		name  string
		rs    []Range
		clamp Range
		want  []Range
	}{
		{
			name:  "empty",
			rs:    []Range{},
			clamp: Range{0, 10},
			want:  []Range{},
		},
		{
			name:  "overlap min",
			rs:    []Range{{0, 10}, {45, 55}, {90, 100}},
			clamp: Range{5, 15},
			want:  []Range{{5, 10}},
		},
		{
			name:  "overlap max",
			rs:    []Range{{0, 10}, {45, 55}, {90, 100}},
			clamp: Range{85, 95},
			want:  []Range{{90, 95}},
		},
		{
			name:  "overlap around",
			rs:    []Range{{0, 10}, {45, 55}, {90, 100}},
			clamp: Range{40, 60},
			want:  []Range{{45, 55}},
		},
		{
			name:  "overlap two",
			rs:    []Range{{0, 10}, {45, 55}, {90, 100}},
			clamp: Range{5, 50},
			want:  []Range{{5, 10}, {45, 50}},
		},
		{
			name:  "overlap three",
			rs:    []Range{{0, 10}, {45, 55}, {90, 100}},
			clamp: Range{5, 95},
			want:  []Range{{5, 10}, {45, 55}, {90, 95}},
		},
		{
			name:  "overlap inside",
			rs:    []Range{{0, 10}, {45, 55}, {90, 100}},
			clamp: Range{49, 51},
			want:  []Range{{49, 51}},
		},
		{
			name:  "overlap exact min",
			rs:    []Range{{0, 10}, {45, 55}, {90, 100}},
			clamp: Range{45, 50},
			want:  []Range{{45, 50}},
		},
		{
			name:  "overlap exact max",
			rs:    []Range{{0, 10}, {45, 55}, {90, 100}},
			clamp: Range{50, 55},
			want:  []Range{{50, 55}},
		},
		{
			name:  "overlap exact",
			rs:    []Range{{0, 10}, {45, 55}, {90, 100}},
			clamp: Range{45, 55},
			want:  []Range{{45, 55}},
		},
		{
			name:  "disjunct",
			rs:    []Range{{0, 10}, {45, 55}, {90, 100}},
			clamp: Range{15, 40},
			want:  []Range{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rs := NewRangeSet(test.rs...)
			rs.Clamp(test.clamp)
			if !reflect.DeepEqual(rs.ranges, test.want) {
				t.Errorf("have %v, want %v", rs.ranges, test.want)
			}
		})
	}
}

func TestRangeSetFuse(t *testing.T) {
	tests := []struct {
		name string
		rs   []Range
		want []Range
	}{
		{
			name: "empty",
			rs:   []Range{},
			want: []Range{},
		},
		{
			name: "far",
			rs:   []Range{{1, 10}, {91, 100}},
			want: []Range{{1, 10}, {91, 100}},
		},
		{
			name: "fuseable",
			rs:   []Range{{1, 50}, {51, 100}},
			want: []Range{{1, 100}},
		},
		{
			name: "multiple",
			rs:   []Range{{1, 10}, {21, 30}, {31, 40}, {41, 50}, {61, 70}, {81, 90}, {91, 100}, {111, 120}},
			want: []Range{{1, 10}, {21, 50}, {61, 70}, {81, 100}, {111, 120}},
		},
		{
			name: "first",
			rs:   []Range{{1, 10}, {11, 20}, {91, 100}},
			want: []Range{{1, 20}, {91, 100}},
		},
		{
			name: "last",
			rs:   []Range{{1, 10}, {81, 90}, {91, 100}},
			want: []Range{{1, 10}, {81, 100}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rs := NewRangeSet(test.rs...)
			rs.Fuse()
			if !reflect.DeepEqual(rs.ranges, test.want) {
				t.Errorf("have %v, want %v", rs.ranges, test.want)
			}
		})
	}
}
