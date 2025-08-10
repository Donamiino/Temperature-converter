/*package main

import (
	"fmt"
	"math/rand"
	"time"
)

const rounds = 5

func main() {
	// create computer random choice
	// computer variable that selects the random choice

	// variables tthat takes my choice
	// conditionsals that compare my choice and computers choice
	// adding the score to who won each round

	//var comp_choiceno []int = []int{1, 2, 3}
	for i := 0; i <= rounds; i++ {
		rand.Seed(time.Now().UnixNano()) // helps to generate random generator

		randomNumber := rand.Intn(3)
		var comp_choice string = ""
		//randomcomp_no = randomNumber[randomNumber]

		if randomNumber == 0 {
			comp_choice = "Rock"
		} else if randomNumber == 1 {
			comp_choice = "Paper"
		} else if randomNumber == 2 {
			comp_choice = "Scissors"
		}

		var player_choice string
		fmt.Println("Please enter your choice(Rock, Paper, Scissors): ")
		fmt.Scan(&player_choice)

		switch {
		case comp_choice == player_choice:
			fmt.Println(" It's a Draw")

		case (comp_choice == "Rock" && player_choice == "Scissors") ||
			(comp_choice == "Scissors" && player_choice == "Paper") ||
			(comp_choice == "Paper" && player_choice == "Rock"):
			fmt.Printf("Computer chose %v\n", comp_choice)
			fmt.Println("Computer wins")
		default:
			fmt.Printf("Computer chose %v\n", comp_choice)
			fmt.Println("You win")

		}
	}
	fmt.Println("Game Over")
}
*/