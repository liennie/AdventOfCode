package set

import (
	"iter"
	"slices"
)

type Range struct {
	Min, Max int
}

func (r Range) ContainsRange(other Range) bool {
	return r.Min <= other.Min && r.Max >= other.Max
}

func (r Range) Contains(other int) bool {
	return r.Min <= other && r.Max >= other
}

func (r Range) Overlaps(other Range) bool {
	return r.Max >= other.Min && r.Min <= other.Max
}

func (r Range) Intersection(other Range) Range {
	return Range{
		Min: max(r.Min, other.Min),
		Max: min(r.Max, other.Max),
	}
}

func (r Range) Len() int {
	return r.Max - r.Min + 1
}

func (r Range) Empty() bool {
	return r.Max < r.Min
}

type RangeSet struct {
	ranges []Range
}

func NewRangeSet(ranges ...Range) *RangeSet {
	rs := &RangeSet{
		ranges: make([]Range, 0, len(ranges)),
	}
	rs.Add(ranges...)
	return rs
}

func CollectRangeSet(ranges iter.Seq[Range]) *RangeSet {
	rs := &RangeSet{
		ranges: []Range{},
	}
	rs.AddSeq(ranges)
	return rs
}

func (rs *RangeSet) find(i int) (int, bool) {
	return slices.BinarySearchFunc(rs.ranges, i, func(el Range, t int) int {
		if el.Max < t {
			return -1
		}
		if el.Min > t {
			return 1
		}
		return 0
	})
}

func (rs *RangeSet) Add(ranges ...Range) {
	rs.AddSeq(slices.Values(ranges))
}

func (rs *RangeSet) AddSeq(ranges iter.Seq[Range]) {
	for r := range ranges {
		if r.Empty() {
			continue
		}

		min, ok := rs.find(r.Min)
		if ok {
			r.Min = rs.ranges[min].Min
		}

		max, ok := rs.find(r.Max)
		if ok {
			r.Max = rs.ranges[max].Max
			max++
		}

		rs.ranges = slices.Replace(rs.ranges, min, max, r)
	}
}

func (rs *RangeSet) Remove(ranges ...Range) {
	rs.RemoveSeq(slices.Values(ranges))
}

func (rs *RangeSet) RemoveSeq(ranges iter.Seq[Range]) {
	for r := range ranges {
		if r.Empty() {
			continue
		}

		rem := []Range{}

		min, ok := rs.find(r.Min)
		if ok {
			if r.Min > rs.ranges[min].Min {
				rem = append(rem, Range{rs.ranges[min].Min, r.Min - 1})
			}
		}

		max, ok := rs.find(r.Max)
		if ok {
			if r.Max < rs.ranges[max].Max {
				rem = append(rem, Range{r.Max + 1, rs.ranges[max].Max})
			}
			max++
		}

		rs.ranges = slices.Replace(rs.ranges, min, max, rem...)
	}
}

func (rs *RangeSet) Clamp(r Range) {
	if r.Empty() {
		rs.ranges = rs.ranges[0:0]
		return
	}

	min, ok := rs.find(r.Min)
	if ok {
		rs.ranges[min].Min = r.Min
	}

	max, ok := rs.find(r.Max)
	if ok {
		rs.ranges[max].Max = r.Max
		max++
	}

	rs.ranges = rs.ranges[min:max]
}

func (rs *RangeSet) Fuse() {
	min, max, dst := 0, 1, 0
	for max <= len(rs.ranges) {
		if max == len(rs.ranges) || rs.ranges[min].Max != rs.ranges[max].Min-1 {
			rs.ranges[dst] = rs.ranges[min]
			min = max
			max++
			dst++
		} else {
			rs.ranges[min].Max = rs.ranges[max].Max
			max++
		}
	}
	rs.ranges = rs.ranges[:dst]
}

func (rs *RangeSet) Len() int {
	total := 0
	for _, o := range rs.ranges {
		total += o.Len()
	}
	return total
}

func (rs *RangeSet) Count() int {
	return len(rs.ranges)
}

func (rs *RangeSet) Clone() *RangeSet {
	res := make([]Range, len(rs.ranges))
	copy(res, rs.ranges)
	return &RangeSet{
		ranges: res,
	}
}

func (rs *RangeSet) Contains(other int) bool {
	_, ok := rs.find(other)
	return ok
}

func (rs *RangeSet) All() iter.Seq[Range] {
	return func(yield func(Range) bool) {
		for _, r := range rs.ranges {
			if !yield(r) {
				return
			}
		}
	}
}
