package day07

import (
	"fmt"
	"regexp"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type CoordCache map[string]*lib.Coord
type InstructionMap map[string]ILocation
type InstructionsMapP2 map[string][]ILocation

var coordCache = make(CoordCache)

type Day07 struct {
	s1            string
	s2            string
	instructions1 InstructionMap
	instructions2 InstructionsMapP2
}

func New() Day07 {
	return Day07{s1: "", s2: "", instructions1: make(InstructionMap), instructions2: make(InstructionsMapP2)}
}

func (d *Day07) Title() string {
	return "Day 07 - Lava Flows"
}

func (d *Day07) Setup() {
	// var lines = lib.ReadLines("data/07-test-data.txt")
	var lines = lib.ReadLines("data/07-data.txt")
	d.parseInputFor1(lines)
	d.parseInputFor2(lines)
	// fmt.Printf("%s\n", d.instructions)
}

func (d *Day07) parseInputFor1(lines []string) {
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
			l := Location{name: name}
			rl := IsAtLocation{Location: l, coord: coord}
			d.instructions1[name] = &rl
		} else if m := isFromMatcher.FindStringSubmatch(line); m != nil {
			name := m[1]
			coordFrom := lib.NewCoord2D(lib.StrToInt(m[2]), lib.StrToInt(m[3]))
			otherName := m[4]
			l := Location{name: name}
			rl := IsFromLocation{Location: l, fromLocation: otherName, distance: coordFrom}
			d.instructions1[name] = &rl
		} else if m := isBetweenMatcher.FindStringSubmatch(line); m != nil {
			name := m[1]
			nameA := m[2]
			nameB := m[3]
			l := Location{name: name}
			rl := IsBetweenLocation{Location: l, betweenA: nameA, betweenB: nameB}
			d.instructions1[name] = &rl
		} else {
			panic(fmt.Sprintf("Unknown instruction: %s", line))
		}
	}
}

func (d *Day07) parseInputFor2(lines []string) {
	isAtMatcher := regexp.MustCompile(`(\w+) is at ([+-]?\d+),([+-]?\d+)`)
	isFromMatcher := regexp.MustCompile(`(\w+) is ([+-]?\d+),([+-]?\d+) from (\w+)`)
	isBetweenMatcher := regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
	for _, line := range lines {
		if len(strings.TrimSpace(line)) == 0 {
			continue
		}
		// simplest form: A is at x,y:
		if m := isAtMatcher.FindStringSubmatch(line); m != nil {
			name := m[1]
			coord := lib.NewCoord2D(lib.StrToInt(m[2]), lib.StrToInt(m[3]))
			l := Location{name: name}
			rl := IsAtLocation{Location: l, coord: coord}
			if _, ok := d.instructions2[name]; !ok {
				d.instructions2[name] = make([]ILocation, 0)
			}
			d.instructions2[name] = append(d.instructions2[name], &rl)

		} else if m := isFromMatcher.FindStringSubmatch(line); m != nil {
			// A is x,y from B:
			// here, we store the formula for all 2 variables:
			// - IsFromLocation for A (A = B + xy)
			// - IsFromLocation for B (B = A - xy, or B = A + (-xy))
			// Example:
			//   A is -2, 3 from B
			//   If B is 4,3, then
			//   A = B + xy = (4,3) + (-2,3) = (2,6)
			//   B = A + (-xy) = (2,6) + (2,-3) = (4,3)
			name := m[1]
			coordFrom := lib.NewCoord2D(lib.StrToInt(m[2]), lib.StrToInt(m[3]))
			otherName := m[4]
			// A = B + xy:
			l := Location{name: name}
			rl := IsFromLocation{Location: l, fromLocation: otherName, distance: coordFrom}
			if _, ok := d.instructions2[name]; !ok {
				d.instructions2[name] = make([]ILocation, 0)
			}
			d.instructions2[name] = append(d.instructions2[name], &rl)

			// B = A + (-xy)
			l = Location{name: otherName}
			rl = IsFromLocation{Location: l, fromLocation: name, distance: lib.NewCoord2D(-1*coordFrom.X, -1*coordFrom.Y)}
			d.instructions2[otherName] = append(d.instructions2[otherName], &rl)

		} else if m := isBetweenMatcher.FindStringSubmatch(line); m != nil {
			// A is between B and C:
			// here, we store the formulas for all 3 variables:
			// A = (B + C) / 2 (IsBetweenLocation)
			// B = A*2 - C
			// C = A*2 - B
			//
			nameA := m[1]
			nameB := m[2]
			nameC := m[3]

			// A = (B + C) /2
			l := Location{name: nameA}
			rl := IsBetweenLocation{Location: l, betweenA: nameB, betweenB: nameC}
			if _, ok := d.instructions2[nameA]; !ok {
				d.instructions2[nameA] = make([]ILocation, 0)
			}
			d.instructions2[nameA] = append(d.instructions2[nameA], &rl)

			// B = 2*A - C
			l = Location{name: nameB}
			rrl := IsBetweenLocationReversed{Location: l, between1: nameA, between2: nameC}
			d.instructions2[nameB] = append(d.instructions2[nameB], &rrl)

			// C = 2*A - B
			l = Location{name: nameC}
			rrl = IsBetweenLocationReversed{Location: l, between1: nameA, between2: nameB}
			d.instructions2[nameC] = append(d.instructions2[nameC], &rrl)
		} else {
			panic(fmt.Sprintf("Unknown instruction: %s", line))
		}
	}
}

// we go from SHOVEL, and "shovel all the way back" recursively :-)
func (d *Day07) SolveProblem1() {
	shovel := d.instructions1["SHOVEL"]
	location := shovel.lookupLocation(d.instructions1)
	d.s1 = fmt.Sprintf("%d,%d", location.X, location.Y)
}

// OK, we're missing some pieces in between here... maybe we have to process this in multiple steps (loop)
// and process the items with some deduction:
// "A is between B and C": A = (B+C)/2 --> so if we know A and B, but not C, we can deduce C: C = 2*A - B
// "A is -56,+56 from B": If we know A instead, B is A + coords
// So we need to formulate all "formulas" for a variable, and add it to the list of possible formulas.
// example:
// "A is between B and C":
// A = (B+C)/2 (original)
// but also:
// B = 2*A - C
// C = 2*A - B
// so first we calculate all we CAN calculate by solving it as in Solution 1, but process each item separately.
// then, we try the deduction approach.
func (d *Day07) SolveProblem2() {
	var xValue *lib.Coord = nil
	for xValue == nil {
		for name, instructions := range d.instructions2 {
			name = name
			for _, instr := range instructions {
				instr.calcCachedValue()
			}
		}
		xValue = coordCache["X"]
	}
	d.s2 = fmt.Sprintf("%d,%d", xValue.X, xValue.Y)
	// for _, l := range d.instructions {
	// 	l.Reset()
	// }
	// theX := d.instructions["X"]
	// location := theX.lookupLocation(d.instructions)
	// d.s2 = fmt.Sprintf("%d,%d", location.X, location.Y)
}

func (d *Day07) Solution1() string {
	return fmt.Sprintf("%s", d.s1)
}

func (d *Day07) Solution2() string {
	return fmt.Sprintf("%s", d.s2)
}

type ILocation interface {
	lookupLocation(iMap InstructionMap) lib.Coord
	getCacheLocation() *lib.Coord
	calcCachedValue() *lib.Coord
	getName() string
	String() string
	Reset()
}
type Location struct {
	name string
}

func (l *Location) getName() string {
	return l.name
}
