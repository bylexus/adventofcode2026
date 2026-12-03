package day03

import (
	"fmt"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type Day03 struct {
	s1      int
	s2      int
	forrest []string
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
	// fmt.Printf("%v\n", d.numbers)
}

func (d *Day03) SolveProblem1() {
	squares := 0
	// x, y: start points for all possible squares
	// x2: end (right) point of each square
	for y := 0; y < len(d.forrest)-1; y++ {
		for x := 0; x < len(d.forrest[0])-1; x++ {
			for x2 := x + 1; x2 < x+len(d.forrest[0]); x2++ {
				sideLen := x2 - x
				if (y+sideLen) < len(d.forrest) && d.hasSquareCorners(x, y, sideLen, sideLen) {
					squares++
				}
			}
		}
	}
	d.s1 = squares
}

func (d *Day03) SolveProblem2() {
	squares := 0
	// x, y: start points for all possible squares
	// x2: end (right) point of each square
	for y := 0; y < len(d.forrest)-1; y++ {
		for x := 0; x < len(d.forrest[0])-1; x++ {
			for x2 := x + 1; x2 < x+len(d.forrest[0]); x2++ {
				sideLen := x2 - x
				for rotateAfter := x2 - x; rotateAfter > 0; rotateAfter-- {
					if (y+sideLen) < len(d.forrest) && d.hasSquareCorners(x, y, sideLen, rotateAfter) {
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
	// first, move in 1 dir for dir1Len, then make a 90° turn and move for dir2Len for
	// the next corner
	dir1Len := rotateAfter
	dir2Len := sideLen - rotateAfter

	tl := lib.NewCoord2D(x, y)
	tr := lib.NewCoord2D(tl.X+dir1Len, tl.Y+dir2Len)
	br := lib.NewCoord2D(tr.X-dir2Len, tr.Y+dir1Len)
	bl := lib.NewCoord2D(br.X-dir1Len, br.Y-dir2Len)

	// out-of-bounds check:
	maxX := len(d.forrest[0]) - 1
	maxY := len(d.forrest) - 1
	if tl.X < 0 || tl.X > maxX || tl.Y < 0 || tl.Y > maxY {
		return false
	}
	if tr.X < 0 || tr.X > maxX || tr.Y < 0 || tr.Y > maxY {
		return false
	}
	if br.X < 0 || br.X > maxX || br.Y < 0 || br.Y > maxY {
		return false
	}
	if bl.X < 0 || bl.X > maxX || bl.Y < 0 || bl.Y > maxY {
		return false
	}

	if d.forrest[tl.Y][tl.X] == '#' &&
		d.forrest[tr.Y][tr.X] == '#' &&
		d.forrest[bl.Y][bl.X] == '#' &&
		d.forrest[br.Y][br.X] == '#' {
		return true
	}
	return false
}
