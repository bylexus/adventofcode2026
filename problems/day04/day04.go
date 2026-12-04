package day04

import (
	"fmt"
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
// First approach: Works, but only for Problem 1:
// for each barcode, we try repeating 1, then 2, then 3.... chars and check if it matches.
// from the chars, some of them may be placeholders, so all permutations of that sequence is needed.
// so we need an algorithm that generates all permutations of a given string (e.g. 'r?v??'), by keeping the fixed entries).
//
// for problem 2, this does not work...
// after some guessing, I found out that it is waaaaay simpler:
// cut the barcode in equal length parts (e.g. start with len 1, then len 2, then len 3 per part),
// and lay them "on top" (create a layer of parts). if any overlayed char conflicts, it cannot be repeated.
// e.g.:
// barcode: "abc???a???b???c", split in parts of len = 3:
// abc
// ???
// a??
// ?b?
// ??c
// all those parts can be layered on top of each other, and do not conflict, while:
// barcode: aaaaac, in parts of len = 3:
// aaa
// aac
// CANNOT be overlayed: the chars in pos 3 (a, c) cannot be in the same position.
func (d *Day04) SolveProblem1() {
	for _, barcode := range d.barcodes {
		d.s1 += d.minSequence(barcode)
	}
}

func (d *Day04) SolveProblem2() {
	barcode := strings.Join(d.barcodes, "")
	d.s2 = d.minSequence(barcode)
}

func (d *Day04) Solution1() string {
	return fmt.Sprintf("%d", d.s1)
}

func (d *Day04) Solution2() string {
	return fmt.Sprintf("%d", d.s2)
}

// calcs if a sequence of length p can be repeated:
// we 'split' the barcode in parts of len p, and check if all those
// parts can be "overlayed" onto each other without conflict.
//
// ??bg?v??  can be repeated after 4 chars:
// ??bg <-- part 1, len 4
// ?v?? <-- part 2, len 4
// no conflict on the parts, so works!
func (d *Day04) checkIfSequenceCanBeRepeated(barcode string, p int) bool {
	overlayBuffer := make([]rune, p)
	parts := lib.CutIntoPartsOfLen(barcode, p)
	for _, part := range parts {
		for i, entry := range part {
			if entry == '?' {
				continue
			}
			if overlayBuffer[i] == 0 {
				overlayBuffer[i] = entry
			} else {
				if overlayBuffer[i] != entry {
					return false
				}
			}
		}
	}
	return true
}

// finds the min length of the sequence that can be repeated
func (d *Day04) minSequence(barcode string) int {
	for p := 1; p < len(barcode); p++ {
		if d.checkIfSequenceCanBeRepeated(barcode, p) {
			return p
		}
	}
	return len(barcode)
}
