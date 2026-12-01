package otp_test

import (
	"testing"
	"time"

	"github.com/nicola-strappazzon/password-manager/internal/otp"
	"github.com/stretchr/testify/assert"
)

func TestCode(t *testing.T) {
	at := time.Unix(59, 0)

	t.Run("valid", func(t *testing.T) {
		// RFC 6238 test vector for the SHA-1 secret "12345678901234567890".
		code, err := otp.Code("web/x", "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", at)
		assert.NoError(t, err)
		assert.Equal(t, "287082", code)
	})

	t.Run("empty", func(t *testing.T) {
		_, err := otp.Code("web/x", "", at)
		assert.EqualError(t, err, "The web/x card does not have an OTP token.")
	})

	t.Run("whitespace", func(t *testing.T) {
		_, err := otp.Code("web/x", " \n", at)
		assert.EqualError(t, err, "The web/x card does not have an OTP token.")
	})

	t.Run("malformed", func(t *testing.T) {
		_, err := otp.Code("web/x", "not-base32!", at)
		assert.ErrorContains(t, err, "The web/x card has an invalid OTP token:")
	})
}
