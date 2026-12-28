package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// zeroWidthJoiner is invisible, but emojis such as families are made with it.
const zeroWidthJoiner = '\u200d'

// CleanText prepares a text that other people will read: one line, without the invisible
// characters that can change how the text around them looks. It returns false if nothing is left
// or it has more characters than the maximum.
func CleanText(text string, maxLength int) (string, bool) {
	visible := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case r != zeroWidthJoiner && unicode.In(r, unicode.C):
			return -1
		default:
			return r
		}
	}, strings.ToValidUTF8(text, ""))
	clean := strings.Join(strings.Fields(visible), " ")
	return clean, strings.Trim(clean, string(zeroWidthJoiner)+" ") != "" && utf8.RuneCountInString(clean) <= maxLength
}
