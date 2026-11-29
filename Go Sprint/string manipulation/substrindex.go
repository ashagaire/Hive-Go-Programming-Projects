package sprint

func SubstrIndex(s string, toFind string) int {

	lenfind := len(toFind)

	for i := 0; i+lenfind <= len(s); i++ { // look for sep word
		if s[i:i+lenfind] == string(toFind) {
			return i
		}
	}
	return -1
}
