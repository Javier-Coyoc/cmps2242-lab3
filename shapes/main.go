package main

import "fmt"

func main() {
	r := Rectangle{10, 5}
	c := Circle{4}
	t := Triangle{3, 6}

	rectArea := r.Area()
	rectPerim := r.Perimeter()
	circArea := c.Area()
	circPerim := c.Perimeter()
	triArea := t.Area()
	triPerim := t.Perimeter()

	fmt.Printf("Rectangle: area=%.2f perimeter=%.2f\n", rectArea, rectPerim)
	fmt.Printf("Circle: area=%.2f perimeter=%.2f\n", circArea, circPerim)
	fmt.Printf("Triangle: area=%.2f perimeter=%.2f\n", triArea, triPerim)

	r.Scale(2)

	fmt.Printf("After scaling rectangle by 4: \n")
	fmt.Printf("Rectangle: area=%.2f perimeter=%.2f\n", r.Area(), r.Perimeter())
}
