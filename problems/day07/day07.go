package day07

import (
	"fmt"
	"regexp"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type Day07 struct {
	s1           string
	s2           string
	instructions InstructionMap
}

func New() Day07 {
	return Day07{s1: "", s2: "", instructions: make(InstructionMap)}
}

func (d *Day07) Title() string {
	return "Day 07 - Lava Flows"
}

func (d *Day07) Setup() {
	// var lines = lib.ReadLines("data/07-test-data.txt")
	var lines = lib.ReadLines("data/07-data.txt")
	d.parseInput(lines)
	// fmt.Printf("%s\n", d.instructions)
}

func (d *Day07) parseInput(lines []string) {
	isAtMatcher := regexp.MustCompile(`(\w+) is at ([+-]?\d+),([+-]?\d+)`)
	isFromMatcher := regexp.MustCompile(`(\w+) is ([+-]?\d+),([+-]?\d+) from (\w+)`)
	isBetweenMatcher := regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
	for _, line := range lines {
		if len(strings.TrimSpace(line)) == 0 {
			continue
		}
		if m := isAtMatcher.FindStringSubmatch(line); m != nil {
			name := m[1]
			coord := lib.NewCoord2D(lib.StrToInt(m[2]), lib.StrToInt(m[3]))
			l := Location{coord: &coord, name: name}
			rl := IsAtLocation{Location: l}
			d.instructions[name] = &rl
		} else if m := isFromMatcher.FindStringSubmatch(line); m != nil {
			name := m[1]
			coordFrom := lib.NewCoord2D(lib.StrToInt(m[2]), lib.StrToInt(m[3]))
			otherName := m[4]
			l := Location{coord: nil, name: name}
			rl := IsFromLocation{Location: l, fromLocation: otherName, distance: coordFrom}
			d.instructions[name] = &rl
		} else if m := isBetweenMatcher.FindStringSubmatch(line); m != nil {
			name := m[1]
			nameA := m[2]
			nameB := m[3]
			l := Location{coord: nil, name: name}
			rl := IsBetweenLocation{Location: l, betweenA: nameA, betweenB: nameB}
			d.instructions[name] = &rl
		} else {
			panic(fmt.Sprintf("Unknown instruction: %s", line))
		}
	}
}

// we go from SHOVEL, and "shovel all the way back" recursively :-)
func (d *Day07) SolveProblem1() {
	shovel := d.instructions["SHOVEL"]
	location := shovel.lookupLocation(d.instructions)
	d.s1 = fmt.Sprintf("%d,%d", location.X, location.Y)
}

// OK, we're missing some pieces in between here... maybe we have to process this in multiple steps (loop)
// and process the items with some deduction:
// "A is between B and C": A = (B+C)/2 --> so if we know A and B, but not C, we can deduce C: C = 2*A - B
// "A is -56,+56 from B": If we know A instead, B is A + coords
// so first we calculate all we CAN calculate by solving it as in Solution 1, but process each item separately.
// then, we try the deduction approach.
func (d *Day07) SolveProblem2() {
	for _, l := range d.instructions {
		l.Reset()
	}
	theX := d.instructions["X"]
	location := theX.lookupLocation(d.instructions)
	d.s2 = fmt.Sprintf("%d,%d", location.X, location.Y)
}

func (d *Day07) Solution1() string {
	return fmt.Sprintf("%s", d.s1)
}

func (d *Day07) Solution2() string {
	return fmt.Sprintf("%s", d.s2)
}

type InstructionMap map[string]ILocation

type ILocation interface {
	lookupLocation(iMap InstructionMap) lib.Coord
	getName() string
	String() string
	Reset()
}
type Location struct {
	name  string
	coord *lib.Coord
}

func (l *Location) getName() string {
	return l.name
}

type IsAtLocation struct {
	Location
}

func (l *IsAtLocation) lookupLocation(iMap InstructionMap) lib.Coord {
	return *l.coord
}

func (l *IsAtLocation) String() string {
	return fmt.Sprintf("%s is at %d,%d", l.getName(), l.coord.X, l.coord.Y)
}

func (l *IsAtLocation) Reset() {
	// noop
}

type IsFromLocation struct {
	Location
	fromLocation string
	distance     lib.Coord
}

func (l *IsFromLocation) lookupLocation(iMap InstructionMap) lib.Coord {
	fmt.Printf("Lookup Location for %s: distance from  %s\n", l.getName(), l.fromLocation)
	if l.coord != nil {
		return *l.coord
	} else {
		fromLoc := iMap[l.fromLocation]
		if fromLoc == nil {
			panic(fmt.Sprintf("Cannot determine location for %s\n", l.fromLocation))
		}
		fromCoords := fromLoc.lookupLocation(iMap)
		myLoc := fromCoords.Add(l.distance)
		// memoization
		l.coord = &myLoc
		return myLoc
	}
}

func (l *IsFromLocation) String() string {
	cached := ""
	if l.coord != nil {
		cached = " [c]"
	}
	return fmt.Sprintf("%s is %d,%d from %s%s", l.getName(), l.distance.X, l.distance.Y, l.fromLocation, cached)
}

func (l *IsFromLocation) Reset() {
	l.coord = nil
}

type IsBetweenLocation struct {
	Location
	betweenA, betweenB string
}

func (l *IsBetweenLocation) lookupLocation(iMap InstructionMap) lib.Coord {
	fmt.Printf("Lookup Location for %s: between %s and %s\n", l.getName(), l.betweenA, l.betweenB)
	if l.coord != nil {
		return *l.coord
	} else {
		var locA *lib.Coord = nil
		var locB *lib.Coord = nil
		locAObj := iMap[l.betweenA]
		locBObj := iMap[l.betweenB]
		if locAObj != nil {
			c := locAObj.lookupLocation(iMap)
			locA = &c
		}
		if locBObj != nil {
			c := locBObj.lookupLocation(iMap)
			locB = &c
		}
		if locA == nil {
			panic(fmt.Sprintf("Cannot determine Location for s %s\n", l.betweenA))
		}
		if locB == nil {
			panic(fmt.Sprintf("Cannot determine Location for s %s\n", l.betweenB))
		}
		myLoc := lib.NewCoord2D(
			(locA.X+locB.X)/2,
			(locA.Y+locB.Y)/2,
		)
		// memoization
		l.coord = &myLoc
		return myLoc
	}
}

func (l *IsBetweenLocation) String() string {
	cached := ""
	if l.coord != nil {
		cached = " [c]"
	}
	return fmt.Sprintf("%s is between %s and %s%s", l.getName(), l.betweenA, l.betweenB, cached)
}

func (l *IsBetweenLocation) Reset() {
	l.coord = nil
}
