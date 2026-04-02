package core

import "context"

// AgentTask is a single task for an agent (routing result).
type AgentTask struct {
	Agent string `json:"agent"`
	Task  string `json:"task"`
}

// RoutingResult is the router output (task list).
type RoutingResult struct {
	Tasks []AgentTask `json:"tasks"`
}

// Router decides which agents to run and with which tasks.
type Router interface {
	Route(ctx context.Context, query string) (*RoutingResult, error)
}
