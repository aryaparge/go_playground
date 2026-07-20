package main

/* NOTES:
/  string always lowercase
/  data types in Go: int, string, bool, float64
/  Array: fixed length 
/  Slice: dynamic length
/  Unused variable doesnt let program compile
*/



import "fmt"

func main() {
	//var card string = "Ace of Spades"

	card := "Ace of Spades"

	fmt.Println(card)

	card = "Five of Diamonds"

	fmt.Println("New card :", card)

	fmt.Println("Function called, new card: ", newCard())

	cards := []string{"Ace of Diamonds", newCard(), "Six of Hearts"}

	fmt.Println("Cards slice:", cards)

	cards = append(cards, "Ace of Spades")

	fmt.Println("Updated cards slice:", cards)

	fmt.Println("Iterating over cards slice:")

	for i, card := range cards{
		fmt.Println(i, card)
	}
	//note the difference bw iterating over i, card and just card.

	// Traditional:
	// for i := 0; i < len(cards); i++{
	//	   fmt.Println(i, cards[i])
	// }

}

func newCard() string{
	return "Seven of Clubs"
}
