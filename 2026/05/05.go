package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/liennie/AdventOfCode/pkg/evil"
	"github.com/liennie/AdventOfCode/pkg/ints"
	"github.com/liennie/AdventOfCode/pkg/load"
	"github.com/liennie/AdventOfCode/pkg/log"
	"github.com/liennie/AdventOfCode/pkg/set"
)

type button interface {
	apply(int) int
}

type appendButton int

func (b appendButton) apply(i int) int {
	return i*10 + int(b)
}

func (b appendButton) String() string {
	return fmt.Sprintf("[%d]", int(b))
}

type multiplyButton int

func (b multiplyButton) apply(i int) int {
	return i * int(b)
}

func (b multiplyButton) String() string {
	return fmt.Sprintf("[*%d]", int(b))
}

type divideButton int

func (b divideButton) apply(i int) int {
	return i / int(b)
}

func (b divideButton) String() string {
	return fmt.Sprintf("[/%d]", int(b))
}

type replaceButton struct {
	from, to int
}

func (b replaceButton) apply(i int) int {
	str := strconv.Itoa(i)
	str = strings.ReplaceAll(str, strconv.Itoa(b.from), strconv.Itoa(b.to))
	return evil.Atoi(str)
}

func (b replaceButton) String() string {
	return fmt.Sprintf("[%d->%d]", b.from, b.to)
}

type octButton struct{}

func (b octButton) apply(i int) int {
	return evil.Atoi(strconv.FormatInt(int64(i), 8))
}

func (b octButton) String() string {
	return "[oct]"
}

type backspaceButton struct{}

func (b backspaceButton) apply(i int) int {
	return i / 10
}

func (b backspaceButton) String() string {
	return "[bksp]"
}

type noOpButton struct{}

func (b noOpButton) apply(i int) int {
	return i
}

func (b noOpButton) String() string {
	return "[nop]"
}

func parse(filename string) []button {
	res := []button{}
	buttonRe := regexp.MustCompile(`\[(.*?)\]`)

	for line := range load.File(filename) {
		for _, m := range buttonRe.FindAllStringSubmatch(line, -1) {
			arg := m[1]

			if arg == "oct" {
				res = append(res, octButton{})

			} else if arg == "bksp" {
				res = append(res, backspaceButton{})

			} else if n, ok := strings.CutPrefix(arg, "*"); ok {
				res = append(res, multiplyButton(evil.Atoi(n)))

			} else if n, ok := strings.CutPrefix(arg, "/"); ok {
				res = append(res, divideButton(evil.Atoi(n)))

			} else if a, b, ok := strings.Cut(arg, "->"); ok {
				res = append(res, replaceButton{from: evil.Atoi(a), to: evil.Atoi(b)})

			} else {
				res = append(res, appendButton(evil.Atoi(arg)))
			}
		}
	}

	return res
}

func main() {
	defer evil.Recover(log.Err)
	filename := load.Filename()

	buttons := parse(filename)

	// Part 1
	buttons = append(buttons, noOpButton{})
	numbers := set.New[int]()

	for _, a := range buttons {
		for _, b := range buttons {
			for _, c := range buttons {
				n := 0
				n = a.apply(n)
				n = b.apply(n)
				n = c.apply(n)

				numbers.Add(n)
			}
		}
	}

	log.Part1(ints.SumSeq(numbers.All()))
	buttons = buttons[:len(buttons)-1]

	// Part 2
	numbers = set.New(0)

	prevLen := 0
	for len(numbers) != prevLen {
		prevLen = len(numbers)

		next := make([]int, 0, len(numbers)*len(buttons))
		for n := range numbers {
			for _, b := range buttons {
				n := b.apply(n)
				if n > 9999 {
					continue
				}

				next = append(next, n)
			}
		}

		numbers.Add(next...)
	}

	log.Part2(ints.SumSeq(numbers.All()))
}
