package main

import (
	"Battle_Royale_Sim/contestants"
	"fmt"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	fmt.Println("Welcome to Hunger Games\nCreating Contestants...")

	var player1 contestants.Contestant
	player1.GenerateContestant()
	player1.Print()

	fmt.Println("\n")

	var player2 contestants.Contestant
	player2.GenerateContestant()
	player2.Print()

	fmt.Println("\n")

}
