package integration_test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/nicola-strappazzon/password-manager/cli/add"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/decryptor"
	"github.com/nicola-strappazzon/password-manager/internal/openpgp"
	"github.com/nicola-strappazzon/password-manager/internal/path"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func clearAgentCache(t *testing.T) {
	t.Helper()
	out, err := exec.Command("gpgconf", "--reload", "gpg-agent").CombinedOutput()
	require.NoError(t, err, string(out))
}

func testDecrypt(t *testing.T) {
	t.Cleanup(func() { os.RemoveAll(config.GetPath("decrypt")) })

	_, _, err := run(add.NewCommand(), []string{"decrypt/cached", "-f", "password", "-v", "cached-secret", "-p", testPassphrase})
	require.NoError(t, err)

	file := path.Path("decrypt/cached").Full()

	t.Run("uncached-without-passphrase-fails", func(t *testing.T) {
		clearAgentCache(t)

		_, err := openpgp.DecryptCached(file)
		assert.Error(t, err)
	})

	t.Run("uncached-wrong-passphrase-fails", func(t *testing.T) {
		clearAgentCache(t)

		_, err := decryptor.Decrypt("wrong-passphrase", file)
		assert.Error(t, err)
	})

	t.Run("cached-does-not-prompt", func(t *testing.T) {
		clearAgentCache(t)

		c, err := decryptor.Decrypt(testPassphrase, file)
		require.NoError(t, err)
		assert.Equal(t, "cached-secret", c.Password)

		_, err = openpgp.DecryptCached(file)
		require.NoError(t, err)

		// An empty passphrase would prompt on stdin if the cache were ignored.
		c, err = decryptor.Decrypt("", file)
		require.NoError(t, err)
		assert.Equal(t, "cached-secret", c.Password)
	})
}
