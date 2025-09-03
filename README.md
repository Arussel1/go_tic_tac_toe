# Tic Tac Toe CLI (Go)

Simple Go CLI Tic Tac Toe pet project made to practice Golang.

## Description

A command-line Tic Tac Toe game written in Go. Two players can play locally, taking turns placing X and O on a 3x3 grid. The game detects wins, draws, and invalid moves.

## Features

* Two-player local gameplay
* Input validation
* Win/draw detection
* Clear board display
* Unit tests for game logic

## Prerequisites

* Go 1.18+ installed
* Terminal / Command Prompt

## How to Run

### 1. Clone the repository

```
git clone https://github.com/yourusername/go_tic_tac_toe.git
cd go_tic_tac_toe
```

### 2. Initialize Go modules

```
go mod tidy
```

### 3. Run the CLI

If your game logic is in `main.go`:

```
go run main.go
```

Or, if using `cmd/cli/main.go`:

```
go run ./cmd/cli
```

### 4. Play the game

* Press `s` and Enter to start.
* Players take turns entering the number of the cell (1–9) to place X or O.
* The board updates after each move.
* The game ends when a player wins or it’s a draw.

### 5. Run tests

```
go test ./... -v
```

## License

MIT License
