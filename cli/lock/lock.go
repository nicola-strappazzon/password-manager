package lock

import (
	"github.com/nicola-strappazzon/password-manager/internal/openpgp"

	"github.com/spf13/cobra"
)

func NewCommand() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "lock",
		Short: "Lock the password store",
		Long: "Lock the password store.\n\n" +
			"This also clears passphrases cached for other keys, and other tools\n" +
			"using the same smartcard (e.g. SSH or git signing) will ask for the\n" +
			"PIN again.",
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
