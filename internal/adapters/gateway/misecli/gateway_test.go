package misecli

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/TheFranconianCoder/steward/internal/infrastructure/runner"
)

type fakeRunner struct {
	stdout  string
	args    []string
	env     map[string]string
	calls   []fakeRunnerCall
	handler func(args []string, env map[string]string) (runner.Result, error)
}

type fakeRunnerCall struct {
	args []string
	env  map[string]string
}

func (f *fakeRunner) Run(_ context.Context, _ string, env map[string]string, _ string, args ...string) (runner.Result, error) {
	f.args = append([]string{}, args...)
	f.env = env
	f.calls = append(f.calls, fakeRunnerCall{args: append([]string{}, args...), env: env})
	if f.handler != nil {
		return f.handler(args, env)
	}

	return runner.Result{Stdout: f.stdout}, nil
}

func TestGitHubTokenResolvesFromMise(t *testing.T) {
	r := &fakeRunner{stdout: " ghp_secret \n"}
	g := New(r)
	g.HomeDir = t.TempDir()
	setFakeMise(t)
	token, err := g.GitHubToken(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if token != "ghp_secret" {
		t.Fatalf("token = %q, want trimmed token", token)
	}
	if len(r.args) != 3 || r.args[0] != "token" || r.args[1] != "github" || r.args[2] != "--raw" {
		t.Fatalf("unexpected token args: %v", r.args)
	}
}

func TestGitHubTokenRejectsEmptyOutput(t *testing.T) {
	r := &fakeRunner{}
	g := New(r)
	g.HomeDir = t.TempDir()
	setFakeMise(t)
	if _, err := g.GitHubToken(context.Background()); err == nil {
		t.Fatal("expected error for empty token output")
	}
}

func TestOutdatedGlobalFreshUsesMirrorThenUpstreamForExcludedTools(t *testing.T) {
	r := &fakeRunner{}
	r.handler = func(args []string, env map[string]string) (runner.Result, error) {
		if hasArg(args, "settings") {
			return runner.Result{Stdout: `{"minimum_release_age_excludes":["tachograph","node"]}`}, nil
		}
		if env == nil {
			return runner.Result{Stdout: `{}`}, nil
		}
		if got := env["MISE_FETCH_REMOTE_VERSIONS_CACHE"]; got != "0" {
			t.Fatalf("fresh outdated cache env = %q, want 0", got)
		}
		if env["MISE_USE_VERSIONS_HOST"] == "false" {
			if !hasArg(args, "tachograph") || !hasArg(args, "node") {
				t.Fatalf("upstream check should name excluded tools: %v", args)
			}

			return runner.Result{Stdout: `{"tachograph":{"name":"tachograph","requested":"1.12.1","bump":"1.12.2","latest":"1.12.2"}}`}, nil
		}
		if _, ok := env["MISE_USE_VERSIONS_HOST"]; ok {
			t.Fatalf("mirror check should not override versions host: %v", env)
		}

		return runner.Result{Stdout: `{"tachograph":{"name":"tachograph","requested":"1.12.1","bump":"1.12.1","latest":"1.12.1"},"node":{"name":"node","requested":"24","bump":"24.1.0","latest":"24.1.0"}}`}, nil
	}
	g := New(r)
	g.HomeDir = t.TempDir()
	setFakeMise(t)
	out, err := g.OutdatedGlobalFresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 3 {
		t.Fatalf("fresh check calls = %d, want 3: %+v", len(r.calls), r.calls)
	}
	if len(out) != 2 || out[0].Name != "node" || out[1].Name != "tachograph" {
		t.Fatalf("unexpected merged output: %+v", out)
	}
	if out[0].Latest != "24.1.0" || out[1].Latest != "1.12.2" {
		t.Fatalf("upstream result did not override mirrored result: %+v", out)
	}
	if _, err := g.OutdatedGlobal(context.Background()); err != nil {
		t.Fatal(err)
	}
	if r.env != nil {
		t.Fatalf("cached outdated check should not override env: %v", r.env)
	}
}

func TestOutdatedGlobalFreshSkipsUpstreamWithoutExclusions(t *testing.T) {
	r := &fakeRunner{}
	r.handler = func(args []string, env map[string]string) (runner.Result, error) {
		if hasArg(args, "settings") {
			return runner.Result{Stdout: `{}`}, nil
		}
		if env["MISE_USE_VERSIONS_HOST"] == "false" {
			t.Fatal("upstream check should be skipped without exclusions")
		}

		return runner.Result{Stdout: `{"node":{"name":"node","requested":"24","latest":"24.1.0"}}`}, nil
	}
	g := New(r)
	g.HomeDir = t.TempDir()
	setFakeMise(t)
	out, err := g.OutdatedGlobalFresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 2 || len(out) != 1 || out[0].Name != "node" {
		t.Fatalf("unexpected fresh result: calls=%+v out=%+v", r.calls, out)
	}
}

func TestOutdatedGlobalParsesNullableCurrent(t *testing.T) {
	r := &fakeRunner{stdout: `{"node":{"name":"node","requested":"24","current":null,"bump":null,"latest":"24.1.0"},"jq":{"name":"jq","requested":"latest","current":"1.7","bump":null,"latest":"1.8","source":{"type":"mise.toml","path":"/home/me/.config/mise/config.toml"}}}`}
	g := New(r)
	g.HomeDir = t.TempDir()
	setFakeMise(t)
	out, err := g.OutdatedGlobal(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !hasArg(r.args, "--bump") || !hasArg(r.args, "-q") {
		t.Fatalf("outdated must use --bump -q: %v", r.args)
	}
	if len(out) != 2 || out[0].Name != "jq" || out[1].Name != "node" {
		t.Fatalf("unexpected sorted output: %+v", out)
	}
	if out[1].Current != nil || out[0].Current == nil || *out[0].Current != "1.7" {
		t.Fatalf("nullable current parsed wrong: %+v", out)
	}
}

func TestUpgradeArgsTargetSingleOrAll(t *testing.T) {
	r := &fakeRunner{}
	g := New(r)
	g.HomeDir = t.TempDir()
	setFakeMise(t)
	if _, err := g.Upgrade(context.Background(), "node"); err != nil {
		t.Fatal(err)
	}
	got := r.args
	if len(got) != 6 || got[0] != "up" || got[1] != "--global" || got[2] != "--yes" || got[3] != "--bump" || got[4] != "-q" || got[5] != "node" {
		t.Fatalf("unexpected args: %v", got)
	}
	if r.env["MISE_FETCH_REMOTE_VERSIONS_CACHE"] != "0" || r.env["MISE_USE_VERSIONS_HOST"] != "false" {
		t.Fatalf("upgrade should use fresh upstream env: %v", r.env)
	}
	if _, err := g.Upgrade(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if len(r.args) != 5 || !hasArg(r.args, "--bump") || !hasArg(r.args, "-q") || hasArg(r.args, "node") {
		t.Fatalf("all-upgrade should keep --bump -q without a tool: %v", r.args)
	}
}

func TestSetGitHubTokenInjectsEnvironment(t *testing.T) {
	r := &fakeRunner{}
	g := New(r)
	g.HomeDir = t.TempDir()
	setFakeMise(t)
	g.SetGitHubToken(" ghp_secret ")
	if _, err := g.Upgrade(context.Background(), "node"); err != nil {
		t.Fatal(err)
	}
	if r.env["MISE_GITHUB_TOKEN"] != "ghp_secret" || r.env["GITHUB_TOKEN"] != "ghp_secret" {
		t.Fatalf("token was not injected: %v", r.env)
	}
	if r.env["MISE_USE_VERSIONS_HOST"] != "false" || r.env["MISE_FETCH_REMOTE_VERSIONS_CACHE"] != "0" {
		t.Fatalf("caller env was lost: %v", r.env)
	}
}

func TestGitHubAuthTokenFallsBackToGh(t *testing.T) {
	r := &fakeRunner{}
	r.handler = func(args []string, _ map[string]string) (runner.Result, error) {
		if len(args) >= 5 && args[0] == "exec" && args[1] == "--" && args[2] == "gh" {
			return runner.Result{Stdout: " ghp_gh \n"}, nil
		}

		return runner.Result{}, os.ErrInvalid
	}
	g := New(r)
	g.HomeDir = t.TempDir()
	setFakeMise(t)
	token, err := g.GitHubAuthToken(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if token != "ghp_gh" {
		t.Fatalf("token = %q, want gh token", token)
	}
	if len(r.args) < 3 || r.args[0] != "exec" || r.args[1] != "--" || r.args[2] != "gh" {
		t.Fatalf("unexpected args: %v", r.args)
	}
}

func setFakeMise(t *testing.T) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "mise")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STEWARD_MISE_BIN", path)
}

func hasArg(args []string, want string) bool {
	return slices.Contains(args, want)
}
