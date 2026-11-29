package sprint

import "fmt"

func Pairs() string {
	pair := ""
	result := ""

	for i := 0; i <= 98; i++ {
		for j := i + 1; j <= 99; j++ {

			pair = fmt.Sprintf("%02d %02d", i, j)
			if result != "" {
				result += ", "
			}
			result += pair
		}
	}
	return result
}
