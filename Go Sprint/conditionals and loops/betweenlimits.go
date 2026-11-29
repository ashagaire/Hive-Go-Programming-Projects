package sprint

func BetweenLimits(from, to rune) string {
	chars := ""
	min := 'a'
	max := 'z'
	if from < to {

		min = from
		max = to
	} else {
		min = to
		max = from
	}

	for i := min + 1; i < max; i++ {
		chars = chars + string(i)

	}

	return chars
}
