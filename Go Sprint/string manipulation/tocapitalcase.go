package sprint

func ToCapitalCase(s string) string {
	result := ""
	for i := 0; i < len(s); i++ {
		//for first index
		if i == 0 {
			if s[i] >= 'a' && s[i] <= 'z' {
				result += string(s[i] - 32)
			} else {
				result += string(s[i])
			}
		} else {
			// if char is A-Z | a-z || 0-9
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') || (s[i] >= '0' && s[i] <= '9') {
				if (s[i-1] >= 'a' && s[i-1] <= 'z') || (s[i-1] >= '0' && s[i-1] <= '9') || (s[i-1] >= 'A' && s[i-1] <= 'Z') {
					if s[i] >= 'A' && s[i] <= 'Z' {
						result += string(s[i] + 32) // lower case
					} else {
						result += string(s[i])
					}

				} else if s[i] >= 'a' && s[i] <= 'z' {
					result += string(s[i] - 32)
				} else if s[i] >= '0' && s[i] <= '9' {
					result += string(s[i])
				} else {
					result += string(s[i])
				}
			} else {
				result += string(s[i])
			}
		}
	}
	return result
}			
