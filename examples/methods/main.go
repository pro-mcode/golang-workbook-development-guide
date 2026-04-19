package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Label() string
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Label() string {
	return "rectangle"
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Label() string {
	return "circle"
}

type Named struct {
	Name string
}

type Service struct {
	Named
	Started bool
}

func (s *Service) Start() {
	s.Started = true
}

func describeShape(s Shape) {
	fmt.Printf("%s area = %.2f\n", s.Label(), s.Area())
}

func main() {
	rect := Rectangle{Width: 4, Height: 6}
	circle := Circle{Radius: 3}

	describeShape(rect)
	describeShape(circle)

	svc := Service{Named: Named{Name: "mailer"}}
	svc.Start()
	fmt.Printf("service %q started=%t\n", svc.Name, svc.Started)
}
