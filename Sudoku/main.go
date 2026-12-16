package main

import (
	"fmt"
	"os"
)

const size = 9

var board [][]int

func main() {
	// Step 1: Validate number of command line arguments
	// We need exactly 9 rows for a 9x9 Sudoku
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	// Step 2: Read and parse the 9 input strings into a 2D board
	board = parseBoard(os.Args[1:])

	// Step 3: Check if the given numbers (clues) are valid (no conflicts)
	if !isValidInitial() {
		fmt.Println("Error")
		return
	}

	// Step 4: Try to solve the Sudoku
	if solveSudoku() {
		printSolvedBoard()
	} else {
		fmt.Println("Error")
	}
}

// =============================================
// parseBoard: Converts 9 strings into a 9x9 integer grid
// '.' becomes 0 (empty cell)
// Digits '1'-'9' become their integer values
// =============================================
func parseBoard(args []string) [][]int {
	board := make([][]int, size)
	for i := range board {
		board[i] = make([]int, size)
		row := args[i]

		// Validate each row has exactly 9 characters
		if len(row) != 9 {
			fmt.Println("Error")
			os.Exit(1)
		}

		for j, char := range row {
			if char == '.' {
				board[i][j] = 0 // empty cell
			} else if char >= '1' && char <= '9' {
				board[i][j] = int(char - '0')
			} else {
				fmt.Println("Error")
				os.Exit(1)
			}
		}
	}
	return board
}

// =============================================
// isValidInitial: Checks if the pre-filled numbers
// already have any conflicts (same number in row, column, or box)
// =============================================
func isValidInitial() bool {
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			if board[i][j] != 0 {
				num := board[i][j]
				board[i][j] = 0 // temporarily remove to test
				if !isValid(board, i, j, num) {
					board[i][j] = num // restore
					return false
				}
				board[i][j] = num // restore
			}
		}
	}
	return true
}

// =============================================
// solveSudoku: Main backtracking function
// Tries to fill empty cells (0s) with valid numbers
// Returns true if solution is found, false otherwise
// =============================================
func solveSudoku() bool {
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			// Found an empty cell
			if board[i][j] == 0 {
				// Try numbers 1 to 9
				for num := 1; num <= 9; num++ {
					if isValid(board, i, j, num) {
						board[i][j] = num // place number

						// Recursively try to solve the rest
						if solveSudoku() {
							return true
						}

						board[i][j] = 0 // backtrack (undo)
					}
				}
				return false // No valid number worked → backtrack
			}
		}
	}
	return true // All cells filled → solved successfully
}

// =============================================
// isValid: Checks if placing 'num' at (row, col) is safe
// Checks row, column, and 3x3 box
// =============================================
func isValid(board [][]int, row, col, num int) bool {
	for i := 0; i < size; i++ {
		// Check row and column
		if board[row][i] == num || board[i][col] == num {
			return false
		}
		// Check 3x3 box using clever indexing
		if board[3*(row/3)+i/3][3*(col/3)+i%3] == num {
			return false
		}
	}
	return true
}

// =============================================
// printSolvedBoard: Prints the solved grid in the required format
// One space between numbers, newline at end of each row
// =============================================
func printSolvedBoard() {
	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			fmt.Print(board[i][j])
			if j < 8 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
	fmt.Println() // Extra empty line at the end
}