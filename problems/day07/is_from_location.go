package day07

import (
	"fmt"

	"alexi.ch/aoc/2026/lib"
)

type IsFromLocation struct {
	Location
	fromLocation string
	distance     lib.Coord
}

func (l *IsFromLocation) getCacheLocation() *lib.Coord {
	return coordCache[l.getName()]
}

func (l *IsFromLocation) lookupLocation(iMap InstructionMap) lib.Coord {
	fmt.Printf("Lookup Location for %s: distance from  %s\n", l.getName(), l.fromLocation)
	cachedCoord := l.getCacheLocation()
	if cachedCoord != nil {
		return *cachedCoord
	} else {
		fromLoc := iMap[l.fromLocation]
		// if fromLoc == nil {
		// 	// If we could not find it, we need to determine it with a "reverse lookup":
		// 	// A (this) = N from B means:
		// 	// we need to look where B is used, and need to determine it from there:
		// 	// e.g. "C is between B and D" means:
		// 	// B = 2*C - D
		// 	panic(fmt.Sprintf("Cannot determine location for %s\n", l.fromLocation))
		// }
		fromCoords := fromLoc.lookupLocation(iMap)
		myLoc := fromCoords.Add(l.distance)
		// memoization
		coordCache[l.getName()] = &myLoc
		return myLoc
	}
}

func (l *IsFromLocation) String() string {
	cached := ""
	if coordCache[l.getName()] != nil {
		cached = " [c]"
	}
	return fmt.Sprintf("%s is %d,%d from %s%s", l.getName(), l.distance.X, l.distance.Y, l.fromLocation, cached)
}

func (l *IsFromLocation) Reset() {
	coordCache[l.getName()] = nil
}

func (l *IsFromLocation) calcCachedValue() *lib.Coord {
	// we have it already:
	if cachedValue := coordCache[l.getName()]; cachedValue != nil {
		return cachedValue
	}

	// we only calc the value if the dependent variable has a cached value already:
	otherCachedValue := coordCache[l.fromLocation]
	if otherCachedValue != nil {
		// fmt.Printf("Calculating %s\n", l.getName())
		myLoc := otherCachedValue.Add(l.distance)
		// memoization
		coordCache[l.getName()] = &myLoc
		return &myLoc
	}

	// nil means we could not calc our value, because the other variable
	// has no cached value, too
	// fmt.Printf("Awaiting %s\n", l.getName())
	return nil
}
