package explorer

import (
	"fmt"
	"path"
	"strings"

	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/term"
	"github.com/nicola-strappazzon/password-manager/store"
)

func Directories() (dirs []string, err error) {
	entries, err := store.List(config.GetPath(""))
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.Directory {
			dirs = append(dirs, entry.Path+"/")
		}
	}
	return dirs, nil
}

func DirectoriesAndFiles() (list []string, err error) {
	entries, err := store.List(config.GetPath(""))
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		path := entry.Path
		if entry.Directory {
			path += "/"
		}
		list = append(list, path)
	}
	return list, nil
}

// PrintTree renders the directories and encrypted items under root as a tree.
// It uses store.List, so it shows exactly what the rest of pm considers part of
// the store, and only printed entries are taken into account for connectors.
func PrintTree(root string) (string, error) {
	entries, err := store.List(root)
	if err != nil {
		return "", err
	}

	// The last entry of each directory gets the closing connector. Track it by
	// index: a directory and an item can share a path ("z/" and "z.gpg").
	last := map[string]int{}
	for i, entry := range entries {
		last[path.Dir(entry.Path)] = i
	}

	var out strings.Builder
	out.WriteString(term.Bold("Password Store") + "\n")
	lastAtDepth := map[int]bool{}

	for i, entry := range entries {
		depth := strings.Count(entry.Path, "/")

		prefix := ""
		for i := range depth {
			if lastAtDepth[i] {
				prefix += "    "
			} else {
				prefix += "│   "
			}
		}

		isLast := last[path.Dir(entry.Path)] == i
		lastAtDepth[depth] = isLast

		connector := "├──"
		if isLast {
			connector = "└──"
		}

		name := entry.Name
		if entry.Directory {
			name = term.Bold(name)
		}

		fmt.Fprintf(&out, "%s%s %s\n", prefix, connector, name)
	}

	return out.String(), nil
}
