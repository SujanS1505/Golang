package main

import(
	"fmt"
	"math"
)

//It is an interface that basiically groups types together based on the methods they implement
type Shape interface{
	area() float64
	circumference() float64
}  

type Circle struct{
	radius float64
}

type Rectangle struct{
	length float64
	width  float64
}

func (c Circle) area() float64{
	return math.Pi*c.radius*c.radius
}

func (c Circle) circumference() float64{
	return 2*math.Pi*c.radius
}

func (r Rectangle) area() float64{
	return r.length*r.width
}	

func (r Rectangle) circumference() float64{
	return 2*(r.length+r.width)
}

func show(){
	var s Shape

	s = Circle{radius:10}
	fmt.Println("Circle Area:",s.area())
	fmt.Println("Circle Circumference:",s.circumference())
	
	s = Rectangle{length:5, width:7}
	fmt.Println("Rectangle Area:",s.area())
	fmt.Println("Rectangle Circumference:",s.circumference())
}

func main(){
	show()
}