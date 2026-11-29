package sprint

func SimpleStrToInt(s string) int {
	digit := 0
	value := 1

	length := len(s)

	for i := length - 1; i >= 0; i-- {
		strnum := int(s[i])
		if strnum > 57 {
			return 0
		}

		if i < length-1 {
			value = value * 10
		}
		digit = (strnum-48)*value + digit
	}
	return digit
}