package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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

type result struct {
	stdout string
	stderr string
	code   int
}

// newHome returns an isolated home directory, with a configured password
// store when configured is true.
func newHome(t *testing.T, configured bool) string {
	t.Helper()

	home := t.TempDir()
	if configured {
		store := filepath.Join(home, ".password-manager")
		require.NoError(t, os.MkdirAll(store, 0700))
		require.NoError(t, os.WriteFile(filepath.Join(store, ".gpg-id"), []byte("test@example.com\n"), 0600))
	}

	return home
}

// runMain runs main() in a subprocess using home as the home directory.
func runMain(t *testing.T, home string, args ...string) result {
	t.Helper()

	var stdout, stderr bytes.Buffer
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = []string{"PM_RUN_MAIN=1", "HOME=" + home, "USERPROFILE=" + home, "GIT_CEILING_DIRECTORIES=" + filepath.Dir(home)}
	for _, env := range os.Environ() {
		// Keep git commands inside the temporary home, even when the tests run
		// from a git hook that exports GIT_DIR or GIT_WORK_TREE.
		if !strings.HasPrefix(env, "GIT_") && !strings.HasPrefix(env, "HOME=") && !strings.HasPrefix(env, "USERPROFILE=") {
			cmd.Env = append(cmd.Env, env)
		}
	}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	res := result{stdout: stdout.String(), stderr: stderr.String()}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.code = exitErr.ExitCode()
		return res
	}
	require.NoError(t, err)

	return res
}

func TestExitStatus(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		res := runMain(t, newHome(t, false), "version")
		assert.Equal(t, 0, res.code)
	})

	t.Run("unknown-flag", func(t *testing.T) {
		res := runMain(t, newHome(t, false), "generate", "--nope")
		assert.Equal(t, 1, res.code)
		assert.Equal(t, 1, strings.Count(res.stderr, "Error: unknown flag: --nope"))
	})

	t.Run("not-set-up", func(t *testing.T) {
		res := runMain(t, newHome(t, false), "show", "x")
		assert.Equal(t, 1, res.code)
		assert.Equal(t, 1, strings.Count(res.stderr, "Error: Run 'pm setup' to configure the application."))
	})
}

func TestOutputStreams(t *testing.T) {
	t.Run("output-goes-to-stdout", func(t *testing.T) {
		res := runMain(t, newHome(t, true), "generate")
		assert.Equal(t, 0, res.code)
		assert.NotEmpty(t, strings.TrimSpace(res.stdout))
		assert.Empty(t, res.stderr)
	})

	t.Run("errors-go-to-stderr", func(t *testing.T) {
		res := runMain(t, newHome(t, false), "show", "x")
		assert.Empty(t, res.stdout)
		assert.Contains(t, res.stderr, "Error:")
	})

	t.Run("prompts-go-to-stderr", func(t *testing.T) {
		home := newHome(t, true)
		require.NoError(t, os.WriteFile(filepath.Join(home, ".password-manager", "x.gpg"), []byte("x"), 0600))

		res := runMain(t, home, "remove", "x")
		assert.Equal(t, 0, res.code)
		assert.Empty(t, res.stdout)
		assert.Contains(t, res.stderr, "Are you sure you would like to delete x? [y/N]:")
	})
}

func TestGitWithoutRepository(t *testing.T) {
	for _, sub := range []string{"status", "pull", "push"} {
		t.Run(sub, func(t *testing.T) {
			res := runMain(t, newHome(t, true), "git", sub)
			assert.Equal(t, 1, res.code)
			assert.Empty(t, res.stdout)
			assert.Contains(t, res.stderr, "Error: The password store is not a git repository.")
		})
	}
}
