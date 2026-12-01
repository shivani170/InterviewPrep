package main

import "fmt"

type employee interface {
	getName() string
	getSalary() int
}
type fullTime struct {
	name   string
	salary int
}

type contractor struct {
	name         string
	hourlyPay    int
	hoursPerYear int
}

func (c contractor) getSalary() int {
	return c.hourlyPay * c.hoursPerYear
}

func (c contractor) getName() string {
	return c.name
}

func (ft fullTime) getName() string {
	return ft.name
}

func (ft fullTime) getSalary() int {
	return ft.salary
}

func test(e employee) {
	fmt.Println(e.getName(), e.getSalary())
	fmt.Println("===================================")
}
func main() {
	test(fullTime{
		name:   "Bob",
		salary: 5000,
	})
	test(contractor{
		name:         "Jack",
		hourlyPay:    100,
		hoursPerYear: 73,
	})

}
