package stringsx

// Concat concatenates multiple elements into a single string with space as a separator.
// Empty strings are ignored.
func Concat(elem ...string) string {
	var result string
	for _, e := range elem {
		if e != "" {
			if result != "" {
				result += " "
			}
			result += e
		}
	}
	return result
}
