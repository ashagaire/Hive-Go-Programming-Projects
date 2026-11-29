package sprint

func NbrBase(n int, base string) string {

	word := ""
	sign := ""
	result := ""
	lastvalue := 0

	if n < 0 {
		sign = "-"
		n = -n
	}
	// checking invalid base
	for i := 0; i < len(base); i++ {
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return "NV"
			}
		}
	}

	// converting to base form
	for n > 0 {
		lastvalue = n % len(base)
		word = word + string(base[lastvalue])
		n = n / len(base)
	}
	
	// reverse the word
	for i := len(word) - 1; i >= 0; i-- {
		result = result + string(word[i])
	}
	return sign + result
}
