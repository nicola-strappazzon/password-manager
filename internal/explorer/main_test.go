package explorer_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/explorer"
	"github.com/nicola-strappazzon/password-manager/internal/term"

	"github.com/stretchr/testify/assert"
)

func TestDirectoriesAndFiles(t *testing.T) {
	setupStore(t)
	items, err := explorer.DirectoriesAndFiles()

	assert.NoError(t, err)
	assert.Equal(t, []string{"personal/", "personal/site", "root"}, items)
}

func TestDirectories(t *testing.T) {
	setupStore(t)
	items, err := explorer.Directories()

	assert.NoError(t, err)
	assert.Equal(t, []string{"personal/"}, items)
}

func setupStore(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	if err := os.MkdirAll(config.GetPath("personal"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"personal/site.gpg", "root.gpg", ".hidden.gpg", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(config.GetPath(""), name), []byte("opaque ciphertext"), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPrintTree(t *testing.T) {
	setupStore(t)

	t.Run("plain", func(t *testing.T) {
		defer term.ForceColor(false)()

		out, err := explorer.PrintTree(config.GetPath(""))
		assert.NoError(t, err)
		assert.Equal(t, "Password Store\n├── personal\n│   └── site\n└── root\n", out)
	})

	t.Run("color", func(t *testing.T) {
		defer term.ForceColor(true)()

		out, err := explorer.PrintTree(config.GetPath(""))
		assert.NoError(t, err)
		assert.Equal(t, "\x1b[1;37mPassword Store\x1b[0m\n├── \x1b[1;37mpersonal\x1b[0m\n│   └── site\n└── root\n", out)
	})
}

func TestPrintTreeIgnoresHiddenSiblings(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	defer term.ForceColor(false)()

	// z.txt and zz.txt sort after the last visible entry of their folder and
	// must not affect the connectors.
	// "b" is both a directory and an item (they share the path "b") and sorts
	// last, so only the item may get the closing connector.
	for _, name := range []string{"a/b/item.gpg", "a/z.txt", "b/c.gpg", "b.gpg", "zz.txt", "Makefile", ".git/objects/x"} {
		full := filepath.Join(config.GetPath(""), name)
		if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}

	out, err := explorer.PrintTree(config.GetPath(""))
	assert.NoError(t, err)
	assert.Equal(t, "Password Store\n"+
		"├── a\n"+
		"│   └── b\n"+
		"│       └── item\n"+
		"├── b\n"+
		"│   └── c\n"+
		"└── b\n", out)
}
