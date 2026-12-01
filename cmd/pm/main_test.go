package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain lets tests run main() in a subprocess by re-executing the test
// binary with PM_RUN_MAIN set, so the real exit status can be checked.
func TestMain(m *testing.M) {
	if os.Getenv("PM_RUN_MAIN") == "1" {
		main()
		os.Exit(0)
	}

	os.Exit(m.Run())
}

func runMain(t *testing.T, args ...string) (string, int) {
	t.Helper()

	cmd := exec.Command(os.Args[0], args...)
	home := t.TempDir()
	cmd.Env = append(os.Environ(), "PM_RUN_MAIN=1", "HOME="+home, "USERPROFILE="+home)
	out, err := cmd.CombinedOutput()

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(out), exitErr.ExitCode()
	}
	require.NoError(t, err)

	return string(out), 0
}

func TestExitStatus(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		_, code := runMain(t, "version")
		assert.Equal(t, 0, code)
	})

	t.Run("unknown-flag", func(t *testing.T) {
		out, code := runMain(t, "generate", "--nope")
		assert.Equal(t, 1, code)
		assert.Equal(t, 1, strings.Count(out, "Error: unknown flag: --nope"))
	})

	t.Run("not-set-up", func(t *testing.T) {
		out, code := runMain(t, "show", "x")
		assert.Equal(t, 1, code)
		assert.Equal(t, 1, strings.Count(out, "Error: Run 'pm setup' to configure the application."))
	})
}
