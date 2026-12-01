package integration_test

import (
	"regexp"
	"testing"

	"github.com/nicola-strappazzon/password-manager/cli/ls"
	"github.com/stretchr/testify/assert"
)

func testLs(t *testing.T) {
	t.Run("ls", func(t *testing.T) {
		stdout, stderr, err := run(ls.NewCommand(), []string{})
		assert.Empty(t, stderr)
		assert.NoError(t, err)
		// Colors depend on whether the test's stdout is a terminal.
		plain := regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(stdout, "")
		assert.Equal(t, "Password Store\n└── github\n", plain)
	})
}
