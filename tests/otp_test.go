package integration_test

import (
	"os"
	"testing"

	"github.com/nicola-strappazzon/password-manager/cli/add"
	"github.com/nicola-strappazzon/password-manager/cli/otp"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testOTP(t *testing.T) {
	t.Cleanup(func() { os.RemoveAll(config.GetPath("otp")) })

	_, _, err := run(add.NewCommand(), []string{"otp/nootp", "-f", "password", "-v", "x", "-p", testPassphrase})
	require.NoError(t, err)

	t.Run("without-token-fails", func(t *testing.T) {
		_, stderr, err := run(otp.NewCommand(), []string{"otp/nootp", "-p", testPassphrase})
		assert.Contains(t, stderr, "Error: The otp/nootp card does not have an OTP token.")
		assert.EqualError(t, err, "The otp/nootp card does not have an OTP token.")
	})
}
