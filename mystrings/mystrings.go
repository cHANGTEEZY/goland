package mystrings

func Reverse(s string) string {
	result := ""

	for _, v := range s {
		// changed rune to string (when we use range over string it changes to rune)
		result = string(v) + result
	}

	return result
}
