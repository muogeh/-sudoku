# sudoku

🧩 Step 1: Import packages and declare variables
package main

import (
	"fmt"
	"os"
)

Explanation:

package main → tells Go this is a standalone program (it’ll produce an executable, not a library).

import → brings in other Go packages:

fmt is for printing (Println, Print, etc.)

os is for dealing with system things like command-line arguments and exiting the program.

🧠 Step 2: Representing the Sudoku board
var grid [9][9]int


This makes a 9×9 array of integers.

Each cell in grid can hold numbers 0 through 9.

0 means empty (a dot . in the input).

So, think of it as a table like this:

								
0	0	9	6	...	...	...		
...	...	...	...	...	...			
🧩 Step 3: Constraint tracking (for speed)
var rows [9][10]bool
var cols [9][10]bool
var boxes [9][10]bool


These three tables help us check if a number is already used:

rows[r][n] == true means digit n already appears in row r.

cols[c][n] == true means digit n already appears in column c.

boxes[b][n] == true means digit n already appears in 3×3 box b.

Why [10] instead of [9]?
Because digits are 1–9, and index 0 is just ignored — makes code easier.

Example:

rows[0][3] == true   // means number 3 exists in row 0

🧮 Step 4: Helper function — which 3×3 box is a cell in?
func getBox(r, c int) int {
	return (r/3)*3 + (c / 3)
}


Sudoku has 9 boxes:

0 1 2
3 4 5
6 7 8


This formula converts a (row, column) into the correct box index.

Example:

r	c	box
0	0	0
1	4	1
4	7	5
8	3	7
🔍 Step 5: Read the input from command-line arguments
func parseArgs() error {
	if len(os.Args) != 10 {
		return fmt.Errorf("expected 9 row arguments, got %d", len(os.Args)-1)
	}


os.Args is a list of command-line arguments.

os.Args[0] is the program name.

So we expect 9 more strings after it (the 9 Sudoku rows).

Example:

go run . ".96.4...1" "1...6...4" ...


That means:

os.Args[1] = ".96.4...1"
os.Args[2] = "1...6...4"
...
os.Args[9] = "..359...7"

Now, parse each row
for r := 0; r < 9; r++ {
	rowStr := os.Args[r+1]
	if len(rowStr) != 9 {
		return fmt.Errorf("row %d has length %d, expected 9", r+1, len(rowStr))
	}


Loops through each of the 9 arguments.

Makes sure each string (row) has exactly 9 characters.

Then, read each cell in the row
for c := 0; c < 9; c++ {
	ch := rowStr[c]
	if ch == '.' {
		grid[r][c] = 0
	} else if ch >= '1' && ch <= '9' {
		n := int(ch - '0')
		grid[r][c] = n


. means empty, so store 0.

Otherwise, it’s a digit '1' to '9'.
We convert the character to an integer ('3' - '0' → 3).

Next, check for duplicates
b := getBox(r, c)
if rows[r][n] || cols[c][n] || boxes[b][n] {
	return fmt.Errorf("invalid puzzle: duplicate %d at row %d col %d", n, r+1, c+1)
}
rows[r][n] = true
cols[c][n] = true
boxes[b][n] = true


This marks the number as "used" in:

its row

its column

its box

If any of those already contain n, it means the input Sudoku is invalid.

🕳 Step 6: Find the next empty cell
func findEmpty() (int, int, bool) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if grid[r][c] == 0 {
				return r, c, true
			}
		}
	}
	return -1, -1, false
}


Loops through the grid.

Returns the row and column of the first empty cell (0).

If none found → returns false (means puzzle is solved).

🧩 Step 7: The actual solver (Backtracking)
func solve() bool {
	r, c, found := findEmpty()
	if !found {
		return true // solved
	}


If there’s no empty cell, we’re done ✅.

Try numbers 1–9 in that cell
b := getBox(r, c)
for n := 1; n <= 9; n++ {
	if !rows[r][n] && !cols[c][n] && !boxes[b][n] {


This checks if placing n here is valid (not already used in that row/column/box).

If valid, try it and recurse deeper
grid[r][c] = n
rows[r][n] = true
cols[c][n] = true
boxes[b][n] = true

if solve() {
	return true
}


Place n.

Mark it as used.

Then call solve() again recursively to solve the rest of the board.

If that deeper call succeeds → we’re done!

If it doesn’t work, undo (backtrack)
grid[r][c] = 0
rows[r][n] = false
cols[c][n] = false
boxes[b][n] = false


This “cleans up” the trial and tries the next number.

If no number works, backtrack
return false


Go back to previous recursion level and try a different choice there.

🖨 Step 8: Printing the result
func printGrid() {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			fmt.Print(grid[r][c])
		}
		fmt.Println()
	}
}


Loops through rows and prints each number.

Each row printed on its own line.

🚀 Step 9: main() — the entry point
func main() {
	if err := parseArgs(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	if !solve() {
		fmt.Fprintln(os.Stderr, "No solution found")
		os.Exit(1)
	}

	printGrid()
}

What happens here:

Parse the arguments and fill the grid.

If there’s an error (like wrong input) → print it and exit.

Run the solver.

If solved, print the full grid.

🔄 Full flow summary

Read the 9 input strings → fill grid.

Track which numbers already appear in rows/cols/boxes.

Find first empty spot.

Try numbers 1–9 that are valid.

Place one and recurse.

If dead-end, backtrack.

Continue until solved.

Print the 9×9 solved board.

🧠 Why this works

This uses a classic recursive backtracking algorithm:

It explores possibilities one step at a time.

If something doesn’t fit, it undoes (backtracks).

It systematically searches for the correct combination that satisfies Sudoku rules.

It’s simple but powerful — and a great introduction to recursion, logic, and Go arrays.