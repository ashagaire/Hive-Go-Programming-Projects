package sprint

func GetLastRune(s string) rune {
	length := len(s)
	return rune(s[length-1])
}
