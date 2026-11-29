package sprint

func Countdown(n int) string {
	char := ""
	result := ""
	for i := n; i >= 0; i = i - 2 {
		char = string(rune('0' + i))


		if i != 0 {
			char += ", "
		} else {
			char += "!"
		}
		if i == 1 {
			char += "0!"
		}

		result += char
	}
	return result
}