package sprint 

type Point struct {
	X    float32
	Y    float32
	Text string
}

func PointDiff(p1, p2 Point) Point {
	x1 := p1.X
	x2 := p2.X
	y1 := p1.Y
	y2 := p2.Y
	
	if x1*x1 + y1*y1 >= x2*x2 + y2*y2 {
	return p1
	} else { 
	return p2
	}
	
}
