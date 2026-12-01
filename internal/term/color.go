package term

import (
	"os"
)

// ANSI color helpers. Each function wraps the given text with an SGR escape
// code and a reset, so callers never deal with raw escape sequences. Colors use
// the 256-color palette (Nord-inspired: cohesive cool tones with muted labels).
//
// Colors are only emitted when the stream the text is written to is a
// terminal, NO_COLOR (https://no-color.org) is not set and TERM is not
// "dumb", so redirected output stays plain.

const colorReset = "\033[0m"

// forced overrides terminal detection when not nil; see ForceColor.
var forced *bool

// ForceColor makes the color helpers always (true) or never (false) emit
// colors, regardless of the terminal, and returns a function that restores
// detection. It is meant for tests.
func ForceColor(enabled bool) (restore func()) {
	previous := forced
	forced = &enabled
	return func() { forced = previous }
}

func colorEnabled(stream *os.File) bool {
	if forced != nil {
		return *forced
	}

	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}

	return isTerminal(stream)
}

func wrap(stream *os.File, code, text string) string {
	if !colorEnabled(stream) {
		return text
	}

	return "\033[" + code + "m" + text + colorReset
}

// Warning returns the text in bold muted gold, used for warnings on stderr.
func Warning(text string) string {
	return wrap(os.Stderr, "1;38;5;179", text)
}

// Notice returns the text in steel blue, used for informational notices on
// stderr.
func Notice(text string) string {
	return wrap(os.Stderr, "38;5;110", text)
}

// Label returns the text in muted gray-cyan, used for field labels on stdout
// so the value stays the visual focus.
func Label(text string) string {
	return wrap(os.Stdout, "38;5;109", text)
}

// Bold returns the text in bold white, used for headings and directories on
// stdout.
func Bold(text string) string {
	return wrap(os.Stdout, "1;37", text)
}
