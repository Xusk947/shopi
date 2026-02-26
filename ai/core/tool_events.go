package core

import "context"

// ToolEventSink receives tool start/result for streaming to the client (e.g. SSE tool_start/tool_result).
type ToolEventSink interface {
	ToolStart(name, input string)
	ToolResult(name, output string)
}

type toolSinkKey struct{}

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

// NotifyToolStart should be called at the start of a tool handler; no-op if no sink in ctx.
func NotifyToolStart(ctx context.Context, name, input string) {
	if s := GetToolSink(ctx); s != nil {
		s.ToolStart(name, input)
	}
}

// NotifyToolResult should be called after a tool handler returns; no-op if no sink in ctx.
func NotifyToolResult(ctx context.Context, name, output string) {
	if s := GetToolSink(ctx); s != nil {
		s.ToolResult(name, output)
	}
}
