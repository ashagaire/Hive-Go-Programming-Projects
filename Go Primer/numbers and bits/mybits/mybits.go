package mybits

func OnesCount32(input uint32) int {
	count := 0
	for input > 0 {
		count++
		input = input & (input - 1)
	}
	return count
}

func Len32(x uint32) int {
	count := 0
	for x > 0 {
		count++
		x = x >> 1
	}
	return count
}

func RotateLeft32(x uint32, k int) uint32 {

	var output = x
	if k > 0 {
		k = k % 32
		for k > 0 {
			bits := (output >> 31) & 1
			output = output << 1
			output = output | bits
			k--
		}
	} else if k < 0 {
		k = -(k % 32)
		for k > 0 {
			bits := output & 1
			output = output >> 1
			output = output | (bits << 31)
			k--
		}
	} else {
		return output
	}

	return output
}

func Reverse32(x uint32) uint32 {
	k := 32
	var output uint32 = 0
	for k > 0 {
		bits := x & 1
		x = x >> 1
		output = output << 1
		output = output | bits
		k--
	}
	return output
}

func ReverseBytes32(x uint32) uint32 {
	k := 4
	var output uint32 = 0
	for k > 0 {
		bits := x & 255
		x = x >> 8
		output = output << 8
		output = output | bits
		k--
	}
	return output
}