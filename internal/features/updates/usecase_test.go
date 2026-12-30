package updates

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeToolSource struct {
	installed   bool
	outdated    []Outdated
	err         error
	calls       int
	freshCalls  int
	lastFresh   bool
	lastFreshOK bool
}

func (f *fakeToolSource) Installed() bool { return f.installed }
func (f *fakeToolSource) OutdatedGlobal(_ context.Context, fresh bool) ([]Outdated, error) {
	f.calls++
	f.lastFresh = fresh
	f.lastFreshOK = true
	if fresh {
		f.freshCalls++
	}

	return f.outdated, f.err
}

type fakeReleases struct {
	info  *ReleaseInfo
	err   error
	calls int
}

func (f *fakeReleases) Check(ctx context.Context, _ string) (*ReleaseInfo, error) {
	f.calls++
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return f.info, f.err
}

type fakeVersions struct{ ok bool }

func (f fakeVersions) VersionExists(context.Context, string) bool { return f.ok }

type memoryStates struct {
	state State
	saves int
}

func (m *memoryStates) Load() State { return m.state }

func (m *memoryStates) Save(state State) error {
	m.state = state
	m.saves++

	return nil
}

func TestCheckCachesAndDetectsRelease(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	tools := &fakeToolSource{installed: true, outdated: []Outdated{{Name: "node", Requested: "24", Latest: "24.1.0"}}}
	releases := &fakeReleases{info: &ReleaseInfo{
		Version:     "0.2.0",
		Notes:       "changes",
		ReleaseURL:  "https://example.invalid/release",
		AssetName:   "steward-linux-amd64",
		PublishedAt: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
	}}
	states := &memoryStates{}
	uc := New(Dependencies{Tools: tools, Releases: releases, Versions: fakeVersions{ok: true}, States: states, Version: "0.1.0"})
	uc.Now = func() time.Time { return now }

	state, ran := uc.CheckIfDue(context.Background(), false)
	if !ran {
		t.Fatal("first check must run")
	}
	if state.LastError != "" {
		t.Fatalf("unexpected error: %s", state.LastError)
	}
	if len(state.Outdated) != 1 || state.Outdated[0].Name != "node" {
		t.Fatalf("outdated not parsed: %+v", state.Outdated)
	}
	if !state.Self.Available || state.Self.Version != "0.2.0" || state.Self.AssetName != "steward-linux-amd64" {
		t.Fatalf("release update not detected: %+v", state.Self)
	}
	if state.Self.ReleaseURL != "https://example.invalid/release" || state.Self.Notes != "changes" {
		t.Fatalf("release metadata missing: %+v", state.Self)
	}
	if state.Self.PublishedAt != "2026-12-24T00:00:00Z" {
		t.Fatalf("publishedAt = %q", state.Self.PublishedAt)
	}
	if !state.Self.ReleaseVerified {
		t.Fatalf("current version exists on GitHub and should be verified: %+v", state.Self)
	}
	if state.UpdateCount() != 2 {
		t.Fatalf("update count = %d, want 2", state.UpdateCount())
	}
	if states.saves != 1 {
		t.Fatalf("state saves = %d, want 1", states.saves)
	}

	// Move within the interval without network; cached state is returned.
	uc.Now = func() time.Time { return now.Add(time.Hour) }
	uc.Releases = nil
	uc.Versions = nil
	cached, ran := uc.CheckIfDue(context.Background(), false)
	if ran || cached.Self.Version != "0.2.0" || len(cached.Outdated) != 1 {
		t.Fatalf("cache not used: ran=%v state=%+v", ran, cached)
	}
	if tools.calls != 1 || releases.calls != 1 || tools.freshCalls != 0 {
		t.Fatalf("cached check must not call fresh sources: tools=%d releases=%d fresh=%d", tools.calls, releases.calls, tools.freshCalls)
	}
	uc.Tools = &fakeToolSource{installed: false}
	uc.Releases = &fakeReleases{err: errors.New("offline")}
	forced, ran := uc.CheckIfDue(context.Background(), true)
	if !ran || !strings.Contains(forced.LastError, "mise is not installed") || !strings.Contains(forced.Self.LastError, "offline") {
		t.Fatalf("forced check should run and report failures: ran=%v state=%+v", ran, forced)
	}
	tools = &fakeToolSource{installed: true}
	uc.Tools = tools
	uc.Releases = nil
	uc.Versions = nil
	uc.Now = func() time.Time { return now.Add(25 * time.Hour) }
	if _, ran := uc.CheckIfDue(context.Background(), true); !ran || !tools.lastFreshOK || !tools.lastFresh || tools.freshCalls != 1 {
		t.Fatalf("forced check must request fresh remote versions: ran=%v fresh=%d/%v", ran, tools.freshCalls, tools.lastFresh)
	}
}

