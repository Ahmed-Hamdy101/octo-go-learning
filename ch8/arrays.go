package main

import (
	"fmt"
)

func main() {
	animals := [5]string{"lion", "tiger", "wolf", "cow", "elephant"}
	numbers := [2]int{9999, 2112}

	fmt.Println("Animals:", animals)
	fmt.Println("Numbers:", numbers)
	fmt.Println("Animal count:", len(animals))

	word := "friend"
	swappedWord, err := swapTwoCharacters(word, 2, 3)
	if err != nil {
		fmt.Println("Swap failed:", err)
		return
	}

	fmt.Printf("%q with characters 2 and 3 swapped is %q\n", word, swappedWord)
}

// swapTwoCharacters swaps characters identified by rune positions.
// It returns an error when either position is outside the string.
func swapTwoCharacters(text string, firstIndex, secondIndex int) (string, error) {
	characters := []rune(text)

	if firstIndex < 0 || firstIndex >= len(characters) {
		return "", fmt.Errorf("character index %d is outside text length %d", firstIndex, len(characters))
	}
	if secondIndex < 0 || secondIndex >= len(characters) {
		return "", fmt.Errorf("character index %d is outside text length %d", secondIndex, len(characters))
	}

	characters[firstIndex], characters[secondIndex] = characters[secondIndex], characters[firstIndex]
	return string(characters), nil
}
