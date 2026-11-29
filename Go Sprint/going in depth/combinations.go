
package sprint

import "fmt"

func Combinations() string {
	char := ""
	result := ""
	for i := 0; i < 10; i++ {
		for j := i + 1; j < 10; j++ {
			for k := j + 1; k < 10; k++ {
				char =  fmt.Sprintf("%d%d%d", i, j, k)

				if i != 7 {
					char += ", "
				}
				result += char
			}
		}
	}
	return result
}
