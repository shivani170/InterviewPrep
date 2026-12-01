package main

import (
	"fmt"
	"time"
)

type message interface {
	getMessage() string
}

func sendMessage(msg message) {
	fmt.Println(msg.getMessage())
}

// don't touch below

type birthdayMessage struct {
	birthdayTime  time.Time
	recipientName string
}

func (bm birthdayMessage) getMessage() string {
	return fmt.Sprintf(`Hi "%s", Your birthday is on %s. Happy birthday`, bm.recipientName, bm.birthdayTime)
}

type sendingReport struct {
	reportName    string
	numberOfSends int
}

func (sr sendingReport) getMessage() string {
	return fmt.Sprintf(`Hi "%s" report id ready. You've sent %v people`, sr.reportName, sr.numberOfSends)
}

func test(m message) {
	sendMessage(m)
}

func main() {
	test(sendingReport{
		reportName:    "First Report",
		numberOfSends: 20,
	})
	test(birthdayMessage{
		recipientName: "Shivani Bhatt",
		birthdayTime:  time.Now(),
	})
}
