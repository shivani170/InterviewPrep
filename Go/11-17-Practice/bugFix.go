package main

import "fmt"

func main() {
	messageFromDoris := []string{
		"something",
		"should",
		"be",
		"written",
		"here",
	}

	numMessage := float64(len(messageFromDoris))

	costPerMessage := 0.02 + numMessage

	fmt.Println(costPerMessage)
	fmt.Printf("total\n", costPerMessage)
}
