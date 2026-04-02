package core

import "context"

// ToolEventSink receives tool start/result for streaming to the client (e.g. SSE tool_start/tool_result).
// Ctx may contain current agent (see WithCurrentAgent) for inclusion in the event.
type ToolEventSink interface {
	ToolStart(ctx context.Context, name, input string)
	ToolResult(ctx context.Context, name, output string)
}

// AgentStepSink receives "agent step" events (which agent is running and with what task) for UI.
type AgentStepSink interface {
	AgentStep(agent, task string)
}

type toolSinkKey struct{}
type agentStepSinkKey struct{}
type currentAgentKey struct{}

// WithToolSink attaches a sink to ctx. Tools read it and emit events when invoked.
func WithToolSink(ctx context.Context, sink ToolEventSink) context.Context {
	if sink == nil {
		return ctx
	}
	return context.WithValue(ctx, toolSinkKey{}, sink)
}

// GetToolSink returns the sink from ctx, or nil.
func GetToolSink(ctx context.Context) ToolEventSink {
	v := ctx.Value(toolSinkKey{})
	if v == nil {
		return nil
	}
	s, _ := v.(ToolEventSink)
	return s
}

// WithAgentStepSink attaches a sink for agent_step events (agent name + task description).
func WithAgentStepSink(ctx context.Context, sink AgentStepSink) context.Context {
	if sink == nil {
		return ctx
	}
	return context.WithValue(ctx, agentStepSinkKey{}, sink)
}

// GetAgentStepSink returns the agent step sink from ctx, or nil.
func GetAgentStepSink(ctx context.Context) AgentStepSink {
	v := ctx.Value(agentStepSinkKey{})
	if v == nil {
		return nil
	}
	s, _ := v.(AgentStepSink)
	return s
}

// WithCurrentAgent sets the active agent name in ctx (e.g. "design", "product", "general") for tool events.
func WithCurrentAgent(ctx context.Context, agent string) context.Context {
	return context.WithValue(ctx, currentAgentKey{}, agent)
}

// GetCurrentAgent returns the current agent from ctx, or "".
func GetCurrentAgent(ctx context.Context) string {
	v := ctx.Value(currentAgentKey{})
	if v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

// NotifyToolStart should be called at the start of a tool handler; no-op if no sink in ctx.
func NotifyToolStart(ctx context.Context, name, input string) {
	if s := GetToolSink(ctx); s != nil {
		s.ToolStart(ctx, name, input)
	}
}

// NotifyToolResult should be called after a tool handler returns; no-op if no sink in ctx.
func NotifyToolResult(ctx context.Context, name, output string) {
	if s := GetToolSink(ctx); s != nil {
		s.ToolResult(ctx, name, output)
	}
}
