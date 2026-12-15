# my-ls

A command-line implementation of the Linux `ls` command, written in Go.

## Overview

`my-ls` displays files and directories from a specified path. If no path is provided, it displays the contents of the current directory.

The project reproduces the basic behavior of the system `ls` command, including long-format output, hidden files, sorting, and recursive directory listing.

## Features

The following flags are supported:

| Flag | Description |
|---|---|
| `-l` | Display detailed file information. |
| `-R` | List directories recursively. |
| `-a` | Include hidden files and directories. |
| `-r` | Reverse the sorting order. |
| `-t` | Sort by modification time, newest first. |

Flags can be combined, for example:

```bash
./my-ls -la
./my-ls -lt
./my-ls -Ral
```

## Installation

Clone the repository and enter the project directory:

```bash
git clone <https://github.com/ashakeeb/ashakeeb>
cd my-ls
```

Build the program:

```bash
go build -o my-ls main.go
```

## Usage

List the current directory:

```bash
./my-ls
```

List a specific directory:

```bash
./my-ls /home/user/Documents
```

Display detailed information:

```bash
./my-ls -l
```

Include hidden files:

```bash
./my-ls -a
```

List directories recursively:

```bash
./my-ls -R
```

Sort by modification time:

```bash
./my-ls -t
```

Reverse the sorting order:

```bash
./my-ls -r
```

## Requirements

- Programming language: Go
- Follow the project's good programming practices.
- The `os/exec` package is prohibited.
- The `-l` output must match the system `ls` command.

## Allowed Packages

- `fmt`
- `os`
- `os/user`
- `strconv`
- `strings`
- `syscall`
- `time`
- `math/rand`
- `errors`
- `io/fs`

## Learning Objectives

This project provides practical experience with:

- Unix file systems.
- Command-line arguments and flags.
- Reading directory contents.
- File information and metadata.
- String manipulation.
- Go structures and functions.
- Sorting and recursion.

## Testing

Run the following command to check that the project builds:

```bash
go build -o my-ls main.go
```

Run Go tests:

```bash
go test ./...
```

## License

Created as an educational programming project.