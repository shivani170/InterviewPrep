package main

import "fmt"

// Ignoring return values for multiple return values

func main() {
	firstName, _ := getNames()
	fmt.Println("My name is", firstName)
}

func getNames() (string, string) {
	return "Shivani", "Bhatt"
}
