package factory

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMatchDiagnosisPatterns(t *testing.T) {
	root := filepath.Join("..", "..", "incubating", "factory")
	patterns, err := LoadDiagnosisPatterns(root)
	if err != nil {
		t.Fatalf("load diagnosis patterns: %v", err)
	}

	query := "Tan fp64 偶现精度问题，float64 case fails but float32 passes，怀疑测试标杆被转成float32"
	matches := MatchDiagnosisPatterns(patterns, "accuracy", query, 3)
	if len(matches) == 0 {
		t.Fatal("expected at least one match")
	}
	if matches[0].Pattern.ID != "accuracy-baseline-dtype-cast" {
		t.Fatalf("expected top match accuracy-baseline-dtype-cast, got %q", matches[0].Pattern.ID)
	}
}

func TestLooksLikeAccuracyQuery(t *testing.T) {
	if !LooksLikeAccuracyQuery("Tan fp64 偶现精度问题，allclose fail") {
		t.Fatal("expected accuracy query to be detected")
	}
	if LooksLikeAccuracyQuery("帮我列一下当前目录文件") {
		t.Fatal("did not expect generic query to be detected as accuracy")
	}
}

func TestInjectMatches(t *testing.T) {
	root := filepath.Join("..", "..", "incubating", "factory")
	patterns, err := LoadDiagnosisPatterns(root)
	if err != nil {
		t.Fatalf("load diagnosis patterns: %v", err)
	}
	matches := MatchDiagnosisPatterns(patterns, "accuracy", "Tan fp64 float64 case fails but float32 passes", 1)
	got := InjectMatches("请帮我分析这个精度问题", matches)
	if !strings.Contains(got, "[Factory matched diagnosis patterns]") {
		t.Fatal("expected factory context header")
	}
	if !strings.Contains(got, "accuracy-baseline-dtype-cast") {
		t.Fatal("expected matched pattern id in injected text")
	}
}
