package sprint

func AlphaNumber(n int) string {
	result := ""
	temp := ""
	if n < 0 {
		temp = "-"
		n = -n
	}
	if n == 0 {
		return "a"
	}

	for n > 0 {
		digit := n % 10
		char := digit + int('a')
		result = string(rune(char)) + result
		n /= 10
	}
	return temp + result
}