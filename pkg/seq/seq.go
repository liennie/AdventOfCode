package seq

import (
	"iter"
)

func Map[T1, T2 any](s iter.Seq[T1], f func(T1) T2) iter.Seq[T2] {
	return func(yield func(T2) bool) {
		for v := range s {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func Filter[T any](s iter.Seq[T], f func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if !f(v) {
				continue
			}
			if !yield(v) {
				return
			}
		}
	}
}

func Concat[T any](ss ...iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, s := range ss {
			for v := range s {
				if !yield(v) {
					return
				}
			}
		}
	}
}

func First[T any](s iter.Seq[T]) T {
	for v := range s {
		return v
	}
	var zero T
	return zero
}

func Uniq[T comparable](s iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		d := map[T]struct{}{}
		for v := range s {
			if _, ok := d[v]; !ok {
				d[v] = struct{}{}
				if !yield(v) {
					return
				}
			}
		}
	}
}
