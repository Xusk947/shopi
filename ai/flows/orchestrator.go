package flows

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"encore.app/ai/core"
	"encore.app/ai/tools"
	"encore.dev/rlog"
	"github.com/firebase/genkit/go/ai"
	gcore "github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

const flowName = "orchestrator"

const promptNameOrchestratorRouting = "orchestrator-routing"

// RouterInput is the input schema for the router prompt (Dotprompt).
type RouterInput struct {
	Query string `json:"query"`
}

// ImagePart is an image part for multimodal input: base64 bytes provided inline.
type ImagePart struct {
	MimeType string `json:"mime_type"`
	Data     string `json:"data"` // base64
}

// OrchestratorInput is the input to the streaming orchestrator flow.
type OrchestratorInput struct {
	Query       string            `json:"query"`
	History     []core.Message    `json:"history,omitempty"`
	ShopID      string            `json:"shop_id,omitempty"`      // shop context for tools (create_product, update_theme, etc.)
	ImageParts  []ImagePart       `json:"image_parts,omitempty"`  // inline image parts (resolved from image_ids by the API)
	ImageIDs    []string          `json:"image_ids,omitempty"`    // media IDs (passed through to tools like create_product/update_product)
	PageContext *core.PageContext `json:"page_context,omitempty"` // frontend page context
}

// OrchestratorOutput is the flow output (final result after streaming completes).
type OrchestratorOutput struct {
	TasksCompleted int              `json:"tasksCompleted"`
	Tasks          []core.AgentTask `json:"tasks,omitempty"` // For evaluation
}

// GenkitRouter implements core.Router using Genkit (JSON task list).
type GenkitRouter struct {
	G *genkit.Genkit
}

// ExtractJSONObject returns the first {...} object in the text (balanced braces), for cases where the model adds a prefix like "Here is the JSON:".
func ExtractJSONObject(s string) string {
	s = strings.TrimSpace(s)
	start := strings.Index(s, "{")
	if start < 0 {
		return ""
	}
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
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

// Route returns the list of agent tasks (via the orchestrator-routing Dotprompt).
func (r *GenkitRouter) Route(ctx context.Context, query string) (*core.RoutingResult, error) {
	prompt := genkit.LookupPrompt(r.G, promptNameOrchestratorRouting)
	if prompt == nil {
		rlog.Warn("orchestrator-routing prompt not found, using fallback")
		return &core.RoutingResult{Tasks: []core.AgentTask{{Agent: "general", Task: query}}}, nil
	}
	resp, err := prompt.Execute(ctx,
		ai.WithInput(map[string]any{"query": query}),
		ai.WithConfig(&genai.GenerateContentConfig{
			MaxOutputTokens: int32(core.MaxTokensRouter),
		}),
	)
	if err != nil {
		rlog.Warn("router prompt execute failed, using fallback", "error", err)
		return &core.RoutingResult{Tasks: []core.AgentTask{{Agent: "general", Task: query}}}, nil
	}
	raw := resp.Text()
	jsonStr := ExtractJSONObject(raw)
	if jsonStr == "" {
		rlog.Warn("router: no JSON object in response, using fallback", "raw", raw)
		return &core.RoutingResult{Tasks: []core.AgentTask{{Agent: "general", Task: query}}}, nil
	}
	var out core.RoutingResult
	if err := json.Unmarshal([]byte(jsonStr), &out); err != nil {
		rlog.Warn("router: JSON parse failed, using fallback", "error", err, "json", jsonStr)
		return &core.RoutingResult{Tasks: []core.AgentTask{{Agent: "general", Task: query}}}, nil
	}
	if len(out.Tasks) > 0 {
		return &out, nil
	}
	// The model might return {"design": "..."} instead of {"tasks": [...]} -  normalize to tasks.
	if fixed := ParseRouterResponseFallback(jsonStr, query); len(fixed.Tasks) > 0 {
		return fixed, nil
	}
	return &core.RoutingResult{Tasks: []core.AgentTask{{Agent: "general", Task: query}}}, nil
}

// ParseRouterResponseFallback parses an alternative format: an object with keys like design/product/general and string values (task).
func ParseRouterResponseFallback(jsonStr string, query string) *core.RoutingResult {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &m); err != nil {
		return nil
	}
	validAgents := map[string]bool{"design": true, "product": true, "general": true}
	var tasks []core.AgentTask
	for k, v := range m {
		if !validAgents[k] {
			continue
		}
		s, _ := v.(string)
		if s == "" {
			continue
		}
		tasks = append(tasks, core.AgentTask{Agent: k, Task: s})
	}
	if len(tasks) == 0 {
		return nil
	}
	return &core.RoutingResult{Tasks: tasks}
}

