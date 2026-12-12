# Tetris Optimizer

A Go program that arranges tetrominoes into the smallest possible square.

The program reads tetrominoes from a text file, validates their shapes, and uses a backtracking algorithm to find the smallest square arrangement.

## Features

- Validates tetromino input.
- Checks that every tetromino contains exactly four occupied cells.
- Checks that all four cells are connected.
- Normalizes tetromino coordinates.
- Finds the smallest possible square arrangement.
- Prevents overlapping pieces.
- Handles invalid input and file errors.

## Requirements

- Go 1.25 or later.
- Go standard library only.

## Project Structure

```text
tetris-optimizer/
├── main.go
├── go.mod
├── sample.txt
└── README.md
```

## Input Format

Each tetromino is represented by a 4×4 grid.

- `#` represents an occupied cell.
- `.` represents an empty cell.
- A blank line separates tetrominoes.

Example:

```text
...#
...#
...#
...#

....
....
....
####
```

Each tetromino must contain exactly four connected `#` cells.

## How to Run

Open the project directory:

```bash
cd ~/Documents/Reboot01/tetris-optimizer
```

Run the program:

```bash
go run . sample.txt
```

The program expects exactly one command-line argument: the input filename.

## How It Works

The program follows several steps:

1. **Read Input:** Reads the tetrominoes from the provided file.
2. **Validate:** Checks dimensions, characters, occupied cells, and connectivity.
3. **Collect Coordinates:** Stores the positions of occupied cells using a `Point` structure.
4. **Normalize:** Moves each tetromino's coordinates to its top-left occupied position.
5. **Create Board:** Creates a square board with enough initial space.
6. **Find Arrangement:** Uses recursion and backtracking to try different positions.
7. **Find Minimum Size:** Increases the board size until all tetrominoes fit.

## Algorithm

The project uses:

- **Flood Fill:** To check whether all four occupied cells are connected.
- **Coordinate Normalization:** To remove unnecessary empty rows and columns around a tetromino.
- **Backtracking:** To try placements, undo unsuccessful placements, and search for another arrangement.

## Output

Each tetromino is represented by a different uppercase letter:

- A represents the first tetromino.
- B represents the second tetromino.
- C represents the third tetromino.
- And so on.

Example:

```text
ABBBB.
ACCCEE
AFFCEE
A.FFGG
HHHDDG
.HDD.G
```

## Learning Objectives

This project provides practical experience with:

- Go functions and structures.
- Arrays and slices.
- File handling.
- Input validation.
- Recursion.
- Flood Fill algorithms.
- Backtracking.
- Two-dimensional grids.
