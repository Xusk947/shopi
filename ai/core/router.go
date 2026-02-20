package core

import "context"

// AgentTask — одна задача для агента (результат роутинга).
type AgentTask struct {
	Agent string `json:"agent"`
	Task  string `json:"task"`
}

// RoutingResult — ответ оркестратора (список задач).
type RoutingResult struct {
	Tasks []AgentTask `json:"tasks"`
}

// Router определяет, каких агентов вызвать и с какими задачами.
type Router interface {
	Route(ctx context.Context, query string) (*RoutingResult, error)
}
