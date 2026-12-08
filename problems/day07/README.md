# Day 07 - Linear Equation explanation from Claude

I checked your code and your input with a small Python script in the scratchpad. I did not change your code.

## Why your loop never ends

- Your idea of turning each formula around is correct. The problem is that it only works one equation at a time. A formula only gives a value when all of its other variables are already known.
- I tried this propagation on your input. It stops with **306 locations known and 606 unknown**, and X is still unknown. After that, no formula can give a new value, so your `for xValue == nil` loop runs forever.
- The missing values are tied together in cycles. No single formula has only one unknown, so you can only get them by solving several equations at the same time. A small example:
  ```
  A is between B and C      (C is known)
  B is +4,+2 from A
  ```
  Each formula has 2 unknowns (A and B), so propagation does nothing. But if you put the second formula into the first, you get `A = (A + d + C)/2`, so `A = C + d`. That gives one answer.

## What works: solve a linear system

- Each instruction is a linear equation, and you can solve x and y separately:
  - `A is at x,y` → `A = x`
  - `A is dx,dy from B` → `A - B = dx`
  - `A is between B and C` → `2A - B - C = 0`
- Collect only the equations in the connected group that contains X. In your input this is 760 locations and 661 equations.
- Run Gaussian elimination with exact numbers (`math/big.Rat` in Go, or plain `int` if you scale the rows). Use sparse rows, for example `map[string]Rat` per equation, because there are many variables.
- The whole system has fewer equations than variables, so many locations stay unknown. That is not a problem: you only need the row for X to reduce to `X = value`.
- There are no conflicts: propagation found no contradictions and elimination found no inconsistent rows.

## Result (to check your Go version)

- With this method, X is at **19344,15159**, and the solution is the same for x and y. The same script also gives SHOVEL = 14500,16325, which matches your part 1 answer.

## Also in your code

- In `SolveProblem2`, add a check that ends the loop with an error when a full pass gives no new value. Then a stuck system shows an error and does not hang.



> Each instruction is a linear equation, and you can solve x and y separately:

What do you mean by that - what is x, what is y? it's more confusing since x,y are also coordinates. please elaborate.


Yes, the word was not clear. Here, **x** and **y** are the two coordinate components of a location. Also, my earlier formulas were too short: `A = x` means `A.x = x-value`.

## Two unknowns for each location

- Each location has two unknown numbers:
  - `A.x` is the first coordinate of A
  - `A.y` is the second coordinate of A
- Each instruction gives one equation for the `.x` parts and one equation for the `.y` parts:

| Instruction | Equation for `.x` | Equation for `.y` |
|---|---|---|
| `A is at 123,456` | `A.x = 123` | `A.y = 456` |
| `A is -2,+8 from B` | `A.x - B.x = -2` | `A.y - B.y = 8` |
| `A is between B and C` | `2·A.x - B.x - C.x = 0` | `2·A.y - B.y - C.y = 0` |

## Why "separately"

- An `.x` equation only contains `.x` values. An `.y` equation only contains `.y` values. No instruction mixes them.
- So you get **two independent linear systems**:
  - System 1: all `.x` equations, with unknowns `A.x, B.x, C.x, …`
  - System 2: all `.y` equations, with unknowns `A.y, B.y, C.y, …`
- The left side (the coefficients 1, -1, 2) is the same in both systems. Only the right side (the numbers from `is at` and `from`) is different.
- Thus you can:
  - run the same Gaussian elimination two times, once with the x numbers and once with the y numbers, **or**
  - run it one time and keep two right-side values in each row (an x value and a y value). This is the same as doing row operations on your `lib.Coord` values.

## Example (from the puzzle text)

```
A is at 10606,13707        → A.x = 10606              A.y = 13707
B is +17,-161 from A       → B.x - A.x = 17           B.y - A.y = -161
E is at 10379,13888        → E.x = 10379              E.y = 13888
D is between E and B       → 2·D.x - E.x - B.x = 0    2·D.y - E.y - B.y = 0
```

- If you solve the `.x` column, you get `D.x = 10501`.
- If you solve the `.y` column, you get `D.y = 13717`.
- Together: D is at `10501,13717`.

## Note on the name "X"

- The puzzle location named `X` is a different thing from the `.x` coordinate. In the result, `X.x = 19344` and `X.y = 15159`.
- In my earlier text, "the solution is the same for x and y" meant this: both systems give a single value for location X.
