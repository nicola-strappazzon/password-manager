package integration_test

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"testing"

	"github.com/nicola-strappazzon/password-manager/cli/add"
	"github.com/nicola-strappazzon/password-manager/cli/lock"
	"github.com/nicola-strappazzon/password-manager/cli/mcp"
	"github.com/nicola-strappazzon/password-manager/cli/unlock"
	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/openpgp"
	"github.com/nicola-strappazzon/password-manager/internal/path"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testMCP(t *testing.T) {
	t.Cleanup(func() { os.RemoveAll(config.GetPath("mcp")) })

	for _, field := range [][]string{
		{"username", "mcp-user"},
		{"password", "mcp-secret"},
		{"url", "https://example.com"},
		{"host", "db.example.com"},
		{"otp", "JBSWY3DPEHPK3PXP"},
	} {
		_, _, err := run(add.NewCommand(), []string{"mcp/github", "-f", field[0], "-v", field[1], "-p", testPassphrase})
		require.NoError(t, err)
	}
	_, _, err := run(add.NewCommand(), []string{"mcp/nootp", "-f", "password", "-v", "x", "-p", testPassphrase})
	require.NoError(t, err)

	ctx := context.Background()
	serverTransport, clientTransport := sdk.NewInMemoryTransports()
	_, err = mcp.NewServer().Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	session, err := sdk.NewClient(&sdk.Implementation{Name: "test"}, nil).Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { session.Close() })

	call := func(t *testing.T, name string, args map[string]any) (*sdk.CallToolResult, map[string]any) {
		t.Helper()
		res, err := session.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)
		var out map[string]any
		if res.StructuredContent != nil {
			raw, err := json.Marshal(res.StructuredContent)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(raw, &out))
		}
		return res, out
	}

	errorText := func(res *sdk.CallToolResult) string {
		if len(res.Content) == 0 {
			return ""
		}
		if text, ok := res.Content[0].(*sdk.TextContent); ok {
			return text.Text
		}
		return ""
	}

	t.Run("tools", func(t *testing.T) {
		res, err := session.ListTools(ctx, nil)
		require.NoError(t, err)
		var names []string
		for _, tool := range res.Tools {
			names = append(names, tool.Name)
		}
		assert.ElementsMatch(t, []string{"list", "view"}, names)
	})

	t.Run("locked", func(t *testing.T) {
		_, _, err := run(lock.NewCommand(), []string{})
		require.NoError(t, err)

		res, out := call(t, "list", map[string]any{"directory": "mcp"})
		assert.False(t, res.IsError)
		assert.Len(t, out["entries"], 2)

		res, _ = call(t, "view", map[string]any{"path": "mcp/github", "fields": []string{"username"}})
		assert.True(t, res.IsError)
		assert.Contains(t, errorText(res), "pm unlock")
	})

	_, _, err = run(unlock.NewCommand(), []string{"-p", testPassphrase})
	require.NoError(t, err)

	t.Run("view", func(t *testing.T) {
		res, out := call(t, "view", map[string]any{"path": "mcp/github", "fields": []string{"username", "password", "url", "host"}})
		require.False(t, res.IsError, errorText(res))
		assert.Equal(t, map[string]any{
			"username": "mcp-user",
			"password": "mcp-secret",
			"url":      "https://example.com",
			"host":     "db.example.com",
		}, out)
	})

	t.Run("view-otp-returns-code", func(t *testing.T) {
		res, out := call(t, "view", map[string]any{"path": "mcp/github", "fields": []string{"otp"}})
		require.False(t, res.IsError, errorText(res))
		assert.Regexp(t, regexp.MustCompile(`^\d{6}$`), out["otp"])
		assert.InDelta(t, 15, out["expire"], 15)
		assert.NotContains(t, errorText(res), "JBSWY3DPEHPK3PXP")
	})

	t.Run("view-otp-missing", func(t *testing.T) {
		res, _ := call(t, "view", map[string]any{"path": "mcp/nootp", "fields": []string{"otp"}})
		assert.True(t, res.IsError)
		assert.Contains(t, errorText(res), "does not have an OTP token")
	})

	t.Run("view-otp-malformed", func(t *testing.T) {
		content, err := openpgp.Encrypt("otp: \"invalid!!\"\n", testRecipient)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path.Path("mcp/badotp").Full(), content, 0600))

		res, _ := call(t, "view", map[string]any{"path": "mcp/badotp", "fields": []string{"otp"}})
		assert.True(t, res.IsError)
		assert.Contains(t, errorText(res), "The mcp/badotp card has an invalid OTP token:")
		assert.NotContains(t, errorText(res), "invalid!!")
	})

	t.Run("view-disallowed-field", func(t *testing.T) {
		res, _ := call(t, "view", map[string]any{"path": "mcp/github", "fields": []string{"notes"}})
		assert.True(t, res.IsError)
	})

	t.Run("view-no-fields", func(t *testing.T) {
		res, _ := call(t, "view", map[string]any{"path": "mcp/github", "fields": []string{}})
		assert.True(t, res.IsError)
	})

	t.Run("view-invalid-paths", func(t *testing.T) {
		for _, p := range []string{"mcp/missing", "mcp", "../mcp/github", "/etc/passwd", ".gpg-id"} {
			res, _ := call(t, "view", map[string]any{"path": p, "fields": []string{"username"}})
			assert.True(t, res.IsError, p)
			assert.Contains(t, errorText(res), "No such card", p)
		}
	})

	t.Run("view-invalid-card-keeps-server-running", func(t *testing.T) {
		content, err := openpgp.Encrypt("not: [valid", testRecipient)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path.Path("mcp/broken").Full(), content, 0600))

		res, _ := call(t, "view", map[string]any{"path": "mcp/broken", "fields": []string{"username"}})
		assert.True(t, res.IsError)
		assert.Contains(t, errorText(res), "is not valid")

		res, out := call(t, "view", map[string]any{"path": "mcp/github", "fields": []string{"username"}})
		require.False(t, res.IsError, errorText(res))
		assert.Equal(t, "mcp-user", out["username"])
	})

	t.Run("view-empty-file", func(t *testing.T) {
		require.NoError(t, os.WriteFile(path.Path("mcp/empty").Full(), nil, 0600))

		res, _ := call(t, "view", map[string]any{"path": "mcp/empty", "fields": []string{"username"}})
		assert.True(t, res.IsError)
		assert.Contains(t, errorText(res), "File is empty.")
	})

	t.Run("list-missing-directory", func(t *testing.T) {
		res, _ := call(t, "list", map[string]any{"directory": "nope"})
		assert.True(t, res.IsError)
	})
}
