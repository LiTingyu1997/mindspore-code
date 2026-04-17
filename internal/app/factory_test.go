package app

import (
	"path/filepath"
	"strings"
	"testing"

	factorypkg "github.com/mindspore-lab/mindspore-cli/internal/factory"
	"github.com/mindspore-lab/mindspore-cli/ui/model"
)

func TestCmdFactoryStatus(t *testing.T) {
	app := &Application{EventCh: make(chan model.Event, 1)}
	root := filepath.Join("..", "..", "incubating", "factory")
	patterns, err := factorypkg.LoadDiagnosisPatterns(root)
	if err != nil {
		t.Fatalf("load patterns: %v", err)
	}
	app.factoryRoot = root
	app.factoryPatterns = patterns

	app.cmdFactory([]string{"status"}, "status")
	ev := <-app.EventCh
	if ev.Type != model.AgentReply {
		t.Fatalf("event type = %v, want %v", ev.Type, model.AgentReply)
	}
	if !strings.Contains(ev.Message, "Diagnosis patterns loaded") {
		t.Fatalf("unexpected status message: %s", ev.Message)
	}
}

func TestCmdFactoryWhy(t *testing.T) {
	app := &Application{EventCh: make(chan model.Event, 1)}
	root := filepath.Join("..", "..", "incubating", "factory")
	patterns, err := factorypkg.LoadDiagnosisPatterns(root)
	if err != nil {
		t.Fatalf("load patterns: %v", err)
	}
	app.factoryRoot = root
	app.factoryPatterns = patterns

	app.cmdFactory([]string{"why", "Tan"}, "why Tan fp64 偶现精度问题，float64 case fails but float32 passes")
	ev := <-app.EventCh
	if ev.Type != model.AgentReply {
		t.Fatalf("event type = %v, want %v", ev.Type, model.AgentReply)
	}
	if !strings.Contains(ev.Message, "accuracy-baseline-dtype-cast") {
		t.Fatalf("unexpected why message: %s", ev.Message)
	}
}
