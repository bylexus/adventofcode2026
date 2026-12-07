package day07

import (
	"fmt"

	"alexi.ch/aoc/2026/lib"
)

type IsBetweenLocation struct {
	Location
	betweenA, betweenB string
}

func (l *IsBetweenLocation) getCacheLocation() *lib.Coord {
	return coordCache[l.getName()]
}

func (l *IsBetweenLocation) lookupLocation(iMap InstructionMap) lib.Coord {
	fmt.Printf("Lookup Location for %s: between %s and %s\n", l.getName(), l.betweenA, l.betweenB)
	cachedCoord := coordCache[l.getName()]
	if cachedCoord != nil {
		return *cachedCoord
	} else {
		locA := iMap[l.betweenA].lookupLocation(iMap)
		locB := iMap[l.betweenB].lookupLocation(iMap)
		myLoc := lib.NewCoord2D(
			(locA.X+locB.X)/2,
			(locA.Y+locB.Y)/2,
		)
		// memoization
		coordCache[l.getName()] = &myLoc
		return myLoc
	}
}

func (l *IsBetweenLocation) String() string {
	cached := ""
	if coordCache[l.getName()] != nil {
		cached = " [c]"
	}
	return fmt.Sprintf("%s is between %s and %s%s", l.getName(), l.betweenA, l.betweenB, cached)
}

func (l *IsBetweenLocation) Reset() {
	coordCache[l.getName()] = nil
}

func (l *IsBetweenLocation) calcCachedValue() *lib.Coord {
	// we have it already:
	if cachedValue := coordCache[l.getName()]; cachedValue != nil {
		return cachedValue
	}

	// we only calc the value if the dependent variables has a cached value already:
	aValue := coordCache[l.betweenA]
	bValue := coordCache[l.betweenB]
	if aValue != nil && bValue != nil {
		// fmt.Printf("Calculating %s\n", l.getName())
		myLoc := lib.NewCoord2D(
			(aValue.X+bValue.X)/2,
			(aValue.Y+bValue.Y)/2,
		)
		// memoization
		coordCache[l.getName()] = &myLoc
		return &myLoc
	}

	// nil means we could not calc our value, because the other variable
	// has no cached value, too
	// fmt.Printf("Awaiting %s\n", l.getName())
	return nil
}
