package day11

import (
	"fmt"
	"regexp"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type Day11 struct {
	s1                  int
	s2                  int
	instructions        []Instruction
	reverseInstructions []Instruction
}

func New() Day11 {
	return Day11{s1: 0, s2: 0, instructions: make([]Instruction, 0), reverseInstructions: make([]Instruction, 0)}
}

func (d *Day11) Title() string {
	return "Day 11 - Sprawling Warehouse"
}

func (d *Day11) Setup() {
	var lines = lib.ReadLines("data/11-test-data.txt")
	// var lines = lib.ReadLines("data/11-data.txt")

	addMatcher := regexp.MustCompile(`acc = acc \+ ([-\d]+)( if acc ([<>]) ([-\d]+))?`)
	minusMatcher := regexp.MustCompile(`acc = ([-\d]+) - acc( if acc ([<>]) ([-\d]+))?`)

	for _, line := range lines {
		if len(strings.TrimSpace(line)) == 0 {
			continue
		}
		if m := addMatcher.FindStringSubmatch(line); m != nil {
			var c Condition = nil
			if len(m[3]) > 0 {
				cmp := m[3]
				nr := lib.StrToInt(m[4])
				switch cmp {
				case "<":
					c = func(acc int) bool {
						return acc < nr
					}
				case ">":
					c = func(acc int) bool {
						return acc > nr
					}
				}
			}
			i := AccPlus{
				nr:        lib.StrToInt(m[1]),
				condition: c,
			}
			iRev := AccPlusReverse{
				nr:        lib.StrToInt(m[1]),
				condition: c,
			}
			d.instructions = append(d.instructions, i)
			d.reverseInstructions = append(d.reverseInstructions, iRev)
		} else if m := minusMatcher.FindStringSubmatch(line); m != nil {
			var c Condition = nil
			if len(m[3]) > 0 {
				cmp := m[3]
				nr := lib.StrToInt(m[4])
				switch cmp {
				case "<":
					c = func(acc int) bool {
						return acc < nr
					}
				case ">":
					c = func(acc int) bool {
						return acc > nr
					}
				}
			}
			i := MinusAcc{
				nr:        lib.StrToInt(m[1]),
				condition: c,
			}
			d.instructions = append(d.instructions, i)
			iRev := MinusAccReverse{
				nr:        lib.StrToInt(m[1]),
				condition: c,
			}
			d.reverseInstructions = append(d.reverseInstructions, iRev)
		}
	}
	// for _, i := range d.instructions {
	// 	fmt.Printf("%#v\n", i)
	// }
}

func (d *Day11) SolveProblem1() {
	acc := 2026
	for _, i := range d.instructions {
		acc = i.calc(acc)
	}
	d.s1 = acc
}

// we process the list from behind, using the reversed formulas.
// each instruction with a condition can yield 2 solutions: the input itself (if skipped), and the reverse
// calculated value. So our array of possible accs grow with each processed instruction
func (d *Day11) SolveProblem2() {
	accs := map[int]struct{}{2026: struct{}{}}
	fmt.Printf("%#v\n", accs)
	for idx := len(d.reverseInstructions) - 1; idx >= 0; idx-- {
		instr := d.reverseInstructions[idx]
		res := map[int]struct{}{}
		for acc, _ := range accs {
			r := instr.calc(acc)
			if instr.hasCondition() {
				cInstr := instr.(ConditionExecutor)
				if cInstr.executeCondition(r) {
					res[r] = struct{}{}
				}
				if !cInstr.executeCondition(acc) {
					res[acc] = struct{}{}
				}
			} else {
				res[r] = struct{}{}
			}
		}
		accs = res
		fmt.Printf("%d\n", len(accs))
	}
	// fmt.Printf("%#v\n", accs)

	d.s2 = len(accs)
}

func (d *Day11) Solution1() string {
	return fmt.Sprintf("%d", d.s1)
}

func (d *Day11) Solution2() string {
	return fmt.Sprintf("%d", d.s2)
}

type Instruction interface {
	calc(acc int) int
	hasCondition() bool
}

type ConditionExecutor interface {
	executeCondition(acc int) bool
}

type Condition func(acc int) bool

type AccPlus struct {
	nr        int
	condition Condition
}

func (a AccPlus) calc(acc int) int {
	if a.condition != nil {
		if !a.condition(acc) {
			return acc
		}
	}
	return acc + a.nr
}

func (a AccPlus) hasCondition() bool {
	return a.condition != nil
}

type MinusAcc struct {
	nr        int
	condition Condition
}

func (a MinusAcc) calc(acc int) int {
	if a.condition != nil {
		if !a.condition(acc) {
			return acc
		}
	}
	return a.nr - acc
}
func (a MinusAcc) hasCondition() bool {
	return a.condition != nil
}

type AccPlusReverse struct {
	nr        int
	condition Condition
}

// reverse function of AccPlus
func (a AccPlusReverse) calc(res int) int {
	// res = acc + a.nr
	// now reversed:
	// acc = res - a.nr
	acc := res - a.nr
	return acc
}
func (a AccPlusReverse) hasCondition() bool {
	return a.condition != nil
}
func (a AccPlusReverse) executeCondition(acc int) bool {
	if a.condition != nil {
		return a.condition(acc)
	}
	panic("No condition")
}

type MinusAccReverse struct {
	nr        int
	condition Condition
}

func (a MinusAccReverse) calc(res int) int {
	// res = a.nr - acc
	// now reversed:
	// acc = a.nr - res
	acc := -1 * (res - a.nr)
	return acc
}
func (a MinusAccReverse) hasCondition() bool {
	return a.condition != nil
}
func (a MinusAccReverse) executeCondition(acc int) bool {
	if a.condition != nil {
		return a.condition(acc)
	}
	panic("No condition")
}
