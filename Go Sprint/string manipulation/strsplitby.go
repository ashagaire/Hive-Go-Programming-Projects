package sprint

func StrSplitBy(s, sep string) []string {

	result := make([]string, 0)
	start := 0
	lensep := len(sep)

	for start < len(s) {
		index := -1

		for i := start; i+lensep <= len(s); i++ { // check for sep word
			if s[i:i+lensep] == sep {
				index = i
				break
			}
		}
		if index == -1 { // no seperator found
			result = append(result, s[start:])
			break
		}
		result = append(result, s[start:index]) // seperator found
		start = index + lensep
	}
	return result
}
