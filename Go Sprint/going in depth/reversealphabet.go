package sprint 

func ReverseAlphabet(step int) string {
	chars := ""
	for i := 122; i > 96; i = i - step {
		chars = chars + string(rune(i))
	}
	return chars
}
