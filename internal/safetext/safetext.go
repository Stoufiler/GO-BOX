// Package safetext makes the texts sent by the box safe to display and to paste
// in a shell.
package safetext

import (
	"regexp"
	"strings"
	"unicode"
)

// shellSafe matches the texts that a shell does not interpret.
var shellSafe = regexp.MustCompile(`^[A-Za-z0-9._:/@%+=,-]+$`)

// Clean returns the text on a single line, without the characters that could be
// interpreted by the terminal.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return ' '
		case unicode.IsPrint(r):
			return r
		default:
			return -1
		}
	}, s)
}

// ShellQuote cleans the text and quotes it if a shell could interpret it.
func ShellQuote(s string) string {
	s = Clean(s)
	if shellSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
