package sprint


func StrLength(s string) []int {
	lenbyte := len(s)      // number of bytes
	torune := []rune(s)    // Convert string to rune slice
	lenrune := len(torune) // number of runes

	result := []int{lenrune, lenbyte}
	return result
}

