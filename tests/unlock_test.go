package integration_test

import (
	"os"
	"testing"

	"github.com/nicola-strappazzon/password-manager/cli/add"
	"github.com/nicola-strappazzon/password-manager/cli/lock"
	"github.com/nicola-strappazzon/password-manager/cli/unlock"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/openpgp"
	"github.com/nicola-strappazzon/password-manager/internal/path"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testUnlock(t *testing.T) {
	t.Cleanup(func() { os.RemoveAll(config.GetPath("unlock")) })

	_, _, err := run(add.NewCommand(), []string{"unlock/item", "-f", "password", "-v", "unlock-secret", "-p", testPassphrase})
	require.NoError(t, err)

	file := path.Path("unlock/item").Full()

	t.Run("lock", func(t *testing.T) {
		stdout, stderr, err := run(lock.NewCommand(), []string{})
		assert.Equal(t, "Locked.\n", stdout)
		assert.Empty(t, stderr)
		assert.NoError(t, err)

		_, err = openpgp.DecryptCached(file)
		assert.Error(t, err)
	})

	t.Run("wrong-passphrase", func(t *testing.T) {
		_, _, err := run(unlock.NewCommand(), []string{"-p", "wrong-passphrase"})
		assert.EqualError(t, err, "Could not unlock: wrong passphrase or PIN.")

		_, err = openpgp.DecryptCached(file)
		assert.Error(t, err)
	})

	t.Run("unlock", func(t *testing.T) {
		stdout, _, err := run(unlock.NewCommand(), []string{"-p", testPassphrase})
		assert.Contains(t, stdout, "Unlocked")
		assert.NoError(t, err)

		_, err = openpgp.DecryptCached(file)
		assert.NoError(t, err)
	})

	t.Run("already-unlocked", func(t *testing.T) {
		stdout, _, err := run(unlock.NewCommand(), []string{})
		assert.Equal(t, "Already unlocked.\n", stdout)
		assert.NoError(t, err)
	})

	t.Run("lock-is-idempotent", func(t *testing.T) {
		_, _, err := run(lock.NewCommand(), []string{})
		assert.NoError(t, err)

		_, _, err = run(lock.NewCommand(), []string{})
		assert.NoError(t, err)

		_, err = openpgp.DecryptCached(file)
		assert.Error(t, err)
	})
}
