package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {

	for {

		fmt.Println("Welcome to Word Counter!")
		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Enter a Sentence: ")
		sentence, _ := reader.ReadString('\n')

		fmt.Println("You entred:", sentence)

		words := strings.Fields(sentence)
		wordCount := len(words)

		fmt.Println("Total Words", wordCount)

		wordFrequency := make(map[string]int)

		for _, word := range words {
			wordFrequency[word]++
		}

		fmt.Println("Word Frequency:")
		for word, count := range wordFrequency {
			fmt.Println(word, ":", count)
		}

		charsWithSpace := len(sentence)

		charsWithoutSpace := 0
		for _, ch := range sentence {
			if ch != ' ' && ch != '\n' {
				charsWithoutSpace++
			}
		}

		fmt.Println("Characters (with spaces):", charsWithSpace)
		fmt.Println("Characters (without spaces):", charsWithoutSpace)

		var choice string
		fmt.Print("Do you want to analyze another sentence? (yes/no): ")
		fmt.Scanln(&choice)

		if strings.ToLower(choice) == "no" {
			fmt.Println("Goodbye!")
			break
		}

		fmt.Println("--------------------------------")

	}

}
