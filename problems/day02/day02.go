package day02

import (
	"fmt"
	"slices"

	"alexi.ch/aoc/2026/lib"
)

type Day02 struct {
	s1        int
	s2        int
	waypoints []rune
	program   string
}

func New() Day02 {
	return Day02{s1: 0, s2: 0, waypoints: []rune{'r', 'o', 'y', 'g', 'b', 'v'}}
}

func (d *Day02) Title() string {
	return "Day 02 - Fulminating Farmland"
}

func (d *Day02) Setup() {
	// var lines = lib.ReadLines("data/02-test-data.txt")
	var lines = lib.ReadLines("data/02-data.txt")
	d.program = lines[0]
	// fmt.Printf("%v\n", d.numbers)
}

func (d *Day02) SolveProblem1() {
	distance := 0
	actPos := 0
	for _, p := range d.program {
		// actPos = actPos % len(d.waypoints)
		distance++
		actPos = (actPos + 1) % len(d.waypoints)
		for rune(p) != d.waypoints[actPos] {
			distance++
			actPos = (actPos + 1) % len(d.waypoints)
		}
		// actPos = (actPos + 1) % len(d.waypoints)
		// fmt.Printf("act prog: %s, dist: %d\n", string(p), distance)
	}
	d.s1 = distance
}

func (d *Day02) SolveProblem2() {
	programCounter := make(map[rune]int)
	programLen := len(d.program)
	waypointLen := len(d.waypoints)

	// setup: count all program steps:
	// now we have a map with
	// prog step -> remaining entries
	for _, r := range d.waypoints {
		programCounter[r] = 0
	}
	for _, p := range d.program {
		programCounter[p]++
	}

	// now loop so long as the program has steps (programLen),
	// and check for each step what (remaining) next program entry will be the optimum (=longest distance).
	actWaypointIdx := 0
	distance := 0
	for i := 0; i < programLen; i++ {
		// go to all remaining programCounter entries (> 0), and calc the distance to the actual position.
		// Take (decrease) the one with the biggest distance. Distance = 0 means distance = 6 (go to next same color)

		// we want to travel as far as possible (6 steps), but decrease if we have no more program entries left
		for wantedDist := waypointLen; wantedDist >= 1; wantedDist-- {
			wantedNextWP := d.getWaypointColForDist(d.waypoints[actWaypointIdx], wantedDist)
			// do we have a program entry left for the wanted next wp?
			if counter := programCounter[wantedNextWP]; counter > 0 {
				// yes, program step available, travel this distance
				distance += wantedDist
				programCounter[wantedNextWP]--
				actWaypointIdx = (actWaypointIdx + wantedDist) % waypointLen
				break
			}
		}
	}

	d.s2 = distance
}

type waypointDistCombo struct {
	wp   rune
	dist int
}

var waypointDistMem = make(map[waypointDistCombo]rune)

func (d *Day02) getWaypointColForDist(actWP rune, dist int) rune {
	if dist == (len(d.waypoints)) {
		return actWP
	}
	actIdx := slices.Index(d.waypoints, actWP)
	newIdx := (actIdx + dist) % len(d.waypoints)
	return d.waypoints[newIdx]
}

func (d *Day02) Solution1() string {
	return fmt.Sprintf("%d", d.s1)
}

func (d *Day02) Solution2() string {
	return fmt.Sprintf("%d", d.s2)
}
