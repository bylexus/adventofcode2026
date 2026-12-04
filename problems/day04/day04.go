package day04

import (
	"fmt"
	"slices"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type Day04 struct {
	s1       int
	s2       int
	barcodes []string
}

func New() Day04 {
	return Day04{s1: 0, s2: 0, barcodes: make([]string, 0)}
}

func (d *Day04) Title() string {
	return "Day 04 - Perilous Pier"
}

func (d *Day04) Setup() {
	// var lines = lib.ReadLines("data/04-test-data.txt")
	var lines = lib.ReadLines("data/04-data.txt")
	for _, line := range lines {
		line := strings.TrimSpace(line)
		if len(line) > 0 {
			d.barcodes = append(d.barcodes, line)
		}
	}
	// fmt.Printf("%v\n", d.numbers)
}

// Idea:
// for each barcode, we try repeating 1, then 2, then 3.... chars and check if it matches.
// from the chars, some of them may be placeholders, so all permutations of that sequence is needed.
// so we need an algorithm that generates all permutations of a given string (e.g. 'r?v??'), by keeping the fixed entries).
func (d *Day04) SolveProblem1() {
	d.s1 = 0
outer:
	for _, barcode := range d.barcodes {
		// fmt.Printf("Working on barcode: %s\n", barcode)
		for subLen := 0; subLen < len(barcode); subLen++ {
			sub := barcode[:subLen+1]
			// sub is the part we try to repeat - we need all permutations of that part.
			perms := d.createPermutations(sub)
			// now, for all permutations: repeat as long as the barcode is long,
			// test for a match. If we have a match, we do not need to go any further for this barcode.
			// fmt.Printf("%#v\n", perms)
			for _, perm := range perms {
				repeat := len(barcode)/len(perm) + 1
				teststr := strings.Repeat(perm, repeat)
				// fmt.Printf("repeating %s: %s\n", perm, teststr)
				// fmt.Printf("cut: %s == %s\n", barcode, teststr[:len(barcode)])

				if d.isEqual(barcode, teststr[:len(barcode)]) {
					// fmt.Printf("For barcode %s: found shortest pattern: %s\n", barcode, perm)
					d.s1 += len(perm)
					continue outer
				}
			}
		}
	}
	// perms := d.createPermutations("??abc?")
	// // perms := d.createPermutations("abcabc")
}

func (d *Day04) isEqual(str1, str2 string) bool {
	if len(str1) != len(str2) {
		return false
	}
	for i := 0; i < len(str1); i++ {
		if str1[i] != '?' && str2[i] != '?' && str1[i] != str2[i] {
			return false
		}
	}
	return true
}

func (d *Day04) SolveProblem2() {
	d.s2 = 0
}

func (d *Day04) Solution1() string {
	return fmt.Sprintf("%d", d.s1)
}

func (d *Day04) Solution2() string {
	return fmt.Sprintf("%d", d.s2)
}

func (d *Day04) createPermutations(sub string) []string {
	// else, create them
	perms := permutations([]string{"r", "o", "y", "g", "b", "v"}, sub)

	return perms
}

var createdPermutations = make(map[string][]string)

// Returns all permutations of a given set of values, for a given length.
// For example all combinations of "A" and "B" for a given length of 3 (e.g. "AAA", "ABA" etc.)
// --> with a twist: the "mask" defines the length of the given permutations, with some fixed entries:
// e.g. mask :) '??foo???' --> only the chars with the '?' are being permuted - 'foo' always stays as-is.
//
// Example:
//
//	perms := Permutations([]string{"A", "B"}, "???ab??")
//	// -> [["A", "A", "A"], ["A", "A", "B"], ["A", "B", "A"], ["A", "B", "B"], ["B", "A", "A"], ["B", "A", "B"], ["B", "B", "A"], ["B", "B", "B"]]
func permutations(values []string, mask string) []string {
	// we have it in memory already, return it:
	if perms, ok := createdPermutations[mask]; ok {
		return perms
	}

	res := make([]string, 0)
	length := len(mask)
	if length <= 0 {
		return res
	}

	singlePerms := make([]string, 0)
	if mask[0] == '?' {
		singlePerms = slices.Concat(singlePerms, values)
	} else {
		singlePerms = []string{string(mask[0])}
	}

	if length == 1 {
		res = append(res, singlePerms...)
	} else {
		prevPerms := permutations(values, mask[1:])
		for _, perm := range singlePerms {
			for _, prevPerm := range prevPerms {
				newPerm := perm + prevPerm
				res = append(res, newPerm)
			}
		}
	}

	return res
}
