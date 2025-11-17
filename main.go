package main

import (
	"fmt"
)

func getVowel(letter string) (consonant, vowel string, err error) {
	switch letter {
	case "a", "e", "i", "o", "u":
		return "", letter, nil

	default:
		return letter, "", nil
	}
}

func main() {

	var letter string
	fmt.Println("Enter the letter:")
	_, err := fmt.Scan(&letter)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, l := range letter {
		_, vowel, err := getVowel(string(l))
		if err != nil {
			fmt.Println(err)
			return
		}

		if vowel != "" {
			fmt.Println(string(l), "is a vowel")
		} else {
			fmt.Println(string(l), "is a consonant")
		}
	}
}
