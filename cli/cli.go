package cli

import (
	"fmt"
	"os"

	"github.com/nicola-strappazzon/password-manager/cli/add"
	"github.com/nicola-strappazzon/password-manager/cli/completion"
	"github.com/nicola-strappazzon/password-manager/cli/connect"
	"github.com/nicola-strappazzon/password-manager/cli/edit"
	"github.com/nicola-strappazzon/password-manager/cli/export"
	"github.com/nicola-strappazzon/password-manager/cli/file"
	"github.com/nicola-strappazzon/password-manager/cli/generate"
	"github.com/nicola-strappazzon/password-manager/cli/git"
	"github.com/nicola-strappazzon/password-manager/cli/importcsv"
	"github.com/nicola-strappazzon/password-manager/cli/lock"
	"github.com/nicola-strappazzon/password-manager/cli/ls"
	"github.com/nicola-strappazzon/password-manager/cli/mcp"
	"github.com/nicola-strappazzon/password-manager/cli/move"
	"github.com/nicola-strappazzon/password-manager/cli/otp"
	"github.com/nicola-strappazzon/password-manager/cli/remove"
	"github.com/nicola-strappazzon/password-manager/cli/setup"
	"github.com/nicola-strappazzon/password-manager/cli/show"
	"github.com/nicola-strappazzon/password-manager/cli/unlock"
	"github.com/nicola-strappazzon/password-manager/cli/update"
	"github.com/nicola-strappazzon/password-manager/cli/version"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/term"

	"github.com/spf13/cobra"
)

func Load() *cobra.Command {
	var rootCmd = &cobra.Command{
		SilenceUsage:      true,
		Use:               "pm",
		Long:              "Yet another password manager. This one is written in Go.",
		PersistentPreRunE: PersistentPreRunE,
		RunE:              RunCommand,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}

	// Cobra's Print helpers write to stderr unless an output is set. Command
	// output goes to stdout so it can be piped or captured; errors and
	// warnings keep using stderr.
	rootCmd.SetOut(os.Stdout)

	rootCmd.AddCommand(add.NewCommand())
	rootCmd.AddCommand(completion.NewCommand(rootCmd))
	rootCmd.AddCommand(connect.NewCommand())
	rootCmd.AddCommand(edit.NewCommand())
	rootCmd.AddCommand(export.NewCommand())
	rootCmd.AddCommand(file.NewCommand())
	rootCmd.AddCommand(generate.NewCommand())
	rootCmd.AddCommand(git.NewCommand())
	rootCmd.AddCommand(importcsv.NewCommand())
	rootCmd.AddCommand(lock.NewCommand())
	rootCmd.AddCommand(ls.NewCommand())
	rootCmd.AddCommand(mcp.NewCommand())
	rootCmd.AddCommand(move.NewCommand())
	rootCmd.AddCommand(otp.NewCommand())
	rootCmd.AddCommand(remove.NewCommand())
	rootCmd.AddCommand(setup.NewCommand())
	rootCmd.AddCommand(show.NewCommand())
	rootCmd.AddCommand(unlock.NewCommand())
	rootCmd.AddCommand(update.NewCommand())
	rootCmd.AddCommand(version.NewCommand())

	return rootCmd
}

func PersistentPreRunE(cmd *cobra.Command, args []string) error {
	if cmd.Name() == "version" || cmd.Name() == "completion" || cmd.Name() == "lock" {
		return nil
	}

	if config.HasNotRecipient() {
		return fmt.Errorf("Run 'pm setup' to configure the application.")
	}

	if f := cmd.Flags().Lookup("passphrase"); f != nil && f.Changed {
		cmd.PrintErrln(term.Warning("Warning:") + " Using a passphrase on the command line interface can be insecure.")
	}

	return nil
}

func RunCommand(cmd *cobra.Command, args []string) error {
	return ls.NewCommand().RunE(cmd, args)
}
