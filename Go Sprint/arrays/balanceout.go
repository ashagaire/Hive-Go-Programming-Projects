package sprint


func BalanceOut(arr []bool) []bool {

	positive := 0
	negative := 0
	diff := 0

	for i := 0; i < len(arr); i++ {
		if arr[i] == true {
			positive += 1
		} else {
			negative += 1
		}
	}

	if positive > negative {
		diff = positive - negative
		for i := 0; i < diff; i++ {

			arr = append(arr, false)
		}
	} else {

		diff = negative - positive
		for i := 0; i < diff; i++ {

			arr = append(arr, true)
		}
	}
	return arr
}

