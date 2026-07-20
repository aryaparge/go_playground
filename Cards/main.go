package main

/* NOTES:
/ string always lowercase
/ data types in Go: int, string, bool, float64
*/

import "fmt"

func main() {
	//var card string = "Ace of Spades"

	card := "Ace of Spades"

	fmt.Println(card)

	card = "Five of Diamonds"

	fmt.Println("New card :", card)

	fmt.Println("Function called, new card: ", newCard())
}

func newCard() string{
	return "Seven of Clubs"
}
