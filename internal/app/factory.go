package app

import (
	"fmt"
	"strings"

	factorypkg "github.com/mindspore-lab/mindspore-cli/internal/factory"
	"github.com/mindspore-lab/mindspore-cli/ui/model"
)

func (a *Application) enrichTaskWithFactory(description string, emit func(model.Event)) string {
	description = strings.TrimSpace(description)
	if description == "" {
		return description
	}
	if !factorypkg.LooksLikeAccuracyQuery(description) || len(a.factoryPatterns) == 0 {
		return description
	}

	matches := factorypkg.MatchDiagnosisPatterns(a.factoryPatterns, "accuracy", description, 3)
	if len(matches) == 0 {
		return description
	}

	var summaries []string
	for _, match := range matches {
		summaries = append(summaries, match.Summary())
	}
	if emit != nil {
		emit(model.Event{
			Type:    model.AgentBackgroundWork,
			Message: "Factory matched: " + strings.Join(summaries, ", "),
		})
	}
	return factorypkg.InjectMatches(description, matches)
}

func (a *Application) cmdFactory(args []string, raw string) {
	if len(args) == 0 {
		a.EventCh <- model.Event{
			Type:    model.AgentReply,
			Message: "Usage: /factory <status|why> [text]",
		}
		return
	}

	switch strings.ToLower(strings.TrimSpace(args[0])) {
	case "status":
		a.cmdFactoryStatus()
	case "why":
		query := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "why"))
		a.cmdFactoryWhy(query)
	default:
		a.EventCh <- model.Event{
			Type:    model.AgentReply,
			Message: fmt.Sprintf("Unknown /factory subcommand: %s", args[0]),
		}
	}
}

func (a *Application) cmdFactoryStatus() {
	msg := fmt.Sprintf(
		"Factory root: %s\nDiagnosis patterns loaded: %d",
		a.factoryRoot,
		len(a.factoryPatterns),
	)
	a.EventCh <- model.Event{Type: model.AgentReply, Message: msg}
}

func (a *Application) cmdFactoryWhy(query string) {
	query = strings.TrimSpace(query)
	if query == "" {
		a.EventCh <- model.Event{
			Type:    model.AgentReply,
			Message: "Usage: /factory why <text>",
		}
		return
	}
	if len(a.factoryPatterns) == 0 {
		a.EventCh <- model.Event{
			Type:    model.AgentReply,
			Message: "No factory diagnosis patterns loaded.",
		}
		return
	}

	symptom := ""
	if factorypkg.LooksLikeAccuracyQuery(query) {
		symptom = "accuracy"
	}
	matches := factorypkg.MatchDiagnosisPatterns(a.factoryPatterns, symptom, query, 5)
	if len(matches) == 0 {
		a.EventCh <- model.Event{
			Type:    model.AgentReply,
			Message: "No factory diagnosis pattern matched this query.",
		}
		return
	}

	var b strings.Builder
	b.WriteString("Factory matches:\n")
	for _, match := range matches {
		b.WriteString("- ")
		b.WriteString(match.Pattern.ID)
		b.WriteString(" [score=")
		b.WriteString(fmt.Sprintf("%d", match.Score))
		b.WriteString("]")
		if match.Pattern.Title != "" {
			b.WriteString(": ")
			b.WriteString(match.Pattern.Title)
		}
		if len(match.Reasons) > 0 {
			b.WriteString("\n  reason: ")
			b.WriteString(match.Reasons[0])
		}
		if len(match.Pattern.RequiredChecks) > 0 {
			b.WriteString("\n  first_check: ")
			b.WriteString(match.Pattern.RequiredChecks[0])
		}
		b.WriteString("\n")
	}

	a.EventCh <- model.Event{Type: model.AgentReply, Message: strings.TrimSpace(b.String())}
}
