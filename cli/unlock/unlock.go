package unlock

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/decryptor"
	"github.com/nicola-strappazzon/password-manager/internal/openpgp"

	"github.com/spf13/cobra"
)

var flagPassphrase string

func NewCommand() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "unlock",
		Short: "Cache the passphrase or card PIN in gpg-agent",
		Example: "  pm unlock\n" +
			"  pm unlock -p <passphrase>\n",
		Args: cobra.NoArgs,
		RunE: RunCommand,
	}

	cmd.Flags().StringVarP(&flagPassphrase, "passphrase", "p", "", "Passphrase used to decrypt the GPG-encrypted file")

	return
}

func RunCommand(cmd *cobra.Command, args []string) error {
	sample, err := writeSample()
	if sample != "" {
		defer os.Remove(sample)
	}
	if err != nil {
		return err
	}

	if _, err := openpgp.DecryptCached(sample); err == nil {
		cmd.Println("Already unlocked.")
		return nil
	}

	if _, err := decryptor.DecryptContent(flagPassphrase, sample); err != nil {
		if errors.As(err, &decryptor.DecryptError{}) {
			return errors.New("Could not unlock: wrong passphrase or PIN.")
		}
		return err
	}

	cmd.Println(unlockedMessage(sample))

	return nil
}

// writeSample encrypts a throwaway message for the configured recipient so the
// key can be unlocked even when the store is empty.
func writeSample() (string, error) {
	content, err := openpgp.Encrypt("pm unlock", config.GetRecipient())
	if err != nil {
		return "", fmt.Errorf("could not encrypt for recipient %s: %w", config.GetRecipient(), err)
	}

	file, err := os.CreateTemp("", "pm-unlock-*.gpg")
	if err != nil {
		return "", err
	}
	defer file.Close()

	if _, err := file.Write(content); err != nil {
		return file.Name(), err
	}

	return file.Name(), nil
}

func unlockedMessage(sample string) string {
	if keyID, err := openpgp.GetRecipientKeyID(sample); err == nil {
		if useCard, err := openpgp.RequiresSmartCard(keyID); err == nil && useCard {
			return "Unlocked. The card PIN stays cached until the card is removed or 'pm lock' is run."
		}
	}

	defaultTTL, maxTTL, err := openpgp.CacheTTL()
	if err != nil || defaultTTL == 0 || maxTTL == 0 {
		return "Unlocked."
	}

	return fmt.Sprintf(
		"Unlocked for %s, renewed on each use, up to %s (gpg-agent default-cache-ttl / max-cache-ttl).",
		shortDuration(defaultTTL),
		shortDuration(maxTTL),
	)
}

func shortDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}
