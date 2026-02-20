package ai

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/schema"
	"github.com/tmc/langchaingo/tools"
)

// fallbackAgent wraps an agent and when it returns ErrUnableToParseOutput (e.g. Gemini
// output Python-like tool calls instead of ReAct), tries to parse the raw output and
// return a synthetic action so the tool still runs.
type fallbackAgent struct {
	inner     agents.Agent
	toolNames []string
}

func newFallbackAgent(inner agents.Agent, agentTools []tools.Tool) agents.Agent {
	names := make([]string, len(agentTools))
	for i, t := range agentTools {
		names[i] = t.Name()
	}
	return &fallbackAgent{inner: inner, toolNames: names}
}

func (a *fallbackAgent) Plan(ctx context.Context, steps []schema.AgentStep, inputs map[string]string, options ...chains.ChainCallOption) ([]schema.AgentAction, *schema.AgentFinish, error) {
	actions, finish, err := a.inner.Plan(ctx, steps, inputs, options...)
	if err == nil {
		return actions, finish, nil
	}
	if !errors.Is(err, agents.ErrUnableToParseOutput) {
		return nil, nil, err
	}
	output := extractOutputFromParseError(err)
	tool, toolInput, ok := fallbackParseOutput(output, a.toolNames)
	if !ok {
		return nil, nil, err
	}
	return []schema.AgentAction{
		{Tool: tool, ToolInput: toolInput, Log: output},
	}, nil, nil
}

func (a *fallbackAgent) GetInputKeys() []string   { return a.inner.GetInputKeys() }
func (a *fallbackAgent) GetOutputKeys() []string { return a.inner.GetOutputKeys() }
func (a *fallbackAgent) GetTools() []tools.Tool  { return a.inner.GetTools() }

func extractOutputFromParseError(err error) string {
	const prefix = "unable to parse agent output: "
	s := err.Error()
	if idx := strings.Index(s, prefix); idx != -1 {
		return strings.TrimSpace(s[idx+len(prefix):])
	}
	return s
}

// fallbackParseOutput tries to find a tool call in model output that looks like
// "update_theme( shop_id=\"...\", colors={...} )" or "update_theme(\n  \"primary_color\": \"#FF8C00\"\n)"
// and returns (toolName, jsonInput, true). Otherwise returns ("", "", false).
func fallbackParseOutput(output string, toolNames []string) (tool string, jsonInput string, ok bool) {
	for _, name := range toolNames {
		idx := indexToolCall(output, name)
		if idx < 0 {
			continue
		}
		jsonStr := extractJSONFromOutput(output[idx:])
		if jsonStr != "" {
			jsonStr = normalizeThemeJSON(name, jsonStr)
			return name, jsonStr, true
		}
	}
	return "", "", false
}

// indexToolCall returns the start index of "toolName(" (case-insensitive) in s, or -1.
func indexToolCall(s, toolName string) int {
	lower := strings.ToLower(s)
	needle := strings.ToLower(toolName) + "("
	return strings.Index(lower, needle)
}

// extractJSONFromOutput finds the first {...} or {"key": ...} in s and returns it.
// Handles nested braces and strings. If the model wrote Python-style key="value",
// we try to convert to JSON (e.g. primary_color="#FF8C00" -> "primary_color":"#FF8C00").
func extractJSONFromOutput(s string) string {
	start := strings.Index(s, "{")
	if start == -1 {
		// Python-style: update_theme( primary_color="#FF8C00" ) -> build minimal JSON
		return extractPythonStyleArgs(s)
	}
	depth := 0
	inString := false
	var quote byte
	escape := false
	for i := start; i < len(s); i++ {
		c := s[i]
		if escape {
			escape = false
			continue
		}
		if c == '\\' && inString {
			escape = true
			continue
		}
		if inString {
			if c == quote {
				inString = false
			}
			continue
		}
		switch c {
		case '"', '\'':
			inString = true
			quote = c
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return ""
}

// extractPythonStyleArgs parses key="value" or key='value' or key: value and returns JSON object.
func extractPythonStyleArgs(s string) string {
	// Match primary_color="#FF8C00" or "primary":"#FF8C00" or colors={"primary":"#FF8C00"}
	// Simple approach: find "primary" or "primary_color" and a hex color.
	hexRe := regexp.MustCompile(`#([0-9A-Fa-f]{6}|[0-9A-Fa-f]{3})\b`)
	hexs := hexRe.FindAllString(s, -1)
	if len(hexs) == 0 {
		return ""
	}
	// Check for primary_color= or primary= or colors={"primary":...}
	keyRe := regexp.MustCompile(`(primary_color|primary|accent|background|text_color|text_muted_color)\s*[=:]\s*["']?(#[0-9A-Fa-f]{6})["']?`)
	matches := keyRe.FindAllStringSubmatch(s, -1)
	if len(matches) == 0 {
		// Single hex -> primary_color
		return `{"primary_color":"` + hexs[0] + `"}`
	}
	var pairs []string
	seen := make(map[string]bool)
	for _, m := range matches {
		if len(m) < 3 {
			continue
		}
		key := m[1]
		val := m[2]
		jsonKey := key
		if key == "primary" {
			jsonKey = "primary_color"
		} else if key == "accent" {
			jsonKey = "accent_color"
		} else if key == "background" {
			jsonKey = "background_color"
		} else if key == "text" {
			jsonKey = "text_color"
		} else if key == "text_muted" {
			jsonKey = "text_muted_color"
		}
		if seen[jsonKey] {
			continue
		}
		seen[jsonKey] = true
		pairs = append(pairs, `"`+jsonKey+`":"`+val+`"`)
	}
	if len(pairs) == 0 {
		return `{"primary_color":"` + hexs[0] + `"}`
	}
	return "{" + strings.Join(pairs, ",") + "}"
}

func normalizeThemeJSON(toolName, jsonStr string) string {
	if toolName != "update_theme" {
		return jsonStr
	}
	// Map common model keys to API keys
	replacements := []string{
		`"primary":`, `"primary_color":`,
		`"accent":`, `"accent_color":`,
		`"background":`, `"background_color":`,
		`"text":`, `"text_color":`,
		`"text_muted":`, `"text_muted_color":`,
	}
	for i := 0; i < len(replacements); i += 2 {
		jsonStr = strings.ReplaceAll(jsonStr, replacements[i], replacements[i+1])
	}
	return jsonStr
}
