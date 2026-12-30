// Package updates contains the mise and Steward update state entity and the
// periodic update check use cases.
package updates

import (
	"strconv"
	"strings"
	"time"
)

// Interval is how often the background check runs.
const Interval = 6 * time.Hour

// ToolSource identifies the config file that requested an outdated tool.
type ToolSource struct {
	Type string
	Path string
}

// Outdated is one outdated mise tool entry stored in the update state.
type Outdated struct {
	Name      string
	Requested string
	Current   *string
	Bump      *string
	Latest    string
	Source    *ToolSource
}

// SelfStatus describes the running Steward binary and its update state.
type SelfStatus struct {
	ReleaseVerified bool
	Current         string
	Available       bool
	Version         string
	ReleaseURL      string
	Notes           string
	PublishedAt     string
	AssetName       string
	LastCheck       time.Time
	LastError       string
}

// State is persisted to the per-user state directory. LastCheck and LastError
// describe the mise tool check; Self carries its own check metadata.
type State struct {
	LastCheck time.Time
	Outdated  []Outdated
	Self      SelfStatus
	LastError string
}

// UpdateCount is the number of available updates (mise tools plus Steward).
func (s State) UpdateCount() int {
	count := len(s.Outdated)
	if s.Self.Available {
		count++
	}

	return count
}

// Reconciled returns the state with self-update fields evaluated against the
// running binary version.
func (s State) Reconciled(currentVersion string) State {
	out := s
	out.Self.Current = currentVersion
	out.Self.ReleaseVerified = s.Self.ReleaseVerified && CompareVersions(s.Self.Current, currentVersion) == 0
	if out.Self.Available && CompareVersions(out.Self.Version, currentVersion) <= 0 {
		out.Self.Available = false
	}

	return out
}

// Due reports whether a check should run now.
func Due(lastCheck, now time.Time) bool {
	if lastCheck.IsZero() {
		return true
	}

	return now.Sub(lastCheck) >= Interval
}

// NextDue returns the next scheduled background check time.
func NextDue(lastCheck, now time.Time) time.Time {
	if lastCheck.IsZero() {
		return now
	}

	return lastCheck.Add(Interval)
}

// CompareVersions compares two semantic version strings.
func CompareVersions(a, b string) int {
	amaj, amin, apatch, apre := parseVersion(a)
	bmaj, bmin, bpatch, bpre := parseVersion(b)
	for _, pair := range [][2]int{{amaj, bmaj}, {amin, bmin}, {apatch, bpatch}} {
		if pair[0] < pair[1] {
			return -1
		}
		if pair[0] > pair[1] {
			return 1
		}
	}
	if apre == bpre {
		return 0
	}
	if apre == "" {
		return 1
	}
	if bpre == "" {
		return -1
	}
	if apre < bpre {
		return -1
	}

	return 1
}

func parseVersion(value string) (int, int, int, string) {
	value = strings.TrimSpace(strings.TrimPrefix(value, "v"))
	core, pre, _ := strings.Cut(value, "-")
	core, _, _ = strings.Cut(core, "+")
	parts := strings.Split(core, ".")
	nums := [3]int{}
	for i := 0; i < len(parts) && i < 3; i++ {
		value, err := strconv.Atoi(parts[i])
		if err != nil {
			continue
		}
		nums[i] = value
	}

	return nums[0], nums[1], nums[2], pre
}
