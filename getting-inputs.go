package main

import "fmt"

func GettingInputs() string {
	var name string

	fmt.Println("What is your name?")
	fmt.Scanf("%s", &name)

	return name
}
