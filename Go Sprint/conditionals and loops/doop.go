package sprint

func Doop(a int, op string, b int) int {
	result := 0
	switch {
	case op == "+":
		result = a + b
	case op == "-":
		result = a - b
	case op == "*":
		result = a * b
	case op == "/":
		if a == 0 || b == 0 {
			result = 0
		} else {
			result = a / b
		}
	case op == "%":
		if a == 0 || b == 0 {
			result = 0
		} else {
			result = a % b
		}		
	default:
		result = 0
	}

	return result
}
