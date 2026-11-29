package sprint

func StrConcatWith(strs []string, sep string) string {
	newstring := ""
	length := len(strs)

	for i := 0; i < length; i++ {
		newstring += strs[i]
		if i < length-1 {
			newstring += sep
		}
	}
	return newstring
}
