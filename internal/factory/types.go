package factory

// DiagnosisPattern captures a reusable diagnosis mode for symptom-first routing.
type DiagnosisPattern struct {
	Kind                string   `yaml:"kind"`
	ID                  string   `yaml:"id"`
	Title               string   `yaml:"title"`
	Symptom             string   `yaml:"symptom"`
	Severity            string   `yaml:"severity"`
	Tags                []string `yaml:"tags"`
	WhenToUse           []string `yaml:"when_to_use"`
	Symptoms            []string `yaml:"symptoms"`
	StrongSignals       []string `yaml:"strong_signals"`
	NonSignals          []string `yaml:"non_signals"`
	Description         string   `yaml:"description"`
	RequiredChecks      []string `yaml:"required_checks"`
	DoNot               []string `yaml:"do_not"`
	References          []string `yaml:"references"`
	RootCauseHypothesis struct {
		Primary      string   `yaml:"primary"`
		Alternatives []string `yaml:"alternatives"`
	} `yaml:"root_cause_hypothesis"`
}

// MatchResult is a scored pattern hit.
type MatchResult struct {
	Pattern DiagnosisPattern
	Score   int
	Reasons []string
}

// Summary renders a compact identifier for UI notices.
func (m MatchResult) Summary() string {
	return m.Pattern.ID + " [" + m.Pattern.Severity + "]"
}
