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

// RouterInput — вход промпта роутера (Dotprompt).
type RouterInput struct {
	Query string `json:"query"`
}

// ImagePart — изображение для мультимодального ввода (как в .ai_old_temp): байты через media GetImageBytes, в LLM инлайном.
type ImagePart struct {
	MimeType string `json:"mime_type"`
	Data     string `json:"data"` // base64
}

// OrchestratorInput — вход стримингового флоу оркестратора.
type OrchestratorInput struct {
	Query       string            `json:"query"`
	History     []core.Message    `json:"history,omitempty"`
	ShopID      string            `json:"shop_id,omitempty"`      // контекст магазина для инструментов (create_product, update_theme и т.д.)
	ImageParts  []ImagePart       `json:"image_parts,omitempty"`  // инлайн-части изображений (резолв из image_ids на API через GetImageBytes)
	ImageIDs    []string          `json:"image_ids,omitempty"`    // media ID — подставлять в create_product/update_product image_ids
	PageContext *core.PageContext `json:"page_context,omitempty"` // контекст страницы (frontend)
}

// OrchestratorOutput — выход флоу (финальный результат после стрима).
type OrchestratorOutput struct {
	TasksCompleted int `json:"tasksCompleted"`
}

// GenkitRouter реализует core.Router через Genkit (JSON с задачами).
type GenkitRouter struct {
	G *genkit.Genkit
}

// extractJSONObject находит в тексте первый объект {...} (по парным скобкам) — на случай если модель добавила префикс типа "Here is the JSON: ".
func extractJSONObject(s string) string {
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

// Route возвращает список задач для агентов (через Dotprompt orchestrator-routing).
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
	jsonStr := extractJSONObject(raw)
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
	// Модель могла вернуть формат {"design": "задача"} вместо {"tasks": [...]} — приводим к tasks.
	if fixed := parseRouterResponseFallback(jsonStr, query); len(fixed.Tasks) > 0 {
		return fixed, nil
	}
	return &core.RoutingResult{Tasks: []core.AgentTask{{Agent: "general", Task: query}}}, nil
}

// parseRouterResponseFallback разбирает альтернативный формат: объект с ключами design/product/content/general и строковыми значениями (задача).
func parseRouterResponseFallback(jsonStr string, query string) *core.RoutingResult {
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

// OrchestratorFlow — стриминговый Genkit flow оркестратора (роутинг + агенты).
type OrchestratorFlow = *gcore.Flow[OrchestratorInput, OrchestratorOutput, string]

// ExecuteRoutedTasks выполняет список задач выбранными флоу (theme, product, shop-rag) через TaskRunner.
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

// DefineOrchestratorFlow создаёт стриминговый Genkit flow: роутинг + выполнение флоу (theme, product, shop-rag) через TaskRunner.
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
			return OrchestratorOutput{TasksCompleted: completed}, nil
		},
	)
}