// OrchestratorFlow is the streaming Genkit flow (routing + task runners).
type OrchestratorFlow = *gcore.Flow[OrchestratorInput, OrchestratorOutput, string]

// ExecuteRoutedTasks runs the routed tasks using the selected runners (theme, product, shop-rag).
func ExecuteRoutedTasks(
	ctx context.Context,
	shopID string,
	tasks []core.AgentTask,
	runners map[string]TaskRunner,
	fallback TaskRunner,
	onToken core.StreamCallback,
	imageParts []ImagePart,
	imageIDs []string,
	history []core.Message,
	pageContext *core.PageContext,
) (completed int, err error) {
	for _, t := range tasks {
		ctx := core.WithCurrentAgent(ctx, t.Agent)
		if sink := core.GetAgentStepSink(ctx); sink != nil {
			sink.AgentStep(t.Agent, t.Task)
		}
		runner := runners[t.Agent]
		if runner == nil {
			rlog.Warn("runner not found, using fallback", "agent", t.Agent)
			runner = fallback
		}
		if err := runner.Run(ctx, t.Task, shopID, onToken, imageParts, imageIDs, history, pageContext); err != nil {
			return completed, err
		}
		completed++
		rlog.Info("flow task completed", "agent", t.Agent, "task", t.Task)
	}
	return completed, nil
}

// DefineOrchestratorFlow creates the streaming Genkit flow: routing + execution via TaskRunner.
func DefineOrchestratorFlow(
	g *genkit.Genkit,
	router core.Router,
	runners map[string]TaskRunner,
	fallback TaskRunner,
) OrchestratorFlow {
	return genkit.DefineStreamingFlow(g, flowName,
		func(ctx context.Context, input OrchestratorInput, sendChunk gcore.StreamCallback[string]) (OrchestratorOutput, error) {
			if input.ShopID != "" {
				ctx = tools.WithShopID(ctx, input.ShopID)
			}
			queryForRouter := input.Query
			nImages := len(input.ImageParts)
			if nImages == 0 {
				nImages = len(input.ImageIDs)
			}

			// Hints for router: images, page context, and last turns so "create another one" routes to product
			var hints []string
			if nImages > 0 {
				hints = append(hints, "images_attached:"+strconv.Itoa(nImages))
			}
			if input.PageContext != nil {
				ctxStr := "page_context:" + input.PageContext.Type
				if input.PageContext.Route != "" {
					ctxStr += ",route:" + input.PageContext.Route
				}
				if input.PageContext.ProductID != "" {
					ctxStr += ",product:" + input.PageContext.ProductID
				}
				hints = append(hints, ctxStr)
			}
			// Last 2–3 messages so router can use conversation context (e.g. "create another" after product creation → product)
			if len(input.History) > 0 {
				const maxHistoryChars = 600
				var buf strings.Builder
				start := len(input.History) - 3
				if start < 0 {
					start = 0
				}
				for i := start; i < len(input.History) && buf.Len() < maxHistoryChars; i++ {
					m := input.History[i]
					who := "user"
					if m.Role == "model" || m.Role == "assistant" {
						who = "assistant"
					}
					text := m.Content
					if len(text) > 250 {
						text = text[:250] + "..."
					}
					if buf.Len() > 0 {
						buf.WriteString(" | ")
					}
					buf.WriteString(who + ": " + text)
				}
				if buf.Len() > 0 {
					hints = append(hints, "recent:"+buf.String())
				}
			}
			if len(hints) > 0 {
				queryForRouter += "\n[" + strings.Join(hints, "; ") + "]"
			}

			routing, err := router.Route(ctx, queryForRouter)
			if err != nil {
				return OrchestratorOutput{}, err
			}
			if routing == nil || len(routing.Tasks) == 0 {
				routing = &core.RoutingResult{Tasks: []core.AgentTask{{Agent: "general", Task: input.Query}}}
			}

			rlog.Info("Orchestrator routed request", "query", input.Query, "tasks", routing.Tasks)

			onToken := func(ctx context.Context, chunk []byte) error {
				if sendChunk != nil && len(chunk) > 0 {
					return sendChunk(ctx, string(chunk))
				}
				return nil
			}

			completed, err := ExecuteRoutedTasks(ctx, input.ShopID, routing.Tasks, runners, fallback, onToken, input.ImageParts, input.ImageIDs, input.History, input.PageContext)
			if err != nil {
				return OrchestratorOutput{}, err
			}
			return OrchestratorOutput{TasksCompleted: completed, Tasks: routing.Tasks}, nil
		},
	)
}
