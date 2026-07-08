# Shell in Go

This repository contains a modular Go implementation of a Unix-like shell.

The program supports interactive command execution, built-in shell commands, pipes, redirection, background jobs, history persistence, and basic command completion helpers.

## Features

- Interactive prompt with command parsing and raw terminal input
- Built-in commands:
	- `cd`
	- `pwd`
	- `echo`
	- `exit`
	- `type`
	- `history`
	- `jobs`
	- `declare`
	- `complete`
- External command execution through the system shell environment
- Command pipelines using `|`
- Output redirection with `>` and append redirection with `>>`
- Stderr redirection with `2>`
- Background execution with `&`
- Shell variables through `declare`
- History loading and saving through the `HISTFILE` environment variable

## Project Structure

- `app/shell.go` — Core Shell struct, initialization, and main event loop
- `app/execute.go` — Command execution, routing, and built-in command handlers
- `app/parser.go` — Input parsing, quote handling, redirection, and flag detection
- `app/terminal.go` — Raw terminal I/O, history navigation, and command completion
- `app/history.go` — History file persistence (read/write operations)
- `app/main.go` — Entry point
- `go.mod` — Module definition and dependencies

## Requirements

- Go 1.26 or newer
- A terminal that supports raw input mode

## Run Locally

Build and run the shell with:

```bash
go run app/*.go
```

## Usage Examples

```bash
$ pwd
$ echo hello world
$ cd /tmp
$ ls | grep txt
$ echo hi > output.txt
$ sleep 5 &
$ history
```

## Architecture

The shell follows a modular, layered architecture with clear separation of concerns:

```
Input → Parser → Executor → Output
         ↓
      History
```

**Core Components:**

- **Shell (shell.go):** Central orchestrator managing the event loop, job tracking, and initialization
- **Parser (parser.go):** Tokenizes and analyzes user input for quotes, redirections, pipes, and flags
- **Executor (execute.go):** Routes commands to built-in handlers or external processes; manages pipes and redirections
- **Terminal (terminal.go):** Handles raw terminal I/O, command history navigation, and tab completion
- **History (history.go):** Persists command history to disk via `HISTFILE` environment variable


## Notes

- History is read from `HISTFILE` on startup and written back on exit.