func TestCheckCollectsErrors(t *testing.T) {
	states := &memoryStates{}
	releases := &fakeReleases{err: errors.New("release lookup failed")}
	uc := New(Dependencies{Tools: &fakeToolSource{installed: false}, Releases: releases, Versions: fakeVersions{}, States: states, Version: "0.1.0"})
	uc.Now = func() time.Time { return time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC) }

	state := uc.Check(context.Background(), false)
	if state.Outdated == nil || len(state.Outdated) != 0 {
		t.Fatalf("outdated should be an empty slice: %#v", state.Outdated)
	}
	if !strings.Contains(state.LastError, "mise is not installed") || !strings.Contains(state.Self.LastError, "release lookup failed") {
		t.Fatalf("errors not collected: tools=%q self=%q", state.LastError, state.Self.LastError)
	}
	if state.Self.Available || state.UpdateCount() != 0 {
		t.Fatalf("unexpected update state: %+v", state)
	}
}

type blockingToolSource struct{ installed bool }

func (b blockingToolSource) Installed() bool { return b.installed }
func (b blockingToolSource) OutdatedGlobal(ctx context.Context, _ bool) ([]Outdated, error) {
	<-ctx.Done()

	return nil, ctx.Err()
}

func TestCheckKeepsSelfStatusWhenToolsTimeOut(t *testing.T) {
	uc := New(Dependencies{
		Tools:    blockingToolSource{installed: true},
		Releases: &fakeReleases{info: &ReleaseInfo{Version: "0.2.0"}},
		Versions: fakeVersions{ok: true},
		States:   &memoryStates{},
		Version:  "0.1.0",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	state := uc.Check(ctx, true)
	if !state.Self.Available || state.Self.Version != "0.2.0" || !state.Self.ReleaseVerified {
		t.Fatalf("self status lost on tool timeout: %+v", state.Self)
	}
	if !strings.Contains(state.LastError, "context deadline exceeded") {
		t.Fatalf("tool timeout not reported: %q", state.LastError)
	}
}

func TestCheckToolsAndCheckSelfStayIndependent(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	tools := &fakeToolSource{installed: true, outdated: []Outdated{{Name: "node", Latest: "24.1.0"}}}
	releases := &fakeReleases{info: &ReleaseInfo{Version: "0.3.0"}}
	states := &memoryStates{}
	uc := New(Dependencies{
		Tools:    tools,
		Releases: releases,
		Versions: fakeVersions{ok: true},
		States:   states,
		Version:  "0.2.0",
	})
	uc.Now = func() time.Time { return now }

	state := uc.CheckTools(context.Background(), true)
	if releases.calls != 0 {
		t.Fatalf("tool check called release checker %d times", releases.calls)
	}
	if len(state.Outdated) != 1 || state.Self.Available {
		t.Fatalf("unexpected tool-only state: %+v", state)
	}
	if !state.LastCheck.Equal(now) || !state.Self.LastCheck.IsZero() {
		t.Fatalf("tool check timestamps: tools=%v self=%v", state.LastCheck, state.Self.LastCheck)
	}

	uc.Now = func() time.Time { return now.Add(time.Minute) }
	state = uc.CheckSelf(context.Background())
	if tools.calls != 1 {
		t.Fatalf("self check called tool source %d times", tools.calls)
	}
	if len(state.Outdated) != 1 || !state.Self.Available || state.Self.Version != "0.3.0" {
		t.Fatalf("unexpected self-only state: %+v", state)
	}
	if !state.LastCheck.Equal(now) || !state.Self.LastCheck.Equal(now.Add(time.Minute)) {
		t.Fatalf("independent timestamps: tools=%v self=%v", state.LastCheck, state.Self.LastCheck)
	}
}
