package mcp

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/nicola-strappazzon/password-manager/cli/version"
	"github.com/nicola-strappazzon/password-manager/internal/card"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/openpgp"
	"github.com/nicola-strappazzon/password-manager/internal/path"
	"github.com/nicola-strappazzon/password-manager/store"

	"github.com/goccy/go-yaml"
	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pquerna/otp/totp"
	"github.com/spf13/cobra"
)

// otpPeriod is the TOTP time step in seconds used by totp.GenerateCode.
const otpPeriod = 30

// viewFields is the closed list of card fields the view tool can return.
var viewFields = []string{"username", "password", "otp", "url", "host"}

func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Run an MCP server for the password store",
		Long: "Run an MCP server over stdio with two tools:\n\n" +
			"  list  List the cards and directories in the password store.\n" +
			"  view  Show the username, password, OTP code, URL or host of a card.\n\n" +
			"The view tool never asks for the passphrase: run 'pm unlock' first.\n\n" +
			"Warning: values returned by view, including passwords and OTP codes,\n" +
			"are sent to the MCP client and the model it uses.",
		Example: "  pm mcp\n",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return NewServer().Run(cmd.Context(), &sdk.StdioTransport{})
		},
	}
}

type ListInput struct {
	Directory string `json:"directory,omitempty" jsonschema:"Optional directory to list, e.g. personal. Lists the whole store when empty."`
}

type ListOutput struct {
	Entries []store.Entry `json:"entries"`
}

type ViewInput struct {
	Path   string   `json:"path" jsonschema:"Card path relative to the store, e.g. personal/github."`
	Fields []string `json:"fields" jsonschema:"Fields to return. otp returns the current generated code, not the secret, plus otp_expires_in with the seconds it stays valid."`
}

type ViewOutput struct {
	Username *string `json:"username,omitempty"`
	Password *string `json:"password,omitempty"`
	OTP      *string `json:"otp,omitempty"`
	// OTPExpiresIn is the number of seconds the returned OTP code stays valid.
	OTPExpiresIn *int    `json:"otp_expires_in,omitempty"`
	URL          *string `json:"url,omitempty"`
	Host         *string `json:"host,omitempty"`
}

func NewServer() *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{Name: "pm", Version: version.VERSION}, nil)

	sdk.AddTool(server, &sdk.Tool{
		Name:        "list",
		Description: "List the cards and directories in the password store. Does not decrypt anything.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true},
	}, list)

	sdk.AddTool(server, &sdk.Tool{
		Name:        "view",
		Description: "Show selected fields of a card. Requires the password store to be unlocked with 'pm unlock'.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true},
		InputSchema: viewSchema(),
	}, view)

	return server
}

// viewSchema restricts fields to the allowed values so the SDK rejects
// anything else before the handler runs.
func viewSchema() *jsonschema.Schema {
	schema, err := jsonschema.For[ViewInput](nil)
	if err != nil {
		panic(err)
	}

	minItems := 1
	fields := schema.Properties["fields"]
	fields.MinItems = &minItems
	fields.Items.Enum = make([]any, len(viewFields))
	for i, field := range viewFields {
		fields.Items.Enum[i] = field
	}

	return schema
}

func list(ctx context.Context, req *sdk.CallToolRequest, in ListInput) (*sdk.CallToolResult, ListOutput, error) {
	entries, err := store.List(config.GetPath(""))
	if err != nil {
		return nil, ListOutput{}, err
	}

	directory := strings.Trim(in.Directory, "/")
	if directory == "" {
		return nil, ListOutput{Entries: entries}, nil
	}

	if !slices.ContainsFunc(entries, func(e store.Entry) bool { return e.Directory && e.Path == directory }) {
		return nil, ListOutput{}, fmt.Errorf("No such directory: %s", in.Directory)
	}

	out := ListOutput{Entries: make([]store.Entry, 0)}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Path, directory+"/") {
			out.Entries = append(out.Entries, entry)
		}
	}

	return nil, out, nil
}

func view(ctx context.Context, req *sdk.CallToolRequest, in ViewInput) (*sdk.CallToolResult, ViewOutput, error) {
	// Only accept paths listed by the store, which already excludes hidden
	// files, symlinks and anything outside it.
	entries, err := store.List(config.GetPath(""))
	if err != nil {
		return nil, ViewOutput{}, err
	}

	if !slices.ContainsFunc(entries, func(e store.Entry) bool { return !e.Directory && e.Path == in.Path }) {
		return nil, ViewOutput{}, fmt.Errorf("No such card: %s", in.Path)
	}

	p := path.Path(in.Path)
	if p.Size() == 0 {
		return nil, ViewOutput{}, errors.New("File is empty.")
	}

	keyID, err := openpgp.GetRecipientKeyID(p.Full())
	if err != nil {
		return nil, ViewOutput{}, err
	}

	belongs, err := openpgp.KeyBelongsToRecipient(keyID, config.GetRecipient())
	if err != nil {
		return nil, ViewOutput{}, err
	}
	if !belongs {
		return nil, ViewOutput{}, fmt.Errorf("This file is not encrypted for the configured recipient (%s).", config.GetRecipient())
	}

	content, err := openpgp.DecryptCached(p.Full())
	if err != nil {
		return nil, ViewOutput{}, errors.New("Could not decrypt the card. Run 'pm unlock' if the password store is locked.")
	}

	// Parse here instead of card.New, which exits the process on invalid
	// content and would take the whole server down.
	var c card.Card
	if err := yaml.Unmarshal([]byte(content), &c); err != nil {
		return nil, ViewOutput{}, fmt.Errorf("The %s card is not valid: %w", in.Path, err)
	}

	out := ViewOutput{}

	for _, field := range in.Fields {
		switch field {
		case "username":
			out.Username = &c.Username
		case "password":
			out.Password = &c.Password
		case "url":
			out.URL = &c.URL
		case "host":
			out.Host = &c.Host
		case "otp":
			if c.CheckOTP() {
				return nil, ViewOutput{}, fmt.Errorf("The %s card does not have an OTP token.", in.Path)
			}

			now := time.Now()
			code, err := totp.GenerateCode(c.OTP, now)
			if err != nil {
				return nil, ViewOutput{}, fmt.Errorf("Could not generate the OTP code: %w", err)
			}

			expiresIn := otpPeriod - int(now.Unix()%otpPeriod)
			out.OTP = &code
			out.OTPExpiresIn = &expiresIn
		}
	}

	return nil, out, nil
}
