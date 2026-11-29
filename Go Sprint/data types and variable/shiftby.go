package sprint

func ShiftBy(r rune, step int) rune {
	n := int(r) + step
	if (n > 122) {
		extra := n % 122
		return rune(96 + extra)
	}
	return rune(n)
}
