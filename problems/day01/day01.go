package day01

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type Day01 struct {
	s1       int
	s2       int
	inputNrs []int
}

func New() Day01 {
	return Day01{}
}

func (d *Day01) Title() string {
	return "Day 01 - Dusty Shed"
}

func (d *Day01) Setup() {
	var lines = lib.ReadLines("data/01-data.txt")
	// var lines = lib.ReadLines("data/01-test-data.txt")
	for _, line := range lines {
		if len(strings.TrimSpace(line)) > 0 {
			nr := lib.StrToInt(line)
			d.inputNrs = append(d.inputNrs, nr)
		}
	}
}

type nrInfo struct {
	nr    int
	count int
}

func (d *Day01) SolveProblem1() {
	var countMap = make(map[int]nrInfo)
	for _, nr := range d.inputNrs {
		countMap = countOccurences(nr, countMap)
	}
	iter := maps.Values(countMap)
	res := slices.SortedFunc(iter, func(a, b nrInfo) int {
		return b.count - a.count
	})[0:3]
	d.s1 = 1
	for _, i := range res {
		d.s1 *= i.nr
	}
}

func (d *Day01) SolveProblem2() {
	var countMap = make(map[int]nrInfo)
	for _, nr := range d.inputNrs {
		countMap = countOccurences(nr, countMap)
	}
	iter := maps.Values(countMap)
	res := slices.SortedFunc(iter, func(a, b nrInfo) int {
		return a.count - b.count
	})[0:3]
	d.s2 = 1
	for _, i := range res {
		d.s2 *= i.nr
	}
}

func (d *Day01) Solution1() string {
	return fmt.Sprintf("%d", d.s1)
}

func (d *Day01) Solution2() string {
	return fmt.Sprintf("%d", d.s2)
}

func countOccurences(nr int, countMap map[int]nrInfo) map[int]nrInfo {
	info, ok := countMap[nr]
	if !ok {
		info = nrInfo{nr: nr, count: 0}
	}
	info.count++
	countMap[nr] = info
	return countMap
}
