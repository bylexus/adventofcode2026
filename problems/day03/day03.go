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
	// for each '#', which is the top-left corner of a square,
	// we test all possible square widths and rotations:
	for y := 0; y < len(d.forrest)-1; y++ {
		for x := 0; x < len(d.forrest[0])-1; x++ {
			if d.forrest[y][x] != '#' {
				continue
			}
			for x2 := x + 1; x2 < x+len(d.forrest[0]); x2++ {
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
	// for each '#', which is the top-left corner of a square,
	// we test all possible square widths and rotations:
	for y := 0; y < len(d.forrest)-1; y++ {
		for x := 0; x < len(d.forrest[0])-1; x++ {
			if d.forrest[y][x] != '#' {
				continue
			}
			for x2 := x + 1; x2 < x+len(d.forrest[0]); x2++ {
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
				for rotateAfter := x2 - x; rotateAfter > 0; rotateAfter-- {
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

	tl := lib.NewCoord2D(x, y)
	tr := lib.NewCoord2D(tl.X+dir1Len, tl.Y+dir2Len)
	br := lib.NewCoord2D(tr.X-dir2Len, tr.Y+dir1Len)
	bl := lib.NewCoord2D(br.X-dir1Len, br.Y-dir2Len)

	// out-of-bounds check:
	if tl.X < 0 || tl.X > d.maxX || tl.Y < 0 || tl.Y > d.maxY {
		return false
	}
	if tr.X < 0 || tr.X > d.maxX || tr.Y < 0 || tr.Y > d.maxY {
		return false
	}
	if br.X < 0 || br.X > d.maxX || br.Y < 0 || br.Y > d.maxY {
		return false
	}
	if bl.X < 0 || bl.X > d.maxX || bl.Y < 0 || bl.Y > d.maxY {
		return false
	}

	// check if all 4 corners of the (rotated) square are #:
	if d.forrest[tl.Y][tl.X] == '#' &&
		d.forrest[tr.Y][tr.X] == '#' &&
		d.forrest[bl.Y][bl.X] == '#' &&
		d.forrest[br.Y][br.X] == '#' {
		return true
	}
	return false
}
