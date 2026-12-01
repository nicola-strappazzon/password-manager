package otp

import (
	"fmt"
	"strings"
	"time"

	"github.com/pquerna/otp/totp"
)

// Period is the TOTP time step in seconds used by Code.
const Period = 30

// Code returns the TOTP code at time t for the OTP secret of the card at path.
// It fails when the card has no secret (totp would otherwise accept an empty
// one, even after trimming whitespace, and return a valid-looking code) or when
// the secret is not valid base32.
func Code(path, secret string, t time.Time) (string, error) {
	if strings.TrimSpace(secret) == "" {
		return "", fmt.Errorf("The %s card does not have an OTP token.", path)
	}

	code, err := totp.GenerateCode(secret, t)
	if err != nil {
		return "", fmt.Errorf("The %s card has an invalid OTP token: %w", path, err)
	}

	return code, nil
}
