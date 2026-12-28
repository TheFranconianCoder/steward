package mise

import (
	"errors"
	"strings"
	"testing"
)

func TestConciseFailureSummarizesRateLimit(t *testing.T) {
	output := strings.Repeat("installing node...\n", 200) + "mise ERROR HTTP 403 Forbidden: GitHub API rate limit exceeded\ngithub auth: no\n"
	got := conciseFailure(output, "", errors.New("exit status 1"))
	if got != "GitHub API rate limit reached (GitHub auth: no). Sign in with `gh auth login`, configure `github.credential_command`, or set GITHUB_TOKEN, then retry." {
		t.Fatalf("got %q", got)
	}
}

func TestConciseFailureShowsAuthenticatedGitHubFailure(t *testing.T) {
	output := "mise ERROR HTTP 403 Forbidden: GitHub API rate limit exceeded\ngithub auth: yes\n"
	got := conciseFailure(output, "", errors.New("exit status 1"))
	if got != "GitHub API rejected the request or rate limit was reached (GitHub auth: yes). Check the token with `mise token github` and the GitHub rate limits, then retry." {
		t.Fatalf("got %q", got)
	}
}

func TestConciseFailureKeepsTailErrorLinesOnly(t *testing.T) {
	var lines []string
	for i := 0; i < 300; i++ {
		lines = append(lines, "compiling something long and noisy")
	}
	lines = append(lines,
		"mise ERROR failed to install node@24.1.0",
		"mise ERROR HTTP 404 Not Found: download failed",
	)
	got := conciseFailure(strings.Join(lines, "\n"), "", errors.New("exit status 1"))
	if strings.Contains(got, "compiling something long and noisy") {
		t.Fatalf("noise leaked into error: %q", got)
	}
	if !strings.Contains(got, "failed to install node@24.1.0") || !strings.Contains(got, "HTTP 404 Not Found") {
		t.Fatalf("missing meaningful error lines: %q", got)
	}
	if len([]rune(got)) > maxErrorChars {
		t.Fatalf("error too long: %d runes", len([]rune(got)))
	}
}

func TestLimitedOutputCapsLongOutput(t *testing.T) {
	got := limitedOutput(strings.Repeat("x", maxOutputChars*2), "")
	if len([]rune(got)) > maxOutputChars {
		t.Fatalf("output too long: %d runes", len([]rune(got)))
	}
}
