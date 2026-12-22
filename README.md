# Password Manager

[![Test](https://github.com/nicola-strappazzon/password-manager/actions/workflows/test.yaml/badge.svg?branch=main)](https://github.com/nicola-strappazzon/password-manager/actions/workflows/test.yaml)
[![Latest Release](https://img.shields.io/github/release/nicola-strappazzon/password-manager)](https://github.com/nicola-strappazzon/password-manager/releases)

[Features](#features) • [Requirements](#requirements) • [Installation](#installation) • [Usage](#usage)

`pm` is a Unix-style password manager written in Go that securely stores your data using OpenPGP, supports hardware-backed keys such as YubiKey, and includes a built-in MCP server for integration with AI clients.

![Example](https://raw.githubusercontent.com/nicola-strappazzon/password-manager/master/assets/demo.gif)

> [!WARNING]
> This project is under active development and may be unstable. Use at your own risk.

## Features

- Simple Unix-style command line interface
- OpenPGP encryption (supports smartcards like YubiKey)
- Save sensitive data and files
- Password generation
- 2FA/OTP/TOTP support
- Clipboard integration
- QR code generation
- MCP server to use the store from AI clients

## Requirements

- [GnuPG](https://www.gnupg.org) (gpg) installed and available in your `PATH`
- An OpenPGP key pair (public + private key)
- Optional: a hardware security key (e.g. YubiKey) for smartcard support

## Installation

### macOS

Using [Homebrew](https://brew.sh/):

```bash
brew install nicola-strappazzon/tap/password-manager
```

The Homebrew cask automatically removes the macOS quarantine attribute from the
installed binary. No manual `xattr` command is needed. This applies only on macOS.

Homebrew installs the Bash completion file automatically.

### Linux

```bash
curl -sL https://github.com/nicola-strappazzon/password-manager/releases/latest/download/password-manager_linux_amd64.tar.gz | tar -xz
sudo mv pm /usr/local/bin/pm
mkdir -p ~/.local/share/bash-completion/completions
pm completion bash > ~/.local/share/bash-completion/completions/pm
```

For ARM64:

```bash
curl -sL https://github.com/nicola-strappazzon/password-manager/releases/latest/download/password-manager_linux_arm64.tar.gz | tar -xz
sudo mv pm /usr/local/bin/pm
mkdir -p ~/.local/share/bash-completion/completions
pm completion bash > ~/.local/share/bash-completion/completions/pm
```

### Using Go

```bash
go install github.com/nicola-strappazzon/password-manager/cmd/pm@latest
```

The `pm` binary is installed in `GOBIN` when set, or the `bin` directory under `GOPATH` (usually `~/go/bin`). Make sure this directory is in your `PATH`.

## Setup

Before using it, you must configure the application. You need to create an OpenPGP key pair. If you already have your own keys, you can use them as well.

```bash
pm setup
```

This command stores your OpenPGP recipient in `~/.password-manager/.gpg-id`.

## Usage

Using it is very simple. Here are some examples. If you have questions, you can run `pm help` for more details.

```bash
# List all items
pm ls

# Add a new item
pm add personal/github -f username -v john
pm add personal/github -f password

# Unlock the password store
pm unlock

# Show the password
pm show personal/github

# Show all fields
pm show personal/github -a

# Copy the password to clipboard
pm show personal/github -c

# Generate QR Code to share
pm show personal/github -q

# Generate an OTP code
pm otp personal/github

# Generate a random password
pm generate

# Remove an item
pm remove personal/github

# Export all items to a plain-text CSV file
pm export -o pm.csv

# Lock the password store
pm lock
```

While unlocked, commands do not ask for the passphrase. How long it lasts is
governed by gpg-agent (`default-cache-ttl` and `max-cache-ttl` in
`~/.gnupg/gpg-agent.conf`); a smartcard PIN stays cached until the card is
removed or `pm lock` is run.

## MCP server

`pm mcp` runs an [MCP](https://modelcontextprotocol.io) server over stdio with two tools:

- `list`: lists the cards and directories in the store. It never decrypts anything.
- `view`: returns selected fields of a card: `username`, `password`, `otp` (the current code, not the secret, and `expire` with the seconds it stays valid), `url` and `host`.

`view` never asks for the passphrase, so run `pm unlock` first. Register it in your MCP client:

```json
{
  "mcpServers": {
    "pm": {
      "command": "pm",
      "args": ["mcp"]
    }
  }
}
```

> [!WARNING]
> Values returned by `view`, including passwords and OTP codes, are sent to the MCP client.

## Release validation

The [Release Check workflow](.github/workflows/release-check.yml) validates the
GoReleaser configuration, builds a snapshot, and installs its generated cask in a
temporary Homebrew prefix on macOS. It checks that quarantine is removed and the
CLI starts successfully, without publishing a release or changing existing
Homebrew installations.
