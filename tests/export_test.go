package integration_test

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nicola-strappazzon/password-manager/cli/export"
	"github.com/nicola-strappazzon/password-manager/internal/card"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/openpgp"
	"github.com/nicola-strappazzon/password-manager/internal/path"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testExport(t *testing.T) {
	web := card.Card{
		Username: "john",
		Password: "p4ss,with\"quotes",
		URL:      "https://example.com",
		Notes:    "line one\nline two",
		OTP:      "246EOSQ2ORPTQRWS",
		Database: card.Database{Engine: "postgres", Schema: "app"},
		Path:     path.Path("export-test/web").Full(),
	}
	web.AWS.Region = "eu-west-1"
	web.Files.Add(card.File{Name: "front.png", Content: "aGVsbG8="})
	require.NoError(t, web.Save())

	wifi := card.Card{SSID: "home", Password: "wifi-secret", Path: path.Path("export-test/nested/wifi").Full()}
	require.NoError(t, wifi.Save())

	t.Cleanup(func() { os.RemoveAll(config.GetPath("export-test")) })

	t.Run("to-file", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "export.csv")
		stdout, stderr, err := run(export.NewCommand(), []string{"export-test", "-o", outputPath, "-p", testPassphrase})
		assert.NoError(t, err)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "The CSV contains 2 item(s) in plain text.")

		info, err := os.Stat(outputPath)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0600), info.Mode().Perm())

		f, err := os.Open(outputPath)
		require.NoError(t, err)
		defer f.Close()
		records, err := csv.NewReader(f).ReadAll()
		require.NoError(t, err)
		require.Len(t, records, 3)

		header := records[0]
		assert.Equal(t, card.CSVHeader(), header)

		rows := map[string]map[string]string{}
		for _, record := range records[1:] {
			row := map[string]string{}
			for i, column := range header {
				row[column] = record[i]
			}
			rows[row["path"]] = row
		}

		assert.Equal(t, "john", rows["export-test/web"]["username"])
		assert.Equal(t, "p4ss,with\"quotes", rows["export-test/web"]["password"])
		assert.Equal(t, "line one\nline two", rows["export-test/web"]["notes"])
		assert.Equal(t, "246EOSQ2ORPTQRWS", rows["export-test/web"]["otp"])
		assert.Equal(t, "postgres", rows["export-test/web"]["database.engine"])
		assert.Equal(t, "app", rows["export-test/web"]["database.schema"])
		assert.Equal(t, "eu-west-1", rows["export-test/web"]["aws.region"])
		assert.Equal(t, `[{"Name":"front.png","Content":"aGVsbG8="}]`, rows["export-test/web"]["files"])

		assert.Equal(t, "home", rows["export-test/nested/wifi"]["ssid"])
		assert.Equal(t, "wifi-secret", rows["export-test/nested/wifi"]["password"])
		assert.Equal(t, "", rows["export-test/nested/wifi"]["files"])
	})

	t.Run("all-items", func(t *testing.T) {
		stdout, _, err := run(export.NewCommand(), []string{"-p", testPassphrase})
		assert.NoError(t, err)
		assert.Contains(t, stdout, "\nwork/github,")
		assert.Contains(t, stdout, "\nexport-test/web,")
		assert.Contains(t, stdout, "\nexport-test/nested/wifi,")
	})

	t.Run("to-stdout", func(t *testing.T) {
		stdout, stderr, err := run(export.NewCommand(), []string{"export-test/nested", "-p", testPassphrase})
		assert.NoError(t, err)
		assert.Contains(t, stderr, "The CSV contains 1 item(s) in plain text.")
		assert.True(t, strings.HasPrefix(stdout, strings.Join(card.CSVHeader(), ",")+"\n"))
		assert.Contains(t, stdout, "export-test/nested/wifi,")
		assert.NotContains(t, stdout, "export-test/web")
	})

	t.Run("no-such-directory", func(t *testing.T) {
		stdout, _, err := run(export.NewCommand(), []string{"does-not-exist", "-p", testPassphrase})
		assert.Empty(t, stdout)
		assert.EqualError(t, err, "No such directory.")
	})

	t.Run("invalid-encrypted-file", func(t *testing.T) {
		filePath := config.GetPath("export-test/broken.gpg")
		require.NoError(t, os.WriteFile(filePath, []byte("not an encrypted file"), 0600))
		t.Cleanup(func() { os.Remove(filePath) })

		_, _, err := run(export.NewCommand(), []string{"export-test", "-p", testPassphrase})
		require.Error(t, err)
		assert.Contains(t, err.Error(), `could not export "export-test/broken"`)
		assert.Contains(t, err.Error(), "gpg:")
	})

	t.Run("incorrect-passphrase", func(t *testing.T) {
		require.NoError(t, openpgp.Lock())
		_, _, err := run(export.NewCommand(), []string{"export-test/nested", "-p", "incorrect-passphrase"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), `could not export "export-test/nested/wifi"`)
		assert.Contains(t, err.Error(), "gpg:")
	})
}
