package updates

import (
	"strings"
	"testing"
)

func TestCompactProblemCollapsesRateLimit(t *testing.T) {
	got := compactProblem("mise outdated: HTTP 403 Forbidden: GitHub API rate limit exceeded\ngithub auth: yes\n" + strings.Repeat("noise\n", 100))
	if got != "GitHub API rejected the request or rate limit was reached (GitHub auth: yes). Check the token with `mise token github` and the GitHub rate limits, then retry." {
		t.Fatalf("got %q", got)
	}
}

func TestCompactProblemCapsLongText(t *testing.T) {
	got := compactProblem(strings.Repeat("word ", 300))
	if len([]rune(got)) > maxProblemChars {
		t.Fatalf("problem not capped: %d runes", len([]rune(got)))
	}
	if strings.Contains(got, "\n") {
		t.Fatalf("newlines not collapsed: %q", got)
	}
}
