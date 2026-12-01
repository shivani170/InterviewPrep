package main

import "fmt"

type user struct {
	name   string
	number int
}

type messageToSend struct {
	phoneNumber int
	message     string
	sender      user
	recipient   user
}

func test(m messageToSend) {
	fmt.Printf("Sending message: '%s' to: %v\n", m.message, m.phoneNumber)
	fmt.Println("=============================")
}

func canSendMessage(mToSend messageToSend) bool {
	if mToSend.sender.name == "" {
		return false
	}
	if mToSend.sender.number == 0 {
		return false
	}
	if mToSend.recipient.name == "" {
		return false
	}
	if mToSend.recipient.number == 0 {
		return false
	}
	return true
}
func main() {
	test(messageToSend{
		phoneNumber: 12344567890,
		message:     "Thanks for signing up",
	})
	msg := messageToSend{
		message:     "You have an appointment tomorrow",
		phoneNumber: 1234567890,
		sender: user{
			name:   "Jane",
			number: 1234567890,
		},
		recipient: user{
			name:   "Shivani",
			number: 8445005443,
		},
	}
	if canSendMessage(msg) {
		test(msg)
	} else {
		fmt.Println("Cannot send message: sender or recipient details are missing")
	}
}
