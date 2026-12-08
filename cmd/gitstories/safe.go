package main

import (
	"strings"
	"unicode"
)

// safe makes text from outside (a folder name, a user.email, git's stderr,
// an error that quotes a path) harmless on a terminal: every control
// character, C1 included, becomes a space, so it cannot move the cursor,
// clear the screen or start an escape sequence. Invalid UTF-8 becomes U+FFFD.
// It mirrors clean() in internal/tui.
func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

// safeErr is err's message, made safe.
func safeErr(err error) string { return safe(err.Error()) }
