package term

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// IsStdout reports whether standard output is an interactive terminal. It is
// used to add human-friendly decorations only when a person is watching, while
// keeping the raw value when the output is piped or redirected.
func IsStdout() bool {
	return isTerminal(os.Stdout)
}

func isTerminal(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}

// ErrNoTerminal is returned when a password must be typed but there is no
// terminal to ask for it, e.g. in scripts, CI or the MCP server.
var ErrNoTerminal = errors.New("No terminal available to ask for the password.")

// stdin is shared by all prompts so piped answers are consumed in order.
var stdin = bufio.NewReader(os.Stdin)

func openTTY() (*os.File, error) {
	return os.OpenFile("/dev/tty", os.O_RDWR, 0)
}

// prompt shows text on the terminal so it stays visible when stdout or stderr
// are redirected, and falls back to stderr when there is no terminal.
func prompt(text string) {
	if tty, err := openTTY(); err == nil {
		defer tty.Close()
		fmt.Fprint(tty, text)
		return
	}

	fmt.Fprint(os.Stderr, text)
}

// ReadPassword returns in when it is set, and otherwise reads a password
// from the terminal without echo, as gpg and ssh do.
func ReadPassword(title, in string) (string, error) {
	if len(in) > 0 {
		return in, nil
	}

	tty, err := openTTY()
	if err != nil {
		// Some sandboxes have no /dev/tty even though stdin is a terminal.
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return "", ErrNoTerminal
		}
		tty = os.Stdin
		fmt.Fprint(os.Stderr, title)
		bytePassword, err := term.ReadPassword(int(tty.Fd()))
		fmt.Fprintln(os.Stderr)
		return string(bytePassword), err
	}
	defer tty.Close()

	fmt.Fprint(tty, title)
	bytePassword, err := term.ReadPassword(int(tty.Fd()))
	fmt.Fprint(tty, "\r\033[2K")
	if err != nil {
		return "", err
	}

	return string(bytePassword), nil
}

func ReadLine(question string) string {
	prompt(question + " ")
	answer, _ := stdin.ReadString('\n')
	return strings.TrimSpace(answer)
}

func Confirm(question string) bool {
	prompt(question + " [y/N]: ")
	answer, _ := stdin.ReadString('\n')
	return strings.TrimSpace(strings.ToLower(answer)) == "y"
}
