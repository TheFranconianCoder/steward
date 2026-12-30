package filesystem

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheFranconianCoder/steward/internal/features/updates"
)

func TestUpdatesStateRepositoryRoundTripAndFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "updates.json")
	repo := NewUpdatesStateRepository(path)
	empty := repo.Load()
	if empty.Outdated == nil || len(empty.Outdated) != 0 || !empty.LastCheck.IsZero() {
		t.Fatalf("missing file should return empty state: %+v", empty)
	}
	current := "24.0.0"
	when := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	want := updates.State{
		LastCheck: when,
		Outdated: []updates.Outdated{{
			Name: "node", Requested: "24", Current: &current, Latest: "24.1.0",
			Source: &updates.ToolSource{Type: "mise.toml", Path: "/home/me/.config/mise/config.toml"},
		}},
		Self:      updates.SelfStatus{ReleaseVerified: true, Current: "0.1.0", Available: true, Version: "0.2.0", AssetName: "steward-linux-amd64", LastCheck: when.Add(time.Hour), LastError: "self check error"},
		LastError: "some error",
	}
	if err := repo.Save(want); err != nil {
		t.Fatal(err)
	}
	got := repo.Load()
	if !got.LastCheck.Equal(when) || got.LastError != want.LastError || len(got.Outdated) != 1 {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
	if got.Outdated[0].Name != "node" || got.Outdated[0].Current == nil || *got.Outdated[0].Current != "24.0.0" || got.Outdated[0].Source == nil || got.Outdated[0].Source.Path != "/home/me/.config/mise/config.toml" {
		t.Fatalf("outdated roundtrip mismatch: %+v", got.Outdated[0])
	}
	if got.Self != want.Self {
		t.Fatalf("self mismatch: %+v", got.Self)
	}
	if err := os.WriteFile(path, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if fallback := repo.Load(); fallback.Outdated == nil || len(fallback.Outdated) != 0 {
		t.Fatalf("corrupt file should return empty state: %+v", fallback)
	}
}
