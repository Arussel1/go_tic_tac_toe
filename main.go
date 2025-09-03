package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
	"strconv"
)

var board [3][3]string 
var P1_turn bool = true
var winner string = ""
var count int = 0;

func checkLegitMove (move string, board [3][3]string) bool {
	integer , err := strconv.Atoi(move)
	if (err != nil || integer > 9 || integer < 1)  { return false }
	integer--;
	row, column := integer / 3, integer % 3;
	if board[row][column] != "" { return false }
	return true
}

func insertMove( move int, board *[3][3]string) {
	move--;
	row, column := move / 3, move % 3;
	if (P1_turn) {
		board[row][column] = "X"
	}else {board[row][column] = "O"}
}

func checkWin (board [3][3]string){
	for i := 0; i < 3; i++ {
		if ((board[i][0] == board[i][1] && board[i][1] == board[i][2]) || (board[0][i] == board[1][i] && board[0][i] == board[2][i])){
			winner = "P1" if P1_turn else "P2"
		}
	}
	if ((board[0][2] == board[1][1] && board[0][2] == board[2][0]) || (board[0][0] == board[1][1] && board[0][0] == board[2][2])){
		winner = "P1" if P1_turn else "P2"
	}
	else if (count == 9 && winner == "") { winner = "Draw"}
}

func boardToString (board [3][3]string) (res string) {

	for i := 0; i < 3; i++ {
		res += "["
		for  j := 0; j < 3; j++ {
			res += board[i][j] + ","
		}
		res += "]\n"
	}
	return res
}
func main(){
	fmt.Println("Welcome to Tic Tac Toe written in Go")
	fmt.Println("Start the game by pressing s then Enter ...")
	reader := bufio.NewReader(os.Stdin)
	for { 
		fmt.Println("Press s then Enter to start the game. Nothing here, really nothing here")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if input == "s" {
			fmt.Println("Welcome, the board is layout as follow\n [\"1\", \"2\", \"3\"]\n [\"4\", \"5\", \"6\"]\n [\"7\", \"8\", \"9\"]")
			fmt.Println("We have two Player, P1 and P2, with P1 starts first with X, then P2 with O")
			fmt.Println("To play, please press the chosen on the board, then press Enter ...")
			fmt.Println("Game will alternate between P1 and P2. Good luck, and have a lot of fun. Bye....")
			break;
			}
		}
	for {
		fmt.Println(boardToString(board))
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if (checkLegitMove(input, board)) { 
			move, _ := strconv.Atoi(input)
			insertMove(move, &board) 
		}else { 
			fmt.Println("The move is ineligible, please enter again")
		}
	}

}