package main

// Collection of method signature
import (
	"fmt"
	"math"
)

// Interface defining method signatures
type shape interface {
	area() float64
	perimeter() float64
}

type rect struct {
	width, height float64
}

func (r rect) area() float64 {
	return r.height * r.width
}

func (r rect) perimeter() float64 {
	return 2*r.height + 2*r.width
}

type circle struct {
	radius float64
}

func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c circle) perimeter() float64 {
	return 2 * math.Pi * c.radius
}

func main() {
	// Create rectangle

	r := rect{
		width:  20,
		height: 10,
	}

	c := circle{
		radius: 5,
	}

	shapes := []shape{r, c}

	for _, s := range shapes {
		fmt.Println("Area:", s.area())
		fmt.Println("Perimeter:", s.perimeter())
		fmt.Println("------------------")
	}

}
