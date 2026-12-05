package day05

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type Button interface {
	apply(nr int) int
}

// [A] btn: Append A: 4 [3] --> 43
type PlainNrBtn struct {
	nr int
}

func (b *PlainNrBtn) apply(nr int) int {
	if nr == 0 {
		return b.nr
	}
	return 10*nr + b.nr
}

// [*A]: Multiply with A
type MultBtn struct {
	nr int
}

func (b *MultBtn) apply(nr int) int {
	if nr == 0 {
		return nr
	}
	return b.nr * nr
}

// [/A]: Div with A (integer, round down)
type DivBtn struct {
	nr int
}

func (b *DivBtn) apply(nr int) int {
	if nr == 0 {
		return nr
	}
	return nr / b.nr
}

// [A->B] Swap all A's with Bs
type SwapBtn struct {
	nrA, nrB   int
	strA, strB string
}

func (b *SwapBtn) getAStr() string {
	if b.strA == "" {
		b.strA = strconv.FormatInt(int64(b.nrA), 10)
	}
	return b.strA
}

func (b *SwapBtn) getBStr() string {
	if b.strB == "" {
		b.strB = strconv.FormatInt(int64(b.nrB), 10)
	}
	return b.strB
}

func (b *SwapBtn) apply(nr int) int {
	s := strconv.FormatInt(int64(nr), 10)
	return lib.StrToInt(strings.ReplaceAll(s, b.getAStr(), b.getBStr()))
}

// [oct] --> converts nr to ocal value: 12 --> 14
type OctBtn struct {
}

func (b *OctBtn) apply(nr int) int {
	return lib.StrToInt(strconv.FormatInt(int64(nr), 8))
}

// [bksp] Backspace
type BkspBtn struct{}

func (b *BkspBtn) apply(nr int) int {
	if nr == 0 {
		return nr
	}
	return nr / 10
}

type Day05 struct {
	s1      int
	s2      int
	buttons []Button
}

func New() Day05 {
	return Day05{s1: 0, s2: 0, buttons: make([]Button, 0)}
}

func (d *Day05) Title() string {
	return "Day 05 - Rhythmic Factory"
}

func (d *Day05) Setup() {
	// var lines = lib.ReadLines("data/05-test-data.txt")
	var lines = lib.ReadLines("data/05-data.txt")
	input := strings.TrimSpace(lines[0])
	d.parseInput(input)
}

func (d *Day05) SolveProblem1() {
	rounds := 3
	solutions := make(map[int]struct{}, 0)
	inputNrs := []int{0}

	// make n rounds:
	for r := 0; r < rounds; r++ {
		// in each round: go through all input numbers, process them:
		for _, inputNr := range inputNrs {
			// apply each btn to the input nr: If it is a different output than the input, add it to the solutions:
			// then, the solutions become the new input nrs for the next round
			for _, btn := range d.buttons {
				output := btn.apply(inputNr)
				if output != inputNr {
					solutions[output] = struct{}{}
				}
			}
		}
		inputNrs = slices.Collect(maps.Keys(solutions))
	}
	s := slices.Collect(maps.Keys(solutions))
	d.s1 = lib.Sum(s)
}

func (d *Day05) SolveProblem2() {
	solutions := make(map[int]struct{}, 0)
	nextRound := []int{0}

	// make rounds as long as a round emits new numbers:
	for len(nextRound) > 0 {
		// in each round: go through all already collected solution numbers, process them:
		process := slices.Clone(nextRound)
		nextRound = []int{}
		for _, inputNr := range process {
			// apply each btn to the input nr: If it is a different output than the input, and if it is not already
			// in the solutions, AND it is less than 10000, then add it to the solutions.
			// The solutions become the inputs for the next round. We loop as long as we did some work:
			for _, btn := range d.buttons {
				output := btn.apply(inputNr)
				if _, inMap := solutions[output]; !inMap && output != inputNr && output < 10000 {
					solutions[output] = struct{}{}
					nextRound = append(nextRound, output)
				}
			}
		}
	}
	s := slices.Collect(maps.Keys(solutions))
	d.s2 = lib.Sum(s)
}

func (d *Day05) Solution1() string {
	return fmt.Sprintf("%d", d.s1)
}

func (d *Day05) Solution2() string {
	return fmt.Sprintf("%d", d.s2)
}

func (d *Day05) parseInput(input string) {
	// [A] matcher
	plainNrBtnMatcher := regexp.MustCompile(`\[(\d+)\]`)
	plainBtns := plainNrBtnMatcher.FindAllStringSubmatch(input, -1)
	// fmt.Printf("%#v\n", plainBtns)
	for _, btn := range plainBtns {
		d.buttons = append(d.buttons, &PlainNrBtn{nr: lib.StrToInt(btn[1])})
	}

	// [*A] matcher
	multBtnMatcher := regexp.MustCompile(`\[\*(\d+)\]`)
	multBtns := multBtnMatcher.FindAllStringSubmatch(input, -1)
	// fmt.Printf("%#v\n", multBtns)
	for _, btn := range multBtns {
		d.buttons = append(d.buttons, &MultBtn{nr: lib.StrToInt(btn[1])})
	}

	// [/A] matcher
	divBtnMatcher := regexp.MustCompile(`\[\/(\d+)\]`)
	divBtns := divBtnMatcher.FindAllStringSubmatch(input, -1)
	// fmt.Printf("%#v\n", divBtns)
	for _, btn := range divBtns {
		d.buttons = append(d.buttons, &DivBtn{nr: lib.StrToInt(btn[1])})
	}

	// [A->B] matcher
	swapBtnMatcher := regexp.MustCompile(`\[(\d+)->(\d+)\]`)
	swapBtns := swapBtnMatcher.FindAllStringSubmatch(input, -1)
	// fmt.Printf("%#v\n", swapBtns)
	for _, btn := range swapBtns {
		d.buttons = append(d.buttons, &SwapBtn{nrA: lib.StrToInt(btn[1]), nrB: lib.StrToInt(btn[2])})
	}

	// [oct] matcher
	octBtnMatcher := regexp.MustCompile(`\[(oct)\]`)
	octBtns := octBtnMatcher.FindAllStringSubmatch(input, -1)
	// fmt.Printf("%#v\n", octBtns)
	for range octBtns {
		d.buttons = append(d.buttons, &OctBtn{})
	}
	// [bksp] matcher
	bkspMatcher := regexp.MustCompile(`\[(bksp)\]`)
	bksps := bkspMatcher.FindAllStringSubmatch(input, -1)
	// fmt.Printf("%#v\n", bksps)
	for range bksps {
		d.buttons = append(d.buttons, &BkspBtn{})
	}

}
