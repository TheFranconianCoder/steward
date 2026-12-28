package updates

import (
	"testing"
	"time"
)

func TestDueAndStateCount(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	if !Due(time.Time{}, now) {
		t.Fatal("zero last check must be due")
	}
	if !Due(now.Add(-6*time.Hour), now) {
		t.Fatal("exactly 6h must be due")
	}
	if Due(now.Add(-5*time.Hour), now) {
		t.Fatal("5h is not due")
	}
	if !Due(now.Add(-6*time.Hour-time.Second), now) {
		t.Fatal("6h+ must be due")
	}
	if got := NextDue(time.Time{}, now); !got.Equal(now) {
		t.Fatalf("next due for zero = %v, want now", got)
	}
	state := State{
		Outdated: []Outdated{{Name: "node", Latest: "24.1.0"}},
		Self:     SelfStatus{Available: true},
	}
	if state.UpdateCount() != 2 {
		t.Fatalf("count = %d, want 2", state.UpdateCount())
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v0.2.0", "0.1.0", 1},
		{"0.1.0", "v0.1.0", 0},
		{"0.1.0", "0.1.1", -1},
		{"1.0.0-rc1", "1.0.0", -1},
		{"2.0", "1.9.9", 1},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareVersions(%q,%q)=%d want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestReconciledUsesRunningVersion(t *testing.T) {
	state := State{Self: SelfStatus{
		ReleaseVerified: true,
		Current:         "0.2.0",
		Available:       true,
		Version:         "0.1.0",
	}}
	next := state.Reconciled("0.1.0")
	if next.Self.Current != "0.1.0" {
		t.Fatalf("current = %q", next.Self.Current)
	}
	if next.Self.ReleaseVerified {
		t.Fatal("persisted release version differs from running version")
	}
	if next.Self.Available {
		t.Fatal("available version must not be newer than running version")
	}
}
