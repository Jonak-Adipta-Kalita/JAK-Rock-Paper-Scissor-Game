package main

import (
	"fmt"
	"math/rand"
)

func main() {
	moves := []string {"rock", "paper", "scissor"}
	var player_name, player_move, comp_move, winner string

	fmt.Print("What is your Name: ")
	fmt.Scan(&player_name)

	fmt.Printf("\nChoose a Move %s: ", moves)
	fmt.Scan(&player_move)

	if (player_move != "rock") && (player_move != "paper") && (player_move != "scissor") {
		fmt.Println("\nMove must be \"rock\", \"paper\" or \"scissor\"")
		return
	}

    comp_move = moves[rand.Intn(len(moves))]

	fmt.Printf("\n%s's Move: %s\nCPU's Move: %s\n\n", player_name ,player_move, comp_move)

	if (player_move == "rock") {
		if (comp_move == "rock") {
			winner = "No One"
		} else if (comp_move == "paper") {
			winner = "CPU"
		} else if (comp_move == "scissor") {
			winner = player_name
		}
	} else if (player_move == "paper") {
		if (comp_move == "paper") {
			winner = "No One"
		} else if (comp_move == "scissor") {
			winner = "CPU"
		} else if (comp_move == "rock") {
			winner = player_name
		}
	} else if (player_move == "scissor") {
		if (comp_move == "scissor") {
			winner = "No One"
		} else if (comp_move == "rock") {
			winner = "CPU"
		} else if (comp_move == "paper") {
			winner = player_name
		}
	}

	fmt.Printf("Winner: %s", winner)
}
