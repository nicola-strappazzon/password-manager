package integration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nicola-strappazzon/password-manager/cli/export"
	"github.com/nicola-strappazzon/password-manager/cli/importcsv"
	"github.com/nicola-strappazzon/password-manager/internal/card"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/decryptor"
	"github.com/nicola-strappazzon/password-manager/internal/path"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testImport(t *testing.T) {
	t.Cleanup(func() { os.RemoveAll(config.GetPath("import-test")) })

	writeCSV := func(t *testing.T, content string) string {
		csvPath := filepath.Join(t.TempDir(), "import.csv")
		require.NoError(t, os.WriteFile(csvPath, []byte(content), 0600))
		return csvPath
	}

	t.Run("round-trip", func(t *testing.T) {
		original := card.Card{
			Username:       "john",
			Password:       "p4ss,with\"quotes",
			Notes:          "line one\nline two",
			OTP:            "246EOSQ2ORPTQRWS",
			MasterPassword: "master",
			Database:       card.Database{Engine: "postgres", Schema: "app"},
			Path:           path.Path("import-test/web").Full(),
		}
		original.AWS.Region = "eu-west-1"
		original.AWS.SecretAccessKey = "secret-access-key"
		original.Files.Add(card.File{Name: "front.png", Content: "aGVsbG8="})
		require.NoError(t, original.Save())

		csvPath := filepath.Join(t.TempDir(), "export.csv")
		_, _, err := run(export.NewCommand(), []string{"import-test", "-o", csvPath, "-p", testPassphrase})
		require.NoError(t, err)
		require.NoError(t, os.RemoveAll(config.GetPath("import-test")))

		stdout, stderr, err := run(importcsv.NewCommand(), []string{csvPath})
		assert.NoError(t, err)
		assert.Empty(t, stderr)
		assert.Equal(t, "Imported 1 item(s) from "+csvPath+".\n", stdout)

		imported, err := decryptor.Decrypt(testPassphrase, path.Path("import-test/web").Full())
		require.NoError(t, err)
		assert.Equal(t, original, imported)
	})

	t.Run("subset-of-columns", func(t *testing.T) {
		csvPath := writeCSV(t, "path,username,password\nimport-test/a,alice,secret-a\nimport-test/nested/b,bob,secret-b\n")

		stdout, _, err := run(importcsv.NewCommand(), []string{csvPath})
		assert.NoError(t, err)
		assert.Equal(t, "Imported 2 item(s) from "+csvPath+".\n", stdout)

		b, err := decryptor.Decrypt(testPassphrase, path.Path("import-test/nested/b").Full())
		require.NoError(t, err)
		assert.Equal(t, "bob", b.Username)
		assert.Equal(t, "secret-b", b.Password)
	})

	errorCases := []struct {
		name    string
		content string
		err     string
	}{
		{"missing-path-column", "username\njohn\n", "The CSV must have a path column."},
		{"unknown-column", "path,colour\nimport-test/x,blue\n", "Unknown column: colour"},
		{"empty-path", "path,username\n,john\n", "Line 2: A path is required."},
		{"invalid-path", "path,username\nimport-test/../x,john\n", "Line 2: Invalid path import-test/../x. Use only letters, numbers, '-', '_', and '/'. The path must not end with '/'."},
		{"duplicate-path", "path,username\nimport-test/x,john\nimport-test/x,jane\n", "Line 3: Duplicate path import-test/x."},
		{"existing-item", "path,username\nimport-test/x,john\nimport-test/a,jane\n", "Line 3: Item import-test/a already exists."},
		{"invalid-files", "path,files\nimport-test/x,not-json\n", "Line 2: Invalid files column: invalid character 'o' in literal null (expecting 'u')"},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, _, err := run(importcsv.NewCommand(), []string{writeCSV(t, tc.content)})
			assert.Empty(t, stdout)
			assert.EqualError(t, err, tc.err)
			assert.False(t, path.Path("import-test/x").IsFile(), "a failed import must not save any item")
		})
	}

	t.Run("no-file", func(t *testing.T) {
		_, _, err := run(importcsv.NewCommand(), []string{})
		assert.EqualError(t, err, "A CSV file is required.")
	})
}
