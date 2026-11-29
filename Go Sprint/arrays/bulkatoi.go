package sprint

func BulkAtoi(arr []string) []int {

	newarray := make([]int, 0)

	for i := 0; i <= len(arr)-1; i++ {
		item := arr[i]
		character := StrToInt(item)
		newarray = append(newarray, character)
	}
	return newarray
}

func StrToInt(s string) int {
	digit := 0
	value := 1

	length := len(s)

	for i := length - 1; i >= 0; i-- {
		strnum := int(s[i])

		if strnum == 43 && i == 0 { // check if + sign only in index 0
			strnum = 48
		}
		if strnum == 45 && i == 0 { // check if - sign only in index 0
			return -(digit)
		}
		if strnum >= '0' && strnum <= '9' {
			if i < length-1 {
				value = value * 10
			}
			digit = (strnum-48)*value + digit
		} else {
			return 0
		}

	}
	return digit
}
