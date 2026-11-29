package sprint

func ToUpperCase(s string) string {
	newword := ""
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			r = r - 32
		}
		newword = newword + string(r)
	}
	return newword
}
