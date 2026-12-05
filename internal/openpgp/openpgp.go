package openpgp

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func runCommand(input []byte, name string, args ...string) ([]byte, error) {
	var stderr bytes.Buffer

	cmd := exec.Command(name, args...)
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil && stderr.Len() > 0 {
		err = fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, err
}

func GetRecipientKeyID(filePath string) (string, error) {
	var keyIDRegex = regexp.MustCompile(`(?m)^:pubkey enc packet:.*keyid\s+([0-9A-F]+)`)

	out, err := runCommand(nil, "gpg", "--list-only", "--list-packets", "--batch", "--no-tty", filePath)
	if err != nil {
		return "", err
	}

	match := keyIDRegex.FindSubmatch(out)
	if match == nil {
		return "", fmt.Errorf("keyid not found in: %s", filePath)
	}

	return string(match[1]), nil
}

func RequiresSmartCard(keyID string) (bool, error) {
	out, err := runCommand(nil, "gpg", "--with-colons", "--list-secret-keys", keyID)
	if err != nil {
		return false, err
	}

	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Split(line, ":")
		if len(fields) < 15 || !strings.HasPrefix(fields[0], "ssb") {
			continue
		}
		if fields[11] == "e" && fields[14] != "+" {
			return true, nil
		}
	}

	return false, nil
}

func CardStatus() error {
	_, err := runCommand(nil, "gpg", "--card-status")
	return err
}

func CardIsReady() error {
	if err := CardStatus(); err != nil {
		return fmt.Errorf("no smartcard detected")
	}

	out, err := runCommand(
		nil,
		"gpg-connect-agent",
		"SCD SERIALNO",
		"/bye",
	)

	if err != nil {
		return fmt.Errorf("no smartcard detected")
	}

	if !strings.Contains(string(out), "SERIALNO") {
		return fmt.Errorf("smartcard not responding")
	}

	return nil
}

func KeyBelongsToRecipient(keyID, recipient string) (bool, error) {
	lookup := strings.TrimSuffix(recipient, "!")
	out, err := runCommand(nil, "gpg", "--with-colons", "--list-keys", lookup)
	if err != nil {
		return false, fmt.Errorf("recipient %q not found in keyring", recipient)
	}

	keyID = strings.ToUpper(keyID)

	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Split(line, ":")
		if len(fields) < 5 {
			continue
		}
		switch fields[0] {
		case "pub", "sub":
			id := strings.ToUpper(fields[4])
			if strings.HasSuffix(id, keyID) || strings.HasSuffix(keyID, id) {
				return true, nil
			}
		case "fpr":
			if len(fields) >= 10 {
				fpr := strings.ToUpper(fields[9])
				if strings.HasSuffix(fpr, keyID) || strings.HasSuffix(keyID, fpr) {
					return true, nil
				}
			}
		}
	}

	return false, nil
}

func Encrypt(in, recipient string) (out []byte, err error) {
	out, err = runCommand(
		[]byte(in),
		"gpg",
		"--batch",
		"--yes",
		"--quiet",
		"--encrypt",
		"--armor",
		"--recipient", recipient,
	)
	return
}

// DecryptCached decrypts without supplying a passphrase. It only succeeds when
// gpg-agent (or scdaemon for smartcards) already has the key unlocked; it never
// prompts.
func DecryptCached(filePath string) (string, error) {
	return decrypt(nil, filePath, "--pinentry-mode", "error")
}

func Decrypt(passphrase, filePath string) (string, error) {
	return decrypt(
		strings.NewReader(passphrase+"\n"),
		filePath,
		"--pinentry-mode", "loopback",
		"--passphrase-fd", "0",
	)
}

func decrypt(stdin io.Reader, filePath string, pinentryArgs ...string) (string, error) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	args := append([]string{"--batch", "--yes", "--quiet", "--no-tty"}, pinentryArgs...)
	args = append(args, "--decrypt", filePath)

	cmd := exec.Command("gpg", args...)
	cmd.Stdin = stdin
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil && stderr.Len() > 0 {
		err = fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}

	return stdout.String(), err
}

// Lock clears the passphrases cached by gpg-agent and the card PIN cached by
// scdaemon, which is restarted on demand by the next smartcard operation.
func Lock() error {
	if _, err := runCommand(nil, "gpgconf", "--reload", "gpg-agent"); err != nil {
		return fmt.Errorf("could not clear the gpg-agent cache: %w", err)
	}

	if _, err := runCommand(nil, "gpgconf", "--kill", "scdaemon"); err != nil {
		return fmt.Errorf("could not clear the smartcard PIN cache: %w", err)
	}

	return nil
}

// CacheTTL returns gpg-agent's effective default-cache-ttl and max-cache-ttl.
func CacheTTL() (defaultTTL, maxTTL time.Duration, err error) {
	out, err := runCommand(nil, "gpgconf", "--list-options", "gpg-agent")
	if err != nil {
		return 0, 0, err
	}

	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Split(line, ":")
		if len(fields) < 10 {
			continue
		}

		value := fields[9]
		if value == "" {
			value = fields[7]
		}

		seconds, err := strconv.Atoi(value)
		if err != nil {
			continue
		}

		switch fields[0] {
		case "default-cache-ttl":
			defaultTTL = time.Duration(seconds) * time.Second
		case "max-cache-ttl":
			maxTTL = time.Duration(seconds) * time.Second
		}
	}

	return defaultTTL, maxTTL, nil
}
