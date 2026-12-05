package export

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/nicola-strappazzon/password-manager/internal/arguments"
	"github.com/nicola-strappazzon/password-manager/internal/card"
	"github.com/nicola-strappazzon/password-manager/internal/completion"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/decryptor"
	"github.com/nicola-strappazzon/password-manager/internal/path"
	"github.com/nicola-strappazzon/password-manager/internal/term"
	"github.com/nicola-strappazzon/password-manager/store"

	"github.com/spf13/cobra"
)

var flagOutput string
var flagPassphrase string

func NewCommand() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "export [directory] [flags]",
		Short: "Export all encrypted items to a plain-text CSV file",
		Example: "  pm export -o pm.csv\n" +
			"  pm export personal -o personal.csv -p <passphrase>\n" +
			"  pm export > pm.csv\n",
		SilenceUsage:      true,
		RunE:              RunCommand,
		ValidArgsFunction: completion.SuggestDirectories,
	}

	cmd.Flags().StringVarP(&flagOutput, "output", "o", "", "Path of the CSV file to write (default: stdout)")
	cmd.Flags().StringVarP(&flagPassphrase, "passphrase", "p", "", "Passphrase used to decrypt the GPG-encrypted files")

	return
}

func RunCommand(cmd *cobra.Command, args []string) error {
	var directory = strings.TrimSuffix(arguments.First(args), "/")

	if directory != "" && !path.Path(directory).ExistDirectory() {
		return errors.New("No such directory.")
	}

	entries, err := store.List(config.GetPath(""))
	if err != nil {
		return err
	}

	var out io.Writer = cmd.OutOrStdout()
	if flagOutput != "" {
		f, err := os.OpenFile(flagOutput, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		if err != nil {
			return err
		}
		defer f.Close()
		out = f
	}

	w := csv.NewWriter(out)
	if err := w.Write(card.CSVHeader()); err != nil {
		return err
	}

	count := 0
	for _, entry := range entries {
		if entry.Directory {
			continue
		}
		if directory != "" && !strings.HasPrefix(entry.Path, directory+"/") {
			continue
		}

		c, err := decryptor.Decrypt(flagPassphrase, path.Path(entry.Path).Full())
		if err != nil {
			return fmt.Errorf("could not export %q: %w", entry.Path, err)
		}

		record, err := c.CSVRecord(entry.Path)
		if err != nil {
			return err
		}

		if err := w.Write(record); err != nil {
			return err
		}
		count++
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}

	cmd.PrintErrf("%s The CSV contains %d item(s) in plain text. Store it safely and delete it when done.\n", term.Warning("Warning:"), count)

	return nil
}
