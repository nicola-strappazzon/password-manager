package importcsv

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/nicola-strappazzon/password-manager/internal/arguments"
	"github.com/nicola-strappazzon/password-manager/internal/card"
	"github.com/nicola-strappazzon/password-manager/internal/file"
	"github.com/nicola-strappazzon/password-manager/internal/git"
	"github.com/nicola-strappazzon/password-manager/internal/path"

	"github.com/spf13/cobra"
)

func NewCommand() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:          "import path/to/file.csv",
		Short:        "Import encrypted items from a CSV file created by pm export",
		Example:      "  pm import pm.csv\n",
		SilenceUsage: true,
		RunE:         RunCommand,
	}

	return
}

func RunCommand(cmd *cobra.Command, args []string) error {
	var csvPath = arguments.First(args)

	if csvPath == "" {
		return errors.New("A CSV file is required.")
	}

	f, err := os.Open(csvPath)
	if err != nil {
		return err
	}
	defer f.Close()

	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return err
	}

	if len(records) == 0 {
		return errors.New("The CSV file is empty.")
	}

	header := records[0]
	if err := card.CheckCSVHeader(header); err != nil {
		return err
	}

	// Check every row before saving anything, so a bad row leaves the store
	// untouched.
	cards := make([]card.Card, 0, len(records)-1)
	seen := map[string]bool{}
	for i, record := range records[1:] {
		line := i + 2

		c, pathCard, err := card.FromCSVRecord(header, record)
		if err != nil {
			return fmt.Errorf("Line %d: %w", line, err)
		}

		p := path.Path(pathCard)
		if pathCard == "" {
			return fmt.Errorf("Line %d: A path is required.", line)
		}
		if p.IsInvalid() || strings.HasSuffix(pathCard, "/") {
			return fmt.Errorf("Line %d: Invalid path %s. Use only letters, numbers, '-', '_', and '/'. The path must not end with '/'.", line, pathCard)
		}
		if seen[pathCard] {
			return fmt.Errorf("Line %d: Duplicate path %s.", line, pathCard)
		}
		if file.Exists(p.Full()) {
			return fmt.Errorf("Line %d: Item %s already exists.", line, pathCard)
		}
		seen[pathCard] = true

		c.Path = p.Full()
		cards = append(cards, c)
	}

	for _, c := range cards {
		if err := c.Save(); err != nil {
			return err
		}
	}

	cmd.Printf("Imported %d item(s) from %s.\n", len(cards), csvPath)

	return git.Commit(fmt.Sprintf("Import %d item(s) from %s", len(cards), file.Name(csvPath)))
}
