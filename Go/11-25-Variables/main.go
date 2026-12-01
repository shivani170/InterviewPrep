package main

import "fmt"

func main() {
	// CH 2 VARIABLES
	// 1. Short variable
	congrats := "happy birthday"
	fmt.Println(congrats)

	// 2. Type Inference
	penniesPerText := 2.0
	fmt.Printf("The type of penniesPerText is %T\n", penniesPerText)

	// 3. Same Line Declaration
	averageOpenRate, displayMessage := 0.23, "is the average open rate of your messages"
	fmt.Println(averageOpenRate, displayMessage)

	// 4. Type Size
	accountAgeInt := 2.6
	accountAge := int(accountAgeInt)
	fmt.Println("Your account has existed for", accountAge, "years")

	// 8. Constants
	const premiumPlanName = "Premium Plan"
	const basicPlanName = "Basic Plan Name"
	fmt.Println("plan:", premiumPlanName)
	fmt.Println("plan:", basicPlanName)

	// 9. Computed Constants
	const secondsInMinute = 60
	const minutesInHour = 60
	const secondsInHour = secondsInMinute * minutesInHour
	fmt.Println("number of seconds in an hout:", secondsInHour)

}
