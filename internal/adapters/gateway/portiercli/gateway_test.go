package portiercli

import (
	"context"
	"testing"

	"github.com/TheFranconianCoder/steward/internal/infrastructure/runner"
)

type fakeRunner struct {
	stdout string
	stderr string
	err    error
	name   string
	args   []string
}

func (f *fakeRunner) Run(_ context.Context, _ string, _ map[string]string, name string, args ...string) (runner.Result, error) {
	f.name = name
	f.args = args

	return runner.Result{Stdout: f.stdout, Stderr: f.stderr}, f.err
}

func TestVersionReadsInstalledPortier(t *testing.T) {
	fake := &fakeRunner{stdout: "0.1.0 (abcdef, 2026-12-25)\n"}
	gateway := &Gateway{
		Runner:   fake,
		LookPath: func(string) (string, error) { return "/usr/bin/portier", nil },
	}
	version, err := gateway.Version(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if version != "0.1.0" {
		t.Fatalf("version = %q, want 0.1.0", version)
	}
	if fake.name != "/usr/bin/portier" || len(fake.args) != 1 || fake.args[0] != "version" {
		t.Fatalf("unexpected command: %s %v", fake.name, fake.args)
	}
}
