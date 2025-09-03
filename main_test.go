package main

import (
	"testing"
)

func resetGame() {
	P1_turn = true
	winner = ""
	count = 0
	initBoard()
}

func TestCheckLegitMove(t *testing.T) {
	resetGame()

	if !checkLegitMove("1", board) {
		t.Error("Expected move 1 to be valid")
	}

	// play move 1
	insertMove(1, &board)
	if checkLegitMove("1", board) {
		t.Error("Expected move 1 to be invalid after being played")
	}

	if checkLegitMove("10", board) {
		t.Error("Expected move 10 to be invalid (out of range)")
	}
	if checkLegitMove("a", board) {
		t.Error("Expected move 'a' to be invalid (non-numeric)")
	}
}

func TestInsertMove(t *testing.T) {
	resetGame()

	insertMove(1, &board)
	if board[0][0] != "X" {
		t.Errorf("Expected X at position (0,0), got %s", board[0][0])
	}

	P1_turn = false
	insertMove(2, &board)
	if board[0][1] != "O" {
		t.Errorf("Expected O at position (0,1), got %s", board[0][1])
	}
}

func TestCheckWinRow(t *testing.T) {
	resetGame()
	// simulate P1 winning first row
	board[0][0], board[0][1], board[0][2] = "X", "X", "X"
	checkWin(board)
	if winner != "P1" {
		t.Errorf("Expected P1 to win, got %s", winner)
	}
}

func TestCheckWinColumn(t *testing.T) {
	resetGame()
	// simulate P2 turn and winning first column
	P1_turn = false
	board[0][0], board[1][0], board[2][0] = "O", "O", "O"
	checkWin(board)
	if winner != "P2" {
		t.Errorf("Expected P2 to win, got %s", winner)
	}
}

func TestCheckWinDiagonal(t *testing.T) {
	resetGame()
	board[0][0], board[1][1], board[2][2] = "X", "X", "X"
	checkWin(board)
	if winner != "P1" {
		t.Errorf("Expected P1 to win diagonally, got %s", winner)
	}
}

func TestCheckDraw(t *testing.T) {
	resetGame()
	// Fill board with no winner
	board = [3][3]string{
		{"X", "O", "X"},
		{"X", "O", "O"},
		{"O", "X", "X"},
	}
	count = 9
	checkWin(board)
	if winner != "Draw" {
		t.Errorf("Expected Draw, got %s", winner)
	}
}

func TestBoardToString(t *testing.T) {
	resetGame()
	s := boardToString(board)
	expected := "[1 2 3]\n[4 5 6]\n[7 8 9]\n"
	if s != expected {
		t.Errorf("Unexpected board string.\nGot:\n%s\nExpected:\n%s", s, expected)
	}
}
