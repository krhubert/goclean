package strcase

import (
	"strings"
	"unicode"
)

// Snake converts the given struct or field name into a snake_case.
func Snake(s string) string {
	b := strings.Builder{}
	j := 0

	for i := 0; i < len(s); i++ {
		r := rune(s[i])
		if i > 0 && i < len(s)-1 && unicode.IsUpper(r) {
			if unicode.IsLower(rune(s[i-1])) ||
				j != i-1 && unicode.IsLower(rune(s[i+1])) && unicode.IsLetter(rune(s[i-1])) {
				j = i
				b.WriteString("_")
			}
		}

		if unicode.IsSpace(r) {
			b.WriteString("_")
		} else {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}
