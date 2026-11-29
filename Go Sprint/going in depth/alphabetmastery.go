package sprint

func AlphabetMastery(n int) string {
	chars := ""
	n = n + 97
	for i := 97; i < n; i++ {
		chars = chars + string(rune(i))
	}
	return chars
}