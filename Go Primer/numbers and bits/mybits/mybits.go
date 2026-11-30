package mybits

func OneCount32(input uint32) int {
	if input == 0 {
		return 0
	}
	count := 0
	for input > 0 {
		count++
		input = input & (input - 1)
	}
	return count
}