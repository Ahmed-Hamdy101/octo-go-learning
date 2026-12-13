package main

import "testing"

func TestSwapTwoCharacters(t *testing.T) {
	got, err := swapTwoCharacters("friend", 2, 3)
	if err != nil {
		t.Fatalf("swapTwoCharacters() returned an unexpected error: %v", err)
	}
	if got != "freind" {
		t.Fatalf("swapTwoCharacters() = %q, want %q", got, "freind")
	}
}

func TestSwapTwoCharactersSupportsUnicode(t *testing.T) {
	got, err := swapTwoCharacters("go编程", 1, 2)
	if err != nil {
		t.Fatalf("swapTwoCharacters() returned an unexpected error: %v", err)
	}
	if got != "g编o程" {
		t.Fatalf("swapTwoCharacters() = %q, want %q", got, "g编o程")
	}
}

func TestSwapTwoCharactersRejectsInvalidIndexes(t *testing.T) {
	invalidIndexes := []struct {
		first  int
		second int
	}{
		{-1, 1},
		{1, 10},
	}

	for _, indexes := range invalidIndexes {
		if _, err := swapTwoCharacters("friend", indexes.first, indexes.second); err == nil {
			t.Fatalf("swapTwoCharacters(%d, %d) returned no error", indexes.first, indexes.second)
		}
	}
}
