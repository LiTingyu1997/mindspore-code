package factory

import "strings"

// InjectMatches appends a compact factory context block to the task text.
func InjectMatches(task string, matches []MatchResult) string {
	if strings.TrimSpace(task) == "" || len(matches) == 0 {
		return task
	}

	var b strings.Builder
	b.WriteString(task)
	b.WriteString("\n\n[Factory matched diagnosis patterns]\n")
	for _, match := range matches {
		b.WriteString("- ")
		b.WriteString(match.Pattern.ID)
		if match.Pattern.Title != "" {
			b.WriteString(": ")
			b.WriteString(match.Pattern.Title)
		}
		if len(match.Pattern.StrongSignals) > 0 {
			b.WriteString("\n  strong_signal: ")
			b.WriteString(match.Pattern.StrongSignals[0])
		}
		if len(match.Pattern.RequiredChecks) > 0 {
			b.WriteString("\n  first_check: ")
			b.WriteString(match.Pattern.RequiredChecks[0])
		}
		b.WriteString("\n")
	}
	b.WriteString("Use these as prior diagnosis hints, not as proof. Verify them with evidence.\n")
	return b.String()
}
