package term_test

import (
	"os"
	"testing"

	"github.com/nicola-strappazzon/password-manager/internal/term"
	"github.com/stretchr/testify/assert"
	xterm "golang.org/x/term"
)

func TestColors(t *testing.T) {
	t.Run("forced-on", func(t *testing.T) {
		defer term.ForceColor(true)()

		assert.Equal(t, "\x1b[1;37mtext\x1b[0m", term.Bold("text"))
		assert.Equal(t, "\x1b[1;38;5;179mtext\x1b[0m", term.Warning("text"))
	})

	t.Run("forced-off", func(t *testing.T) {
		defer term.ForceColor(false)()

		assert.Equal(t, "text", term.Bold("text"))
		assert.Equal(t, "text", term.Warning("text"))
	})

	t.Run("not-a-terminal", func(t *testing.T) {
		if xterm.IsTerminal(int(os.Stdout.Fd())) || xterm.IsTerminal(int(os.Stderr.Fd())) {
			t.Skip("stdout or stderr is a terminal")
		}

		assert.Equal(t, "text", term.Label("text"))
		assert.Equal(t, "text", term.Notice("text"))
	})

	t.Run("no-color", func(t *testing.T) {
		t.Setenv("NO_COLOR", "1")

		assert.Equal(t, "text", term.Bold("text"))
	})

	t.Run("dumb-terminal", func(t *testing.T) {
		t.Setenv("TERM", "dumb")

		assert.Equal(t, "text", term.Bold("text"))
	})
}
