package main

import "fmt"

func concat(s1, s2 string) string {
	return s1 + s2
}

func main() {
	fmt.Println(concat("Lane,", " happy birthday"))
	fmt.Println(concat("Elon", " hope that tesla thing will work out"))

	// f func(func(int, int), int) int

	// Passing variable in function

	sendSoFar := 430
	const sendsToAdd = 25
	sendSoFar = incrementSends(sendSoFar, sendsToAdd)  // 475
	fmt.Println("You have sent", sendSoFar, "message") // "You have sent 430 message"

}

func incrementSends(sendSoFar, sendsToAdd int) int {
	sendSoFar += sendsToAdd
	return sendSoFar
}
