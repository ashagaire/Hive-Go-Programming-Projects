package sprint

func FilterBySum(arr [][]int, limit int) [][]int {

	result := make([][]int, 0)
	for _, subarr := range arr {
		sum := 0
		for _, i := range subarr {
			sum = sum + i
		}

		if sum >= limit {
			result = append(result, subarr)
		}
	}
	return result
}
