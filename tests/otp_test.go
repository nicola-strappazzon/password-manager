package integration_test

import (
	"os"
	"testing"

	"github.com/nicola-strappazzon/password-manager/cli/add"
	"github.com/nicola-strappazzon/password-manager/cli/otp"
	"github.com/nicola-strappazzon/password-manager/cli/show"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testOTP(t *testing.T) {
	t.Cleanup(func() { os.RemoveAll(config.GetPath("otp")) })

	_, _, err := run(add.NewCommand(), []string{"otp/nootp", "-f", "password", "-v", "x", "-p", testPassphrase})
	require.NoError(t, err)

	t.Run("malformed-token-fails-before-output", func(t *testing.T) {
		_, _, err := run(add.NewCommand(), []string{"otp/bad", "-f", "password", "-v", "bad-secret", "-p", testPassphrase})
		require.NoError(t, err)
		_, _, err = run(add.NewCommand(), []string{"otp/bad", "-f", "otp", "-v", "invalid!!", "-p", testPassphrase})
		require.NoError(t, err)

		for _, c := range []struct {
			cmd  func() *cobra.Command
			args []string
		}{
			{otp.NewCommand, []string{"otp/bad"}},
			{otp.NewCommand, []string{"otp/bad", "-c"}},
			{show.NewCommand, []string{"otp/bad"}},
			{show.NewCommand, []string{"otp/bad", "-c"}},
			{show.NewCommand, []string{"otp/bad", "-f", "otp"}},
		} {
			args := append(c.args, "-p", testPassphrase)
			stdout, _, err := run(c.cmd(), args)
			assert.ErrorContains(t, err, "The otp/bad card has an invalid OTP token:", args)
			assert.NotContains(t, stdout, "bad-secret", args)
			assert.NotContains(t, stdout, "Copied", args)
		}

		stdout, _, err := run(show.NewCommand(), []string{"otp/bad", "-f", "password", "-p", testPassphrase})
		assert.NoError(t, err)
		assert.Equal(t, "bad-secret\n", stdout)
	})

	t.Run("without-token-fails", func(t *testing.T) {
		_, stderr, err := run(otp.NewCommand(), []string{"otp/nootp", "-p", testPassphrase})
		assert.Contains(t, stderr, "Error: The otp/nootp card does not have an OTP token.")
		assert.EqualError(t, err, "The otp/nootp card does not have an OTP token.")
	})
}
