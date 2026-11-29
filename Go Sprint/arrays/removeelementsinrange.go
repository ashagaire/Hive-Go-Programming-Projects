package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {
	if from > to {
		from, to = to, from
	}
	newslice := make([]float64, 0)
	if from <= 0 {
		from = 0
	}
	if to >= len(arr) {
		to = len(arr)
	}
	
	part1 := arr[0:from]
	part2 := arr[to:len(arr)]
	newslice = append(part1, part2...)

	return newslice
}
