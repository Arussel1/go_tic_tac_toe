package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var board [3][3]string
var P1_turn bool = true
var winner string = ""
var count int = 0

func initBoard() {
	num := 1
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			board[i][j] = strconv.Itoa(num)
			num++
		}
	}
}

func checkLegitMove(move string, board [3][3]string) bool {
	integer, err := strconv.Atoi(move)
	if err != nil || integer > 9 || integer < 1 {
		return false
	}
	integer--
	row, column := integer/3, integer%3
	if board[row][column] == "X" || board[row][column] == "O" {
		return false
	}
	return true
}

func insertMove(move int, board *[3][3]string) {
	move--
	row, column := move/3, move%3
	if P1_turn {
		board[row][column] = "X"
	} else {
		board[row][column] = "O"
	}
}

func checkWin(board [3][3]string) {
	// rows & columns
	for i := 0; i < 3; i++ {
		if board[i][0] == board[i][1] && board[i][1] == board[i][2] {
			if P1_turn {
				winner = "P1"
			} else {
				winner = "P2"
			}
			return
		}
		if board[0][i] == board[1][i] && board[1][i] == board[2][i] {
			if P1_turn {
				winner = "P1"
			} else {
				winner = "P2"
			}
			return
		}
	}
	//diagonals
	if (board[0][0] == board[1][1] && board[1][1] == board[2][2]) ||
		(board[0][2] == board[1][1] && board[1][1] == board[2][0]) {
		if P1_turn {
			winner = "P1"
		} else {
			winner = "P2"
		}
		return
	}

	if count == 9 {
		winner = "Draw"
	}
}

func boardToString(board [3][3]string) (res string) {
	for i := 0; i < 3; i++ {
		res += "["
		for j := 0; j < 3; j++ {
			res += board[i][j]
			if j < 2 {
				res += " "
			}
		}
		res += "]\n"
	}
	return res
}

func main() {
	fmt.Println("Welcome to Tic Tac Toe written in Go")
	fmt.Println("Start the game by pressing s then Enter ...")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Press s then Enter to start the game.")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if input == "s" {
			initBoard()
			fmt.Println("Welcome, the board is laid out as follows:")
			fmt.Println(boardToString(board))
			fmt.Println("We have two players, P1 (X) and P2 (O). P1 starts first.")
			fmt.Println("To play, enter the number of the cell you want to mark.")
			break
		}
	}

	for {
		fmt.Println(boardToString(board))
		if P1_turn {
			fmt.Print("P1 (X), enter your move: ")
		} else {
			fmt.Print("P2 (O), enter your move: ")
		}

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if checkLegitMove(input, board) {
			move, _ := strconv.Atoi(input)
			insertMove(move, &board)
			count++
			checkWin(board)

			if winner != "" {
				fmt.Println(boardToString(board))
				fmt.Println("Game Over! Winner:", winner)
				break
			}

			P1_turn = !P1_turn 
		} else {
			fmt.Println("Invalid move, please try again.")
		}
	}
}
