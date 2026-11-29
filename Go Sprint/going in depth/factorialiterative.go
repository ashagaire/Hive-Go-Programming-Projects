package sprint

func FactorialIterative(n int) int {
	factor := 1
	if n <= 1 {
		return 1
	}

	for i := 1; i <= n; i++ {
		factor *= i
	}
	return factor
}
