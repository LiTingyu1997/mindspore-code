package factory

import (
	"path/filepath"
	"testing"
)

func TestLoadDiagnosisPatterns(t *testing.T) {
	root := filepath.Join("..", "..", "incubating", "factory")
	patterns, err := LoadDiagnosisPatterns(root)
	if err != nil {
		t.Fatalf("load diagnosis patterns: %v", err)
	}
	if len(patterns) < 5 {
		t.Fatalf("expected at least 5 diagnosis patterns, got %d", len(patterns))
	}
	if patterns[0].Kind != "diagnosis_pattern" {
		t.Fatalf("expected diagnosis_pattern kind, got %q", patterns[0].Kind)
	}
}
