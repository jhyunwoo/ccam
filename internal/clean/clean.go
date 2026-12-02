// Package clean makes text that came from somewhere else (a project's files,
// a server's reply, another program's output) safe to print on a terminal.
// Such text can carry escape sequences that move the cursor, rewrite lines
// already shown, set the window title or reorder what is displayed.
package clean

import "strings"

// Text is s on one line with no control characters: C0 and C1 controls
// (escape, newline and tab among them) and the characters that change the
// direction of text are dropped.
func Text(s string) string { return strip(s, false) }

// Lines is Text that keeps newlines and tabs, for text of several lines.
func Lines(s string) string { return strip(s, true) }

func strip(s string, lines bool) string {
	// Most text has nothing to drop, and strings.Map then returns s as it is.
	return strings.Map(func(r rune) rune {
		switch {
		case lines && (r == '\n' || r == '\t'):
			return r
		case r < 0x20, r >= 0x7f && r <= 0x9f,
			r == 0x200e, r == 0x200f, r == 0x061c, // direction marks
			r >= 0x202a && r <= 0x202e, r >= 0x2066 && r <= 0x2069: // embeddings, overrides, isolates
			return -1
		}
		return r
	}, s)
}
