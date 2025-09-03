package main

import (
	"fmt"
	"strings"
)

func StringOperations() {
	sentence := "This is a string"

	fmt.Println("First character in byte: ", sentence[0])
	fmt.Printf("First character in bit: %b\n", sentence[0])
	fmt.Printf("First character in char: %c\n", sentence[0])
	fmt.Printf("Last character: %c\n", sentence[len(sentence)-1])
	fmt.Printf("Fist word: %s \n", sentence[0:4])
	fmt.Printf("Last word: %s \n", sentence[10:])
	fmt.Printf("Lower case: %s \n", strings.ToLower(sentence))
	fmt.Printf("Upper case: %s \n", strings.ToUpper(sentence))
}
