package day03

import (
	"fmt"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type Day03 struct {
	s1         int
	s2         int
	forrest    []string
	maxX, maxY int
}

func New() Day03 {
	return Day03{s1: 0, s2: 0, forrest: make([]string, 0)}
}

func (d *Day03) Title() string {
	return "Day 03 - Foggy Forest"
}

func (d *Day03) Setup() {
	// var lines = lib.ReadLines("data/03-test-data.txt")
	var lines = lib.ReadLines("data/03-data.txt")
	for _, line := range lines {
		if line = strings.TrimSpace(line); len(line) > 0 {
			d.forrest = append(d.forrest, line)
		}
	}
	d.maxY = len(d.forrest) - 1
	d.maxX = len(d.forrest[0]) - 1
	// fmt.Printf("%v\n", d.numbers)
}

func (d *Day03) SolveProblem1() {
	squares := 0
	width := len(d.forrest[0])
	// for each '#', which is the top-left corner of a square,
	// we test all possible square widths and rotations:
	for y := 0; y < d.maxY; y++ {
		for x := 0; x < d.maxX; x++ {
			if d.forrest[y][x] != '#' {
				continue
			}
			for x2 := x + 1; x2 < x+width; x2++ {
				sideLen := x2 - x
				if d.hasSquareCorners(x, y, sideLen, sideLen) {
					squares++
				}
			}
		}
	}
	d.s1 = squares
}

func (d *Day03) SolveProblem2() {
	squares := 0
	width := len(d.forrest[0])
	// for each '#', which is the top-left corner of a square,
	// we test all possible square widths and rotations:
	for y := 0; y < d.maxY; y++ {
		for x := 0; x < d.maxX; x++ {
			if d.forrest[y][x] != '#' {
				continue
			}
			// form all possible squares from the start x/y, max as wide as the field,
			// and test them including all rotated versions:
			for x2 := x + 1; x2 < x+width; x2++ {
				sideLen := x2 - x
				// rotation: we do a "manhattan rotation": a side with length 4 is "rotated" by
				// moving the corner one left, down:
				// e.g.:
				// #....#
				// becomes (rotate 1)
				// #....
				//     #
				// then becomes (rotate 2)
				// #...
				//    .
				//    #
				// ... and so on, until:
				// #
				// .
				// .
				// .
				// .
				// #
				// here, "rotateAfter" means:
				// for an edge of length n, do x steps, then AFTER that step, rotate 90° and go (n-x) steps in that direction.

				// this loop forms the manhattan-rotated versions of the actual square:
				for rotateAfter := sideLen; rotateAfter > 0; rotateAfter-- {
					if d.hasSquareCorners(x, y, sideLen, rotateAfter) {
						squares++
					}
				}
			}
		}
	}
	d.s2 = squares
}

func (d *Day03) Solution1() string {
	return fmt.Sprintf("%d", d.s1)
}

func (d *Day03) Solution2() string {
	return fmt.Sprintf("%d", d.s2)
}

func (d *Day03) hasSquareCorners(x, y, sideLen int, rotateAfter int) bool {
	// for an edge of length `sideLen`, do `rotateAfter`steps,
	// then AFTER that step, rotate 90° and go (`sideLen` - `rotateAfter`) steps in that direction.
	dir1Len := rotateAfter
	dir2Len := sideLen - rotateAfter

	tlX := x
	tlY := y
	trX := tlX + dir1Len
	trY := tlY + dir2Len
	brX := trX - dir2Len
	brY := trY + dir1Len
	blX := brX - dir1Len
	blY := brY - dir2Len

	// out-of-bounds check:
	if trX < 0 || trX > d.maxX || trY < 0 || trY > d.maxY {
		return false
	}
	if brX < 0 || brX > d.maxX || brY < 0 || brY > d.maxY {
		return false
	}
	if blX < 0 || blX > d.maxX || blY < 0 || blY > d.maxY {
		return false
	}

	// check if all 4 corners of the (rotated) square are #:
	if d.forrest[trY][trX] == '#' &&
		d.forrest[blY][blX] == '#' &&
		d.forrest[brY][brX] == '#' {
		return true
	}
	return false
}
