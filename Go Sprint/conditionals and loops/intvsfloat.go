package sprint

func IntVsFloat(i int, f float32) string {
	result := ""
	
	if float32(i) > f {
		result = "Integer"
	} else if float32(i) < f {
		result = "Float"
	} else if float32(i) == f {
		result = "Same"
	}
	return result
}
