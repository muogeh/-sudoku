package main

import (
	"fmt"
	"os"
)

var grid [9][9]int
var rows [9][10]bool
var cols [9][10]bool
var boxes [9][10]bool

func getBox(r, c int) int {
	return (r/3)*3 + (c / 3)
}

func parseArgs() error {
	if len(os.Args) != 10 {
		return fmt.Errorf("wrong number of arguments")
	}
	for r := 0; r < 9; r++ {
		rowStr := os.Args[r+1]
		if len(rowStr) != 9 {
			return fmt.Errorf("invalid row length")
		}
		for c := 0; c < 9; c++ {
			ch := rowStr[c]
			if ch == '.' {
				grid[r][c] = 0
			} else if ch >= '1' && ch <= '9' {
				n := int(ch - '0')
				b := getBox(r, c)
				if rows[r][n] || cols[c][n] || boxes[b][n] {
					return fmt.Errorf("duplicate found")
				}
				grid[r][c] = n
				rows[r][n] = true
				cols[c][n] = true
				boxes[b][n] = true
			} else {
				return fmt.Errorf("invalid character")
			}
		}
	}
	return nil
}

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

func solve() bool {
	r, c, found := findEmpty()
	if !found {
		return true
	}
	b := getBox(r, c)
	for n := 1; n <= 9; n++ {
		if !rows[r][n] && !cols[c][n] && !boxes[b][n] {
			grid[r][c] = n
			rows[r][n] = true
			cols[c][n] = true
			boxes[b][n] = true
			if solve() {
				return true
			}
			grid[r][c] = 0
			rows[r][n] = false
			cols[c][n] = false
			boxes[b][n] = false
		}
	}
	return false
}

func printGrid() {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			fmt.Print(grid[r][c])
		}
		fmt.Println()
	}
}

func main() {
	if err := parseArgs(); err != nil {
		fmt.Println("Error")
		return
	}
	if !solve() {
		fmt.Println("Error")
		return
	}
	printGrid()
}
