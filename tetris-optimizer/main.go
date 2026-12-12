package main

import (
	"fmt"
	"os"
	"strings"
)

// Point stores the row and column coordinates of one occupied cell.
type Point struct {
	row int
	col int
}

// main reads the input file, validates the tetrominoes,
// and finds the smallest square arrangement.
func main() {

	// Check that exactly one command-line argument (the filename) is provided.
	if len(os.Args) != 2 {
		fmt.Println("ERROR")
		return
	}
	// Read the contents of the input file.
	data, err := os.ReadFile(os.Args[1])

	if err != nil {
		fmt.Println("error")
		return
	}
	// Convert the file data into a string and remove extra whitespace at the ends.
	content := strings.TrimSpace(string(data))

	// Separate the tetrominoes using blank lines.
	pieces := strings.Split(content, "\n\n")

	var allPieces [][]Point
	for _, piece := range pieces {
		var points []Point
		piece = strings.TrimSpace(piece)

		//Splitting tetrominoes into rows
		lines := strings.Split(piece, "\n")
		if len(lines) != 4 {
			fmt.Println("ERROR")
			return
		}
		// Check that every row has exactly four characters.
		for _, line := range lines {
			if len(line) != 4 {
				fmt.Println("ERROR")
				return
			}

			for _, char := range line {
				// Only '#' and '.' are allowed in the input.
				if char != '#' && char != '.' {
					fmt.Println("ERROR")
					return
				}
			}
		}
		// Track which cells have already been visited by flood fill.
		var visited [4][4]bool

		// Store the position of the first '#' found.
		// -1 means that no '#' has been found yet.
		startRow := -1
		startCol := -1

		// Scan the 4x4 grid to collect the coordinates of occupied cells.
		for row := 0; row < 4; row++ {
			for col := 0; col < 4; col++ {

				if lines[row][col] == '#' {
					// Save the coordinates of this occupied cell.
					points = append(points, Point{row: row, col: col})

				}
				// Remember the first occupied cell as the starting point for flood fill.
				if lines[row][col] == '#' && startRow == -1 {
					startRow = row
					startCol = col
				}
			}
		}
		// A valid tetromino must contain exactly four occupied cells.
		if len(points) != 4 {
			fmt.Println("ERROR")
			return
		}
		// Initialize the minimum row and column using the first occupied cell.
		minRow := points[0].row
		minCol := points[0].col

		// Find the smallest row and column values among all occupied cells.
		for _, point := range points {

			if point.row < minRow {
				minRow = point.row
			}
			if point.col < minCol {
				minCol = point.col
			}
		}
		// Normalize the tetromino by moving its occupied cells to the top-left origin.
		for i := range points {
			points[i].row -= minRow
			points[i].col -= minCol
		}
		// Add the normalized tetromino to the collection of valid pieces.
		allPieces = append(allPieces, points)

		// Use flood fill to check that all four occupied cells are connected.
		connected := floodFill(lines, startRow, startCol, &visited)

		// Reject the tetromino if its occupied cells are not all connected.
		if connected != 4 {
			fmt.Println("ERROR")
			return
		}
		// Count the '#' characters as an additional validation check.
		count := strings.Count(piece, "#")
		if count != 4 {
			fmt.Println("ERROR")
			return
		}
	}

	size := 1

	// Start with the smallest possible square size.
	// Each tetromino occupies four cells.
	for size*size < len(allPieces)*4 {
		size++
	}
	for { // Try to solve the puzzle, increasing the board size if necessary.
		board := createBoard(size)

		if solve(board, allPieces, 0, size) { // Try to arrange all tetrominoes on the current board.

			// Print each row of the completed board.
			for _, row := range board {
				fmt.Println(string(row))
			}
			break
		}
		// If no solution exists, increase the board size and try again.
		size++
	}
}

// floodFill counts connected occupied cells using recursive depth-first search.
func floodFill(lines []string, row int, col int, visited *[4][4]bool) int {

	// Stop if the position is outside the 4x4 grid.
	if row < 0 || row >= 4 || col < 0 || col >= 4 { //Checking grid boundaries
		return 0
	}
	// Stop if this cell has already been visited.
	if (*visited)[row][col] {
		return 0
	}
	// Stop if this cell is empty.
	if lines[row][col] != '#' {
		return 0
	}

	// Mark this occupied cell as visited and count it.
	(*visited)[row][col] = true
	count := 1

	// Check the four neighboring cells: down, up, left, and right.
	count += floodFill(lines, row+1, col, visited)
	count += floodFill(lines, row-1, col, visited)
	count += floodFill(lines, row, col-1, visited)
	count += floodFill(lines, row, col+1, visited)

	// Return the total number of connected occupied cells.
	return count

}

// canPlace checks whether a tetromino fits at a given position without going outside the board or overlapping another piece.
func canPlace(board [][]rune, points []Point, placementRow int, placementCol int) bool {

	// Check every occupied cell of the tetromino.
	for _, point := range points {

		// Calculate the cell's position on the board.
		boardRow := placementRow + point.row
		boardCol := placementCol + point.col

		if boardRow < 0 || boardRow >= len(board) ||
			boardCol < 0 || boardCol >= len(board) {
			return false
		}
		// Reject the placement if the cell is already occupied.
		if board[boardRow][boardCol] != '.' {
			return false
		}
	}
	return true
}

// createBoard creates an empty square board filled with dots.
func createBoard(size int) [][]rune {
	board := make([][]rune, size)

	// Allocate the columns for each row.
	for i := range board {
		// Allocate the rows of the board.
		board[i] = make([]rune, size)
	}
	// Initialize every cell as empty.
	for row := range board {
		for col := range board[row] {
			board[row][col] = '.'
		}
	}

	return board
}

// placePiece writes the tetromino's letter into its occupied board cells.
func placePiece(board [][]rune, points []Point, placementRow int, placementCol int, letter rune) {

	// Visit every occupied cell of the tetromino.
	for _, point := range points {

		// Calculate the corresponding position on the board.
		boardRow := placementRow + point.row
		boardCol := placementCol + point.col

		// Place the tetromino's letter in this cell.
		board[boardRow][boardCol] = letter

	}

}

// removePiece clears the tetromino's cells from the board.
func removePiece(board [][]rune, points []Point, placementRow int, placementCol int) {

	// Visit every occupied cell of the tetromino.
	for _, point := range points {
		// Calculate the corresponding position on the board.
		boardRow := placementRow + point.row
		boardCol := placementCol + point.col

		// Restore the cell to empty.
		board[boardRow][boardCol] = '.'

	}

}

// solve uses recursive backtracking to arrange all tetrominoes on the board.
func solve(board [][]rune, pieces [][]Point, index int, size int) bool {

	// If every tetromino has been placed, the puzzle is solved.
	if index == len(pieces) {
		return true
	}
	// Get the current tetromino and assign it a letter.
	piece := pieces[index]
	letter := rune('A' + index)

	// Try every possible position on the board.
	for row := 0; row < size; row++ {
		for col := 0; col < size; col++ {

			// Check whether the current tetromino can fit at this position.
			if canPlace(board, piece, row, col) {
				// Place the tetromino on the board.
				placePiece(board, piece, row, col, letter)

				// Recursively try to place the next tetromino.
				if solve(board, pieces, index+1, size) {
					return true
				}
				// Undo the placement if it does not lead to a solution.
				removePiece(board, piece, row, col)
			}

		}
	}
	// No valid placement was found for this tetromino.
	return false
}
