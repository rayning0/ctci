package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// https://www.hackerrank.com/challenges/ctci-making-anagrams

// Given two strings that may or not be of same length, find
// min # of character deletions needed to make both into anagrams.
// Any characters can be deleted from either string.

// Answer with maps:
// Counts use int (Go's idiomatic count type); only the return is
// int32 because HackerRank's required signature demands it.
func makeAnagram(a string, b string) int32 {
	var total int
	freqA := make(map[rune]int)
	freqB := make(map[rune]int)
	chars := make(map[rune]bool)

	for _, char := range a {
		freqA[char]++
		chars[char] = true
	}
	// r := rune('s'), string(r) => "s"

	for _, char := range b {
		freqB[char]++
		chars[char] = true
	}

	// Looping over a map, 1 variable = the KEY (here the rune itself).
	// Looping over a string, 1 variable = the byte index. Thus use "for _, char := range a" above,
	// but must use "for char := range chars" here.

	// Why not use `for _, char := range chars`?

	// Range over... 		     | 1 variable 						   | 2 variables
	// `string` / slice / array  | **index** (byte offset for strings) | index, value
	// `map` 				     | **key** 							   | key, value

	for char := range chars {
		if freqA[char] > freqB[char] {
			total += freqA[char] - freqB[char]
		} else {
			total += freqB[char] - freqA[char]
		}
	}

	return int32(total)
}

// Answer with arrays:
// func makeAnagram(a string, b string) int32 {
// 	var total int = 0
// 	var freqA [26]int
// 	var freqB [26]int
// 	chars := make(map[rune]bool)

// 	// r := rune('s'), string(r) => "s"

// 	for _, char := range a {
// 		i := charToIndex(char)
// 		freqA[i]++
// 		chars[char] = true
// 	}

// 	for _, char := range b {
// 		i := charToIndex(char)
// 		freqB[i]++
// 		chars[char] = true
// 	}

// 	for char := range chars {
// 		i := charToIndex(char)
// 		if freqA[i] > freqB[i] {
// 			total += freqA[i] - freqB[i]
// 		} else {
// 			total += freqB[i] - freqA[i]
// 		}
// 	}

// 	return int32(total)
// }

// 'a' = 0, 'b' = 1,...'z' = 25
// func charToIndex(char rune) int {
// 	return int(rune(char) - 97)
// }

func TestAnagram(t *testing.T) {
	tests := []struct {
		a        string
		b        string
		expected int32
	}{
		{"cde", "dcf", 2},
		{"cde", "abc", 4},
		{"mississippi", "assistant", 12},
	}
	for _, test := range tests {
		assert.Equal(t, test.expected, makeAnagram(test.a, test.b))
	}
}
