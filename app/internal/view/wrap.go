// Package view provides terminal layout helpers.
package view

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const DefaultWidth = 80

// ContentWidth returns the usable line width for body text.
func ContentWidth(termWidth int) int {
	if termWidth <= 0 {
		return DefaultWidth
	}
	if termWidth > 2 {
		return termWidth - 2
	}
	return termWidth
}

// WrapPrefix word-wraps text to fit within width. The first line is prefixed
// with prefix; continuation lines are indented to align with the text on line 1.
func WrapPrefix(text string, width int, prefix string) []string {
	width = ContentWidth(width)
	prefixW := ansi.StringWidth(prefix)
	contentW := width - prefixW
	if contentW < 1 {
		contentW = 1
	}

	wrapped := strings.TrimRight(ansi.Wrap(text, contentW, " "), "\n")
	if wrapped == "" {
		return []string{prefix}
	}

	raw := strings.Split(wrapped, "\n")
	out := make([]string, len(raw))
	pad := strings.Repeat(" ", prefixW)
	for i, line := range raw {
		if i == 0 {
			out[i] = prefix + line
		} else {
			out[i] = pad + line
		}
	}
	return out
}
