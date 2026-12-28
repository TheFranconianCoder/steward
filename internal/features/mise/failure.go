package mise

import (
	"regexp"
	"strings"
)

const (
	maxErrorChars  = 320
	maxOutputChars = 4000
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// conciseFailure reduces command output to one short, actionable error. Raw
// build/install logs stay out of the UI; callers can still inspect Output.
func conciseFailure(stdout, stderr string, err error) string {
	text := combinedOutput(stdout, stderr)
	if text == "" {
		if err != nil {
			return clipText(err.Error(), maxErrorChars)
		}

		return "unknown error"
	}
	if summary, ok := rateLimitSummary(text); ok {
		return summary
	}
	lines := failureLines(text)
	if len(lines) == 0 {
		if err != nil {
			return clipText(err.Error(), maxErrorChars)
		}

		return clipText(text, maxErrorChars)
	}

	return clipText(strings.Join(lines, "; "), maxErrorChars)
}

func limitedOutput(stdout, stderr string) string {
	return clipText(combinedOutput(stdout, stderr), maxOutputChars)
}

func rateLimitSummary(text string) (string, bool) {
	lower := strings.ToLower(text)
	if !strings.Contains(lower, "rate limit") &&
		!strings.Contains(lower, "too many requests") &&
		(!strings.Contains(lower, "403") || !strings.Contains(lower, "forbidden")) {
		return "", false
	}
	if strings.Contains(lower, "github") || strings.Contains(lower, "ghcr") || strings.Contains(lower, "api.github") {
		return githubRateLimitMessage(githubAuthState(text)), true
	}

	return "Rate limit reached. Retry later.", true
}

func githubAuthState(text string) string {
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(strings.ToLower(line))
		if !strings.HasPrefix(line, "github auth:") {
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(line, "github auth:"))
		if value == "yes" || value == "no" {
			return value
		}
	}

	return ""
}

func githubRateLimitMessage(auth string) string {
	switch auth {
	case "no":
		return "GitHub API rate limit reached (GitHub auth: no). Sign in with `gh auth login`, configure `github.credential_command`, or set GITHUB_TOKEN, then retry."
	case "yes":
		return "GitHub API rejected the request or rate limit was reached (GitHub auth: yes). Check the token with `mise token github` and the GitHub rate limits, then retry."
	default:
		return "GitHub API rate limit reached. Sign in with `gh auth login` or set GITHUB_TOKEN, then retry."
	}
}

func failureLines(text string) []string {
	cleaned := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(ansiPattern.ReplaceAllString(text, ""))
	var all []string
	var miseErrors []string
	for line := range strings.SplitSeq(cleaned, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		all = append(all, line)
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "mise error") || strings.HasPrefix(lower, "error:") {
			miseErrors = append(miseErrors, line)
		}
	}
	if len(miseErrors) > 0 {
		return tailUnique(miseErrors, 3)
	}
	var errors []string
	for _, line := range all {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "error") ||
			strings.Contains(lower, "fatal") ||
			strings.Contains(lower, "failed") ||
			strings.Contains(lower, "denied") ||
			strings.Contains(lower, "forbidden") ||
			strings.Contains(lower, "timeout") ||
			strings.Contains(lower, "cannot") ||
			strings.Contains(lower, "unable") {
			errors = append(errors, line)
		}
	}
	if len(errors) > 0 {
		return tailUnique(errors, 3)
	}

	return tailUnique(all, 2)
}

func tailUnique(lines []string, limit int) []string {
	seen := map[string]bool{}
	out := make([]string, 0, limit)
	for i := len(lines) - 1; i >= 0 && len(out) < limit; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" || seen[line] {
			continue
		}
		seen[line] = true
		out = append(out, line)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}

	return out
}

func clipText(text string, limit int) string {
	text = strings.TrimSpace(text)
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	if limit <= 1 {
		return string(runes[:limit])
	}

	return strings.TrimSpace(string(runes[:limit-1])) + "…"
}
