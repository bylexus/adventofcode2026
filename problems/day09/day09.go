package day09

import (
	"fmt"
	"slices"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type Day09 struct {
	s1            int
	s2            int
	board         [][]rune
	width, height int
}

const (
	DIR_UP    = 'u'
	DIR_RIGHT = 'r'
	DIR_DOWN  = 'd'
	DIR_LEFT  = 'l'
)

var traces = []rune{'F', '7', 'L', 'J', '-', '|'}

// maps a trace to the possible neighbour traces in all directions:
// e.g.:
// traceNeighbours['F'] => ['r'] => ['7', 'J']
// meaning:
// Trace 'F' can have '7' and 'J' as its 'r'ight neighbour
var traceNeighbours = map[rune]map[rune][]rune{
	'#': {
		DIR_UP:    {'L', 'J', '-'},
		DIR_RIGHT: {'L', 'F', '|'},
		DIR_DOWN:  {'7', 'F', '-'},
		DIR_LEFT:  {'7', 'J', '|'},
	},
	'F': {
		DIR_UP:    {'L', 'J', '-'},
		DIR_RIGHT: {'7', 'J', '-'},
		DIR_DOWN:  {'L', 'J', '|'},
		DIR_LEFT:  {'J', '7', '|'},
	},
	'7': {
		DIR_UP:    {'L', 'J', '-'},
		DIR_RIGHT: {'L', 'F', '|'},
		DIR_DOWN:  {'L', 'J', '|'},
		DIR_LEFT:  {'F', 'L', '-'},
	},
	'L': {
		DIR_UP:    {'F', '7', '|'},
		DIR_RIGHT: {'7', 'J', '-'},
		DIR_DOWN:  {'7', 'F', '-'},
		DIR_LEFT:  {'7', 'J', '|'},
	},
	'J': {
		DIR_UP:    {'F', '7', '|'},
		DIR_RIGHT: {'L', 'F', '|'},
		DIR_DOWN:  {'F', '7', '-'},
		DIR_LEFT:  {'F', 'L', '-'},
	},
	'-': {
		DIR_UP:    {'L', 'J', '-'},
		DIR_RIGHT: {'7', 'J', '-'},
		DIR_DOWN:  {'7', 'F', '-'},
		DIR_LEFT:  {'F', 'L', '-'},
	},
	'|': {
		DIR_UP:    {'F', '7', '|'},
		DIR_RIGHT: {'L', 'F', '|'},
		DIR_DOWN:  {'L', 'J', '|'},
		DIR_LEFT:  {'J', '7', '|'},
	},
}

var traceMS = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func New() Day09 {
	return Day09{s1: 0, s2: 0, board: make([][]rune, 0)}
}

func (d *Day09) Title() string {
	return "Day 09 - Peaceful Parlor"
}

func (d *Day09) Setup() {
	// var lines = lib.ReadLines("data/09-test-data.txt")
	// var lines = lib.ReadLines("data/09-test-data2.txt")
	var lines = lib.ReadLines("data/09-data.txt")
	for _, line := range lines {
		if len(strings.TrimSpace(line)) > 0 {
			lineArr := make([]rune, 0)
			for _, r := range line {
				lineArr = append(lineArr, r)
			}
			d.board = append(d.board, lineArr)
		}
	}
	d.height = len(d.board)
	d.width = len(d.board[0])
	// fmt.Printf("%v\n", d.numbers)
}

// we need to check all damaged traces ('.'), and check which good traces would fit in.
// if it's a unique trace, it will be set, if more than one trace is possible, we let it open.
// loop until no more changes are made during a run.
func (d *Day09) SolveProblem1() {
	changesMade := true
	for changesMade {
		changesMade = false
		for y := 0; y < len(d.board); y++ {
			for x := 0; x < len(d.board[y]); x++ {
				actTile := d.board[y][x]
				if actTile != '.' {
					continue
				}
				possibleTrace := d.findUniqueTrace(x, y)
				if possibleTrace != '.' {
					d.board[y][x] = possibleTrace
					changesMade = true
				}
			}
		}
		// d.printBoard()
		// fmt.Println()
	}
	// d.printBoard()
	// fmt.Println()
	d.s1 = d.calcPrintTime()
}

// Solution 2 is based on solution 1 - we go from there.
// I assume that there is only one possible solution, where the whole grid can be filled with exactly one pattern of
// traces (pipes) - no multiple solutions possible. So under this assumption, I try the following:
//
// recursive fill-and-backtrack:
// starting from the top left corner of the board, I do the following:
//   - find the next open spot (.)
//   - find the possible traces
//   - set a trace, and check the NEXT board value by recursively to the same thing
//   - if no trace (pipe) is possible, or if the recursive call came back with false, unset the trace (back to "."),
//     try the next possible trace
//   - ... until the recursive call comes back true!
//
// I **HOPE** this is the right way...
//
// -- later --
// OK, my assumption WAS wrong: My backtracking algorithm works, BUT there ARE solutions that produce multiple closed pipes.....
// So I guess I have to implement a "detect a close loop" algorithm, too...
func (d *Day09) SolveProblem2() {
	res := d.recursiveBacktrackFill(0)
	fmt.Printf("Result: %b\n", res)
	d.printBoard()
	d.s2 = d.calcPrintTime()
}

func (d *Day09) Solution1() string {
	return fmt.Sprintf("%d", d.s1)
}

func (d *Day09) Solution2() string {
	return fmt.Sprintf("%d", d.s2)
}

func (d *Day09) printBoard() {
	for y := 0; y < len(d.board); y++ {
		for x := 0; x < len(d.board[y]); x++ {
			r := d.board[y][x]
			switch r {
			case 'F':
				r = '┌'
			case 'L':
				r = '└'
			case '7':
				r = '┐'
			case 'J':
				r = '┘'
			case '-':
				r = '─'
			case '|':
				r = '│'
			case '#':
				r = '▩'
			}

			fmt.Printf("%s", string(r))
		}
		fmt.Println()
	}
}

func (d *Day09) getTrace(x, y int) rune {
	if x < 0 || y < 0 || y >= len(d.board) || x >= len(d.board[y]) {
		return '#'
	}
	return d.board[y][x]
}

func (d *Day09) findUniqueTrace(x, y int) rune {
	possibleTraces := []rune{}
	for _, t := range traces {
		if d.checkNeighbourValidity(x, y, t) {
			possibleTraces = append(possibleTraces, t)
		}
	}
	// if only one trace is possible in this location, return it - all other configurations
	// are not possible / unique, we return a '.' to indicate that.
	if len(possibleTraces) == 1 {
		return possibleTraces[0]
	}
	return '.'
}

// checks if a given trace 'trace' can be set in pos (x,y) by checkint its neighbour tiles
func (d *Day09) checkNeighbourValidity(x, y int, trace rune) bool {
	for _, dir := range []rune{DIR_UP, DIR_RIGHT, DIR_DOWN, DIR_LEFT} {
		switch dir {
		case DIR_UP:
			// looking up:
			// the trace's opposite direction does NOT contain the actual trace in its possibilities: no-go
			neighbour := d.getTrace(x, y-1)
			if neighbour != '.' && !slices.Contains(traceNeighbours[neighbour][DIR_DOWN], trace) {
				return false
			}
		case DIR_DOWN:
			//looking down:
			// the trace's opposite direction does NOT contain the actual trace in its possibilities: no-go
			neighbour := d.getTrace(x, y+1)
			if neighbour != '.' && !slices.Contains(traceNeighbours[neighbour][DIR_UP], trace) {
				return false
			}
		case DIR_RIGHT:
			// looking right:
			// right is out of bounds, but actual trace leads to right, it's a no-go
			// the trace's opposite direction does NOT contain the actual trace in its possibilities: no-go
			neighbour := d.getTrace(x+1, y)
			if neighbour != '.' && !slices.Contains(traceNeighbours[neighbour][DIR_LEFT], trace) {
				return false
			}
		case DIR_LEFT:
			// looking left:
			// the trace's opposite direction does NOT contain the actual trace in its possibilities: no-go
			neighbour := d.getTrace(x-1, y)
			if neighbour != '.' && !slices.Contains(traceNeighbours[neighbour][DIR_RIGHT], trace) {
				return false
			}
		}
	}
	// all 4 directions pass, so ok for this trace
	return true
}

func (d *Day09) calcPrintTime() int {
	sum := 0
	for y := 0; y < len(d.board); y++ {
		for x := 0; x < len(d.board[y]); x++ {
			tileMS := traceMS[d.board[y][x]] * (y + 1000*x + 1)
			sum += tileMS
		}
	}
	return sum
}

func (d *Day09) recursiveBacktrackFill(pos int) bool {
	x := pos % d.width
	y := pos / d.width
	if y >= d.height {
		// we're done, and we return true to indicate "all good here"
		return true
	}

	orig := d.board[y][x]
	// if we're on a fixed tile aready, we skip ahead:
	if orig != '.' {
		return d.recursiveBacktrackFill(pos + 1)
	}

	// try all traces, process the ones that can be set in the actual position:
	for _, t := range traces {
		if d.checkNeighbourValidity(x, y, t) {
			d.board[y][x] = t
			// now, ask ahead, if this works down below:
			if d.recursiveBacktrackFill(pos + 1) {
				return true
			}
		}
	}
	d.board[y][x] = '.'
	return false
}
