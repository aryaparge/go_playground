package main

import "fmt"

func main() {
	//var card string = "Ace of Spades"

	card := "Ace of Spades"

	fmt.Println(card)

	card = "Five of Diamonds"

	fmt.Println("New card :", card)

	fmt.Println("Function called, new card: ", newCard())

	cards := deck{"Ace of Diamonds", newCard(), "Six of Hearts"}

	fmt.Println("Cards slice:", cards)

	cards = append(cards, "Ace of Spades")

	fmt.Println("Updated cards slice:", cards)

	fmt.Println("Iterating over cards slice:")

	cards.print()

}

func newCard() string{
	return "Seven of Clubs"
}
