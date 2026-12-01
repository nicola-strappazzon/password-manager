package main

import (
	"os"

	"github.com/nicola-strappazzon/password-manager/cli"
)

func main() {
	if err := cli.Load().Execute(); err != nil {
		os.Exit(1)
	}
}
