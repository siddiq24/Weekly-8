package task4

import (
	"math"
)

//Interface untuk bentuk geometris
type GeometricShape interface {
	Area() float64
}

//Struct untuk Circle
type Circle struct {
	Radius float64
}
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}


//Struct untuk Rectangle
type Rectangle struct {
	Width  float64
	Height float64
}
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}


//Struct untuk Triangle
type Triangle struct {
	Width  float64
	Height float64
}
func (r Triangle) Area() float64 {
	return r.Width * r.Height /2
}


func CalculateTotalArea(shapes []GeometricShape) float64 {
	var total float64
	for _, shape := range shapes {
		total += shape.Area()
	}
	return total
}
