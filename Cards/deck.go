package main

import "fmt"

//Create a new type of Deck -> a Slice of strings.

type deck []string

func newDeck() deck {
	//does not need a reciver, as its purpose is to create a new deck.

	cards := deck{}

	cardSuites := []string{"Diamonds", "Hearts", "Spades", "Clubs"}
	cardValues := []string{"Ace", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Jack", "Queen", "King"}

	for _, suite := range cardSuites {
		for _, value := range cardValues {
			cards = append(cards, value + " of " + suite)
		}
	}

	return cards
}

func deal(d deck, handsize int) (deck , deck){
	return d[: handsize] , d[handsize:]
}

func (d deck) print() {
	for i, card := range d {
		fmt.Println(i, card)
	}
}