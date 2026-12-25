package fusiongate

import (
	"net/http"
	"os"
	"strings"
)

// The ChatGPT Codex backend validates CLI compatibility metadata separately
// from the OAuth bearer token. Keep the version configurable so deployments
// can follow an upstream minimum-version change without rebuilding FusionGate.
const defaultCodexCLIVersion = "0.153.4"
const defaultCodexClientIdentifier = "codex_cli_rs"

func codexCLIVersion() string {
	if value := strings.TrimSpace(os.Getenv("FUSIONGATE_CODEX_CLI_VERSION")); value != "" {
		return value
	}
	return defaultCodexCLIVersion
}

func setCodexClientHeaders(header http.Header) {
	version := codexCLIVersion()
	header.Set("originator", defaultCodexClientIdentifier)
	header.Set("User-Agent", defaultCodexClientIdentifier+"/"+version)
}
