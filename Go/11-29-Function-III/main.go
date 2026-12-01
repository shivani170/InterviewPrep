package main

import (
	"errors"
	"fmt"
)

// Named return

func yearsUntilEvents(age int) (yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental int) {
	yearsUntilAdult = 18 - age
	if yearsUntilAdult < 0 {
		yearsUntilAdult = 0
	}

	yearsUntilDrinking = 21 - age
	if yearsUntilDrinking < 0 {
		yearsUntilDrinking = 0
	}

	yearsUntilCarRental = 25 - age
	if yearsUntilCarRental < 0 {
		yearsUntilCarRental = 0
	}
	return // Implicit return
	// return yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental // Explicit return

}

func test(age int) {
	fmt.Println("Age : ", age)
	yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental := yearsUntilEvents(age)
	fmt.Println("You are an adult in ", yearsUntilAdult, "years")
	fmt.Println("You can drink in ", yearsUntilDrinking, "years")
	fmt.Println("You can rent a car in ", yearsUntilCarRental, "years")
	fmt.Println("====================================")
}

// Early return
func divide(dividend, divisor int) (int, error) {
	if divisor == 0 {
		return 0, errors.New("Cant divide by zero")
	}

	return dividend / divisor, nil
}

func main() {
	test(4)
	test(10)
	test(27)
	result, errors := divide(32, 38)
	fmt.Println("This is the final output for divide", result, errors)

}
