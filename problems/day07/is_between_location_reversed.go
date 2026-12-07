package day07

import (
	"fmt"

	"alexi.ch/aoc/2026/lib"
)

type IsBetweenLocationReversed struct {
	Location
	between1, between2 string
}

func (l *IsBetweenLocationReversed) getCacheLocation() *lib.Coord {
	return coordCache[l.getName()]
}

// A = 2*between1 - between2
func (l *IsBetweenLocationReversed) lookupLocation(iMap InstructionMap) lib.Coord {
	cachedCoord := coordCache[l.getName()]
	if cachedCoord != nil {
		return *cachedCoord
	} else {
		loc1 := iMap[l.between1].lookupLocation(iMap)
		loc2 := iMap[l.between2].lookupLocation(iMap)
		myLoc := lib.NewCoord2D(
			2*loc1.X-loc2.X,
			2*loc1.Y-loc2.Y,
		)
		// memoization
		coordCache[l.getName()] = &myLoc
		return myLoc
	}
}

func (l *IsBetweenLocationReversed) String() string {
	cached := ""
	if coordCache[l.getName()] != nil {
		cached = " [c]"
	}
	return fmt.Sprintf("%s = 2*%s - %s%s", l.getName(), l.between1, l.between2, cached)
}

func (l *IsBetweenLocationReversed) Reset() {
	coordCache[l.getName()] = nil
}

func (l *IsBetweenLocationReversed) calcCachedValue() *lib.Coord {
	// we have it already:
	if cachedValue := coordCache[l.getName()]; cachedValue != nil {
		return cachedValue
	}

	// we only calc the value if the dependent variables has a cached value already:
	bValue := coordCache[l.between1]
	cValue := coordCache[l.between2]
	if bValue != nil && cValue != nil {
		// fmt.Printf("Calculating %s\n", l.getName())
		myLoc := lib.NewCoord2D(
			2*bValue.X-cValue.X,
			2*bValue.Y-cValue.Y,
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
