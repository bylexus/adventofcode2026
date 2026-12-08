package day08

import (
	"fmt"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type Day08 struct {
	s1             string
	s2             uint64
	seed           string
	passwordStart  int
	passwordLength int
}

func New() Day08 {
	return Day08{s1: "", s2: 0}
}

func (d *Day08) Title() string {
	return "Day 08 - Word Pass"
}

func (d *Day08) Setup() {
	// var lines = lib.ReadLines("data/08-test-data.txt")
	var lines = lib.ReadLines("data/08-data.txt")
	var seed = strings.TrimSpace(strings.Replace(lines[0], "Seed:", "", -1))
	var pwStart = lib.StrToInt(strings.TrimSpace(strings.Replace(lines[1], "Password start:", "", -1)))
	var pwLength = lib.StrToInt(strings.TrimSpace(strings.Replace(lines[2], "Password length:", "", -1)))
	d.seed = seed
	d.passwordStart = pwStart
	d.passwordLength = pwLength
	fmt.Printf("%#v\n", d)
}

func (d *Day08) SolveProblem1() {
	pw := d.seed
	step := 1
	for len(pw) < 2*(d.passwordStart+d.passwordLength) {
		// start index: step - 1
		// end index: 2*step
		// 1: idx 0       abcde -> abcdea
		// 2: idx 1, 2    abcdea -> abcdeacb
		// 3: idx 2,3,4
		// 4: idx 3,4,5,6

		for i := step*2 - 1; i >= step; i-- {
			idx := i - 1
			pw += string(pw[idx])
		}
		step++
		fmt.Printf("%s\n\n", pw)
	}
	d.s1 = pw[d.passwordStart-1 : d.passwordStart+d.passwordLength-1]
}

func (d *Day08) SolveProblem2() {
	d.s2 = 0
}

func (d *Day08) Solution1() string {
	return fmt.Sprintf("%s", d.s1)
}

func (d *Day08) Solution2() string {
	return fmt.Sprintf("%d", d.s2)
}
