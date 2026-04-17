package factory

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

// LoadDiagnosisPatterns loads diagnosis_pattern cards from the factory root.
func LoadDiagnosisPatterns(factoryRoot string) ([]DiagnosisPattern, error) {
	patternDir := filepath.Join(factoryRoot, "cards", "diagnosis_patterns")
	entries, err := os.ReadDir(patternDir)
	if err != nil {
		return nil, fmt.Errorf("read diagnosis pattern dir %q: %w", patternDir, err)
	}

	var patterns []DiagnosisPattern
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".yaml" {
			continue
		}
		path := filepath.Join(patternDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read diagnosis pattern %q: %w", path, err)
		}
		var pattern DiagnosisPattern
		if err := yaml.Unmarshal(data, &pattern); err != nil {
			return nil, fmt.Errorf("parse diagnosis pattern %q: %w", path, err)
		}
		if pattern.Kind != "diagnosis_pattern" || pattern.ID == "" {
			return nil, fmt.Errorf("invalid diagnosis pattern %q", path)
		}
		patterns = append(patterns, pattern)
	}

	sort.Slice(patterns, func(i, j int) bool {
		return patterns[i].ID < patterns[j].ID
	})
	return patterns, nil
}
