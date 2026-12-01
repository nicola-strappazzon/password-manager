package decryptor

import (
	"errors"
	"fmt"

	"github.com/nicola-strappazzon/password-manager/internal/card"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/openpgp"
	"github.com/nicola-strappazzon/password-manager/internal/term"
)

// DecryptError wraps a failure of the final decryption with the supplied
// passphrase or card PIN, as opposed to the checks that run before it.
type DecryptError struct{ Err error }

func (e DecryptError) Error() string { return e.Err.Error() }
func (e DecryptError) Unwrap() error { return e.Err }

func Decrypt(passphrase, path string) (card.Card, error) {
	fileContent, err := DecryptContent(passphrase, path)

	return card.New(fileContent), err
}

// DecryptContent decrypts the file and returns its plain content, using the
// gpg-agent cache when available and prompting for the passphrase or card PIN
// otherwise.
func DecryptContent(passphrase, path string) (string, error) {
	cardReady := openpgp.CardIsReady() == nil

	cardID, err := openpgp.GetRecipientKeyID(path)
	if err != nil {
		return "", err
	}

	belongs, err := openpgp.KeyBelongsToRecipient(cardID, config.GetRecipient())
	if err != nil {
		return "", err
	}
	if !belongs {
		return "", fmt.Errorf("This file is not encrypted for the configured recipient (%s).", config.GetRecipient())
	}

	useCard, err := openpgp.RequiresSmartCard(cardID)
	if err != nil {
		return "", err
	}

	if useCard && !cardReady {
		return "", fmt.Errorf("This file requires a smartcard to decrypt.")
	}

	if passphrase == "" {
		if fileContent, err := openpgp.DecryptCached(path); err == nil {
			return fileContent, nil
		}
	}

	title := "Passphrase: "
	if useCard {
		title = "Card PIN: "
	}

	passphrase, err = term.ReadPassword(title, passphrase)
	if errors.Is(err, term.ErrNoTerminal) {
		return "", errors.New("No terminal available to ask for the passphrase. Use --passphrase, or run 'pm unlock' from a terminal first.")
	}
	if err != nil {
		return "", err
	}

	if useCard && passphrase == "" {
		return "", fmt.Errorf("Card PIN cannot be empty.")
	}

	fileContent, err := openpgp.Decrypt(
		passphrase,
		path,
	)
	if err != nil {
		return fileContent, DecryptError{Err: err}
	}

	return fileContent, nil
}
