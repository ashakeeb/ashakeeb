# Push-Swap

A sorting algorithm project written in **Go**.

Push-Swap sorts a list of integers using two stacks (A and B) and a limited set of stack operations.

The project contains two programs:

- **push-swap:** Generates instructions to sort the integers.
- **checker:** Executes the instructions and verifies whether the stack is correctly sorted.

## Features

- Sorting integers in ascending order.
- Two-stack sorting system.
- Specialized sorting for small inputs.
- Binary Radix Sort for larger inputs.
- Input validation and duplicate detection.
- Checker to validate sorting instructions.
- Unit tests for stack operations.

## Stack Operations

The project implements 11 operations:

| Operation | Description |
|---|---|
| `sa` | Swap the first two elements of stack A. |
| `sb` | Swap the first two elements of stack B. |
| `ss` | Execute `sa` and `sb`. |
| `pa` | Push the top element of B to A. |
| `pb` | Push the top element of A to B. |
| `ra` | Rotate stack A upwards. |
| `rb` | Rotate stack B upwards. |
| `rr` | Execute `ra` and `rb`. |
| `rra` | Reverse rotate stack A. |
| `rrb` | Reverse rotate stack B. |
| `rrr` | Execute `rra` and `rrb`. |

## Sorting Algorithm

The project uses different sorting strategies depending on the number of integers:

- **2 numbers:** Simple swap when needed.
- **3 numbers:** Specialized three-element sorting.
- **4 numbers:** Small-stack sorting.
- **5 numbers:** Small-stack sorting.
- **More than 5 numbers:** Binary Radix Sort.

The Radix Sort implementation uses indexed values and binary representation to organize the numbers through stack operations.

## Project Structure

```text
push-swap/
├── checker/
│   └── main.go
├── operations/
│   └── operations.go
├── main.go
├── sort.go
├── validation.go
├── operations_test.go
├── go.mod
└── README.md
```

## Requirements

- Go 1.25.7 or compatible version.
- Standard Go packages only.

## Installation and Build

Clone the repository:

```bash
git clone <your-repository-url>
cd push-swap
```

Build the two programs:

```bash
go build -o push-swap .
go build -o checker ./checker
```

## Usage

### Push-Swap

Pass integers as arguments:

```bash
./push-swap "3 2 1"
```

The program generates instructions to sort the numbers.

### Checker

Pass the same integers to the checker:

```bash
./checker "3 2 1"
```

The checker reads instructions from standard input.

### Run Both Programs Together

```bash
ARG="4 67 3 87 23"

./push-swap "$ARG" | ./checker "$ARG"
```

Expected output:

```text
OK
```

The checker displays:

- `OK` if stack A is sorted and stack B is empty.
- `KO` otherwise.
- `Error` on standard error if the input or instructions are invalid.

## Testing

Run all unit tests:

```bash
go test ./...
```

Build all packages:

```bash
go build ./...
```

## Error Handling

The programs handle:

- Invalid integer arguments.
- Duplicate numbers.
- Invalid instructions.
- Incorrectly formatted instructions.

Errors are printed to standard error.

## Learning Objectives

This project helped develop practical knowledge of:

- Go programming.
- Stack data structures.
- Sorting algorithms.
- Binary representation.
- Algorithm implementation.
- Unit testing.
- Input validation.