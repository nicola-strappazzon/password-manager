package lock

import (
	"github.com/nicola-strappazzon/password-manager/internal/openpgp"

	"github.com/spf13/cobra"
)

func NewCommand() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "lock",
		Short: "Clear the passphrase and card PIN cached by gpg-agent",
		Long: "Clear the passphrase and card PIN cached by gpg-agent.\n\n" +
			"The gpg-agent cache is shared, so this also clears passphrases cached\n" +
			"for other keys and restarts scdaemon, which may ask other tools using\n" +
			"the same smartcard (e.g. SSH or git signing) for the PIN again.",
		Example: "  pm lock\n",
		Args:    cobra.NoArgs,
		RunE:    RunCommand,
	}

	return
}

func RunCommand(cmd *cobra.Command, args []string) error {
	if err := openpgp.Lock(); err != nil {
		return err
	}

	cmd.Println("Locked.")

	return nil
}
