package main

import "fmt"

func main() {
	//var card string = "Ace of Spades"

	card := "Ace of Spades"
	fmt.Println(card)

	card = "Five of Diamonds"
	fmt.Println("New card :", card)
	fmt.Println("Function called, new card: ", newCard())

	cards := newDeck()
	fmt.Println("Iterating over cards slice:")
	cards.print()

	hand, remainingDeck := deal(cards, 5)

	fmt.Println("\nHand of cards:")
	hand.print()

	fmt.Println("\nRemaining deck:")
	remainingDeck.print()

}

func newCard() string {
	return "Seven of Clubs"
}
