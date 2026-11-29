package sprint

import "fmt"

func main() {
	fmt.Println(CombN(3))
}

func CombN(n int) []string {
	result := make([]string, 0)
	var start func(current string, s int)

	start = func(current string, s int) {

		if len(current) == n {
			result = append(result, current)
			return
		}

		for i := s; i <= 9; i++ {
			start(current+fmt.Sprint(i), i+1)
		}

	}

	start("", 0)
	return result
}
