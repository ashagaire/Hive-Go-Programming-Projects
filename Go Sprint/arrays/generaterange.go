package sprint

func GenerateRange(min, max int) []int {
	myslice := make([]int, 0)
	if min >= max {
		return myslice
	}

	for i := min; i < max; i++ {
		myslice = append(myslice, i)
	}
	return myslice
}
