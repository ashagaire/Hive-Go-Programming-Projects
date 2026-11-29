package sprint

func SplitWhitespaces(s string) []string {
	length := len(s)
	tempchar := ""
	result := make([]string, 0)

	for i := 0; i < length; i++ {

		if s[i] == ' ' || s[i] == '\t' || s[i] == '\n' {
			if tempchar != "" {
				result = append(result, tempchar) // add temp word to string array and clear tempword
				tempchar = ""
			}
		} else {
			tempchar += string(s[i])		// add only non whitespace characters
		}
		if i == length-1 { 				// add last tempword
			result = append(result, tempchar)
		}
	}
	return result
}
