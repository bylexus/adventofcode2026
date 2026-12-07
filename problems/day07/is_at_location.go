package day07

import (
	"fmt"

	"alexi.ch/aoc/2026/lib"
)

type IsAtLocation struct {
	Location
	coord lib.Coord
}

func (l *IsAtLocation) lookupLocation(iMap InstructionMap) lib.Coord {
	return l.coord
}

func (l *IsAtLocation) String() string {
	return fmt.Sprintf("%s is at %d,%d", l.getName(), l.coord.X, l.coord.Y)
}

func (l *IsAtLocation) Reset() {
	// noop
}

func (l *IsAtLocation) getCacheLocation() *lib.Coord {
	return &l.coord
}
func (l *IsAtLocation) calcCachedValue() *lib.Coord {
	return &l.coord
}
