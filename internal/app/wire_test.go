package app

import (
	"os"
	"path/filepath"
	"testing"

	misecligateway "github.com/TheFranconianCoder/steward/internal/adapters/gateway/misecli"
	"github.com/TheFranconianCoder/steward/internal/infrastructure/runner"
)

func TestResolveGitHubTokenUsesMiseTokenCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mise")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nprintf \" ghp_from_mise \\\\n\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STEWARD_MISE_BIN", path)
	t.Setenv("GITHUB_TOKEN", "ghp_env")

	token := resolveGitHubToken(misecligateway.New(runner.Exec{}))
	if token != "ghp_from_mise" {
		t.Fatalf("token = %q, want mise token", token)
	}
}

func TestResolveGitHubTokenFallsBackToGhCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mise")
	script := `#!/bin/sh
if [ "$1" = "token" ]; then
  echo "no GitHub token found" >&2
  exit 1
fi
if [ "$1" = "exec" ]; then
  printf " ghp_from_gh \n"
  exit 0
fi
exit 1
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STEWARD_MISE_BIN", path)
	t.Setenv("GITHUB_TOKEN", "")

	token := resolveGitHubToken(misecligateway.New(runner.Exec{}))
	if token != "ghp_from_gh" {
		t.Fatalf("token = %q, want gh token fallback", token)
	}
}

func TestResolveGitHubTokenFallsBackToEnvironment(t *testing.T) {
	t.Setenv("STEWARD_MISE_BIN", "")
	t.Setenv("MISE_GITHUB_TOKEN", "")
	t.Setenv("GITHUB_API_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", " ghp_env ")
	t.Setenv("GH_TOKEN", "")
	gw := misecligateway.New(runner.Exec{})
	gw.LookPath = func(string) (string, error) { return "", os.ErrNotExist }

	if token := resolveGitHubToken(gw); token != "ghp_env" {
		t.Fatalf("token = %q, want trimmed env token", token)
	}
}
