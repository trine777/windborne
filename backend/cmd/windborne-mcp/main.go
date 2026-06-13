// windborne-mcp is the Windborne MCP server (stdio transport): it lets
// MCP clients (Cursor / Claude Desktop / any agent) submit forge
// orders, poll progress, download nail packages, upgrade existing
// nails and check the wallet, all over the public gateway surface.
//
// Configuration (env):
//
//	WINDBORNE_BASE_URL      gateway base URL (default https://windborneos.com)
//	WINDBORNE_PROVIDER_UID  login uid (email) — preferred, enables auto refresh
//	WINDBORNE_PASSWORD      login password
//	WINDBORNE_JWT           alternative: a pre-issued access token (15min TTL, no refresh)
//
// See backend/cmd/windborne-mcp/README.md for client wiring examples.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/windborne/backend/internal/mcp"
)

// version is stamped at release build time via
// -ldflags "-X main.version=<tag>" (scripts/build_mcp_release.sh);
// "dev" for plain `go build` / source builds.
var version = "dev"

func main() {
	// stdout is the protocol channel: all logging goes to stderr.
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	baseURL := os.Getenv("WINDBORNE_BASE_URL")
	if baseURL == "" {
		baseURL = "https://windborneos.com"
	}
	client := &mcp.Client{
		BaseURL:     baseURL,
		ProviderUID: os.Getenv("WINDBORNE_PROVIDER_UID"),
		Password:    os.Getenv("WINDBORNE_PASSWORD"),
		StaticJWT:   os.Getenv("WINDBORNE_JWT"),
	}
	if client.ProviderUID == "" && client.StaticJWT == "" {
		logger.Warn("no credentials configured; tools will fail until WINDBORNE_PROVIDER_UID/WINDBORNE_PASSWORD or WINDBORNE_JWT is set")
	}

	server := &mcp.Server{Tools: mcp.NewTools(client), Log: logger}
	logger.Info("windborne-mcp listening on stdio", "version", version, "base_url", baseURL)
	if err := server.Run(context.Background(), os.Stdin, os.Stdout); err != nil {
		logger.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
