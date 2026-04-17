package factory

import (
	"sort"
	"strings"
)

// MatchDiagnosisPatterns performs simple token-based matching for the given symptom.
func MatchDiagnosisPatterns(patterns []DiagnosisPattern, symptom, query string, topK int) []MatchResult {
	symptom = strings.TrimSpace(strings.ToLower(symptom))
	queryNorm := strings.ToLower(query)

	var matches []MatchResult
	for _, pattern := range patterns {
		if symptom != "" && strings.ToLower(pattern.Symptom) != symptom {
			continue
		}
		score, reasons := scorePattern(pattern, queryNorm)
		if score == 0 {
			continue
		}
		matches = append(matches, MatchResult{
			Pattern: pattern,
			Score:   score,
			Reasons: reasons,
		})
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score == matches[j].Score {
			return matches[i].Pattern.ID < matches[j].Pattern.ID
		}
		return matches[i].Score > matches[j].Score
	})
	if topK > 0 && len(matches) > topK {
		matches = matches[:topK]
	}
	return matches
}

func scorePattern(pattern DiagnosisPattern, query string) (int, []string) {
	score := 0
	var reasons []string

	addScore := func(needles []string, weight int, reason string) {
		for _, needle := range needles {
			needle = strings.ToLower(strings.TrimSpace(needle))
			if needle == "" {
				continue
			}
			if strings.Contains(query, needle) {
				score += weight
				reasons = append(reasons, reason+": "+needle)
				return
			}
		}
	}

	addScore(pattern.Tags, 1, "tag")
	addScore(pattern.Symptoms, 2, "symptom")
	addScore(pattern.StrongSignals, 4, "signal")
	addScore(pattern.WhenToUse, 2, "usage")

	if strings.Contains(query, strings.ToLower(pattern.ID)) {
		score += 3
		reasons = append(reasons, "id")
	}
	if strings.TrimSpace(pattern.Title) != "" && strings.Contains(query, strings.ToLower(pattern.Title)) {
		score += 3
		reasons = append(reasons, "title")
	}
	return score, reasons
}
