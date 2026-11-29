package sprint

type Circle struct {
	Radius    float32
	Diameter  float32
	Area      float32
	Perimeter float32
}

func GetCircle(r float32) Circle {
	pie := float32(3.14)
	result := Circle{
		Radius:    r,
		Diameter:  2 * r,
		Area:      pie * r * r,
		Perimeter: 2 * pie * r,
	}

	return (result)
}
