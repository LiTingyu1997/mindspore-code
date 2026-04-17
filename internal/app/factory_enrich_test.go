package app

import (
	"path/filepath"
	"strings"
	"testing"

	factorypkg "github.com/mindspore-lab/mindspore-cli/internal/factory"
	"github.com/mindspore-lab/mindspore-cli/ui/model"
)

func TestEnrichTaskWithFactory(t *testing.T) {
	root := filepath.Join("..", "..", "incubating", "factory")
	patterns, err := factorypkg.LoadDiagnosisPatterns(root)
	if err != nil {
		t.Fatalf("load patterns: %v", err)
	}

	var emitted []model.Event
	app := &Application{
		factoryRoot:     root,
		factoryPatterns: patterns,
	}
	got := app.enrichTaskWithFactory(
		"Tan fp64 偶现精度问题，float64 case fails but float32 passes",
		func(ev model.Event) { emitted = append(emitted, ev) },
	)

	if !strings.Contains(got, "[Factory matched diagnosis patterns]") {
		t.Fatalf("expected injected factory block, got: %s", got)
	}
	if len(emitted) == 0 || emitted[0].Type != model.AgentBackgroundWork {
		t.Fatalf("expected AgentBackgroundWork emission, got %#v", emitted)
	}
}
