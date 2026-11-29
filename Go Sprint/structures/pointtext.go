package sprint

import "fmt"

type Point struct {
	X    float32
	Y    float32
	Text string
}

func PointText(p Point) Point {
	x := p.X

	y := p.Y

	p.Text = fmt.Sprintf("Text at (%f, %f)", x, y)
	return (p)
}
