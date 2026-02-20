package flows

import (
	"context"
	"testing"

	"encore.app/ai/core"
)

// Интеграционный тест с реальным флоу: см. ai/orchestrator_test.go (TestOrchestratorFlow_RealRun).

// TestExecuteRoutedTasks_unit проверяет вызов раннеров (флоу) по списку задач (без LLM).
func TestExecuteRoutedTasks_unit(t *testing.T) {
	designRunner := &mockRunner{task: ""}
	fallbackRunner := &mockRunner{task: ""}
	router := &mockRouter{response: &core.RoutingResult{
		Tasks: []core.AgentTask{{Agent: "design", Task: "Сделать кнопку красной"}},
	}}
	routing, err := router.Route(context.Background(), "Сделай кнопку красной")
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	n, err := ExecuteRoutedTasks(context.Background(), "", routing.Tasks,
		map[string]TaskRunner{"design": designRunner, "general": fallbackRunner},
		fallbackRunner, func(ctx context.Context, chunk []byte) error { return nil }, nil, nil, nil)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if n != 1 {
		t.Errorf("expected 1 task completed, got %d", n)
	}
	if designRunner.task != "Сделать кнопку красной" {
		t.Errorf("expected design task %q, got %q", "Сделать кнопку красной", designRunner.task)
	}
}

type mockRunner struct {
	task string
}

func (m *mockRunner) Run(ctx context.Context, query string, shopID string, onToken core.StreamCallback, imageParts []ImagePart, imageIDs []string, history []core.Message) error {
	m.task = query
	return nil
}

type mockRouter struct {
	response *core.RoutingResult
}

func (m *mockRouter) Route(ctx context.Context, query string) (*core.RoutingResult, error) {
	if m.response != nil {
		return m.response, nil
	}
	return &core.RoutingResult{Tasks: []core.AgentTask{{Agent: "general", Task: query}}}, nil
}
