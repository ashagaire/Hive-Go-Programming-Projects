package sprint

func ReverseAlphabetValue(ch rune) rune {
	n := int(ch)
	var result = 123 - n + 96
	return rune(result)
}
