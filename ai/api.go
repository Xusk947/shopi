package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"encore.app/ai/core"
	"encore.app/ai/flows"
	"encore.app/ai/tools"
	"encore.app/auth"
	"encore.app/media"
	encauth "encore.dev/beta/auth"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/google/uuid"
)

var orchestratorFlow flows.OrchestratorFlow
var createShopFlow flows.CreateShopFlow

var secrets struct {
	GeminiAPIKey string // Google AI (Gemini) API key. Set via Encore: encore secret set --type dev,local,pr GeminiAPIKey
	EmbedderURL  string // Optional. Base URL of rust-embed-service (e.g. http://localhost:8080). Else use env EMBEDDER_URL.
}

// GeminiAPIKey returns the API key: Encore secret first, otherwise GEMINI_API_KEY / GOOGLE_API_KEY from env.
// Single source of truth for the service and tests.
func GeminiAPIKey() string {
	if secrets.GeminiAPIKey != "" {
		return secrets.GeminiAPIKey
	}
	if k := os.Getenv("GEMINI_API_KEY"); k != "" {
		return k
	}
	return os.Getenv("GOOGLE_API_KEY")
}

// BuildOrchestratorFlow is kept for backward compatibility with older code paths.
func BuildOrchestratorFlow(ctx context.Context, apiKey string) (flows.OrchestratorFlow, error) {
	// This function is no longer solely responsible for Genkit init.
	// It's effectively merged into initService.
	// We keep it as a placeholder for original design if needed, but it should be empty or removed.
	return nil, fmt.Errorf("BuildOrchestratorFlow is deprecated; Genkit init and flow definitions moved to initService")
}

func initService() (*Service, error) {
	if secrets.EmbedderURL != "" {
		os.Setenv("EMBEDDER_URL", secrets.EmbedderURL)
	}
	ctx := context.Background()

	// Determine prompt root as in BuildOrchestratorFlow
	var promptRoot string
	if _, filename, _, ok := runtime.Caller(0); ok {
		if d := filepath.Dir(filename); d != "" {
			if _, err := os.Stat(filepath.Join(d, "prompts")); err == nil {
				promptRoot = d
			}
		}
	}
	if promptRoot == "" {
		for _, root := range []string{".", "ai"} {
			if _, err := os.Stat(filepath.Join(root, "prompts")); err == nil {
				promptRoot = root
				break
			}
		}
	}
	if promptRoot == "" {
		promptRoot = "ai" // Fallback if no specific root found
	}

	// Initialize Genkit here to make the *genkit.Genkit instance available for evaluators
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{APIKey: GeminiAPIKey()}),
		genkit.WithDefaultModel("googleai/gemini-2.5-flash"),
		genkit.WithPromptFS(os.DirFS(promptRoot)),
	)

	// Now build the orchestrator flow using the initialized Genkit instance
	// This part is adapted from the original BuildOrchestratorFlow logic
	registerNomicEmbedder(g)
	agentTools := tools.RegisterAll(g)

	themeFlow := flows.DefineThemeFlow(g, agentTools.Design)
	productFlow := flows.DefineProductFlow(g, agentTools.Product)
	shopRAGFlow := flows.DefineShopRAGFlow(g)

	ragRunner := flows.ShopRAGFlowRunner(shopRAGFlow)
	runners := map[string]flows.TaskRunner{
		"design":  flows.ThemeFlowRunner(themeFlow),
		"product": flows.ProductFlowRunner(productFlow),
		"general": ragRunner,
	}
	router := &flows.GenkitRouter{G: g}

	createShopDeps := flows.CreateShopDeps{
		G:             g,
		AnalyzeIntent: flows.DefineAnalyzeIntentFlow(g),
		ShopName:      flows.DefineShopNameFlow(g),
		ShopPalette:   flows.DefineShopPaletteFlow(g),
		ShopFonts:     flows.DefineShopFontsFlow(g),
		FirstProduct:  flows.DefineFirstProductFlow(g),
	}
	createShopFlow = flows.DefineCreateShopFlow(createShopDeps)
	orchestratorFlow = flows.DefineOrchestratorFlow(g, router, runners, ragRunner)

	// Dedicated flow used to evaluate the router prompt.
	genkit.DefineFlow(g, "routerEvalFlow", func(ctx context.Context, input flows.RouterInput) (*core.RoutingResult, error) {
		return router.Route(ctx, input.Query)
	})

	return &Service{}, nil
}

//encore:service
type Service struct{}

// GenkitGetActiveRuntimes is a stub endpoint for the Genkit Developer UI.
// It answers /api/getActiveRuntimes with an empty list to avoid noisy 404 logs during `genkit start`.
//
//encore:api public raw method=GET path=/api/getActiveRuntimes
func GenkitGetActiveRuntimes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("[]"))
}

// StreamChat is a raw SSE endpoint for streaming model responses.
//
//encore:api public raw path=/ai/chat/stream
func StreamChat(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	query := r.URL.Query().Get("q")
	if query == "" {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", "query parameter 'q' is required")
		flusher.Flush()
		return
	}

	if orchestratorFlow == nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", "orchestrator flow not initialized")
		flusher.Flush()
		return
	}

	ctx := r.Context()
	if shopID := r.URL.Query().Get("shop_id"); shopID != "" {
		ctx = tools.WithShopID(ctx, shopID)
	}
	streamCh := orchestratorFlow.Stream(ctx, flows.OrchestratorInput{Query: query, ShopID: r.URL.Query().Get("shop_id")})

	for result, err := range streamCh {
		if err != nil {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
			flusher.Flush()
			return
		}
		if result == nil {
			continue
		}
		if result.Done {
			break
		}
		chunkStr := fmt.Sprintf("%q", result.Stream)
		fmt.Fprintf(w, "data: %s\n\n", chunkStr)
		flusher.Flush()
	}

	fmt.Fprintf(w, "event: done\ndata: {}\n\n")
	flusher.Flush()
}

// StreamChatInternalBody is the POST body for the internal stream endpoint (query, shop_id, history, image_ids).
type StreamChatInternalBody struct {
	Query       string            `json:"query"`
	ShopID      string            `json:"shop_id,omitempty"`
	History     []ChatTurn        `json:"history,omitempty"`
	ImageIDs    []string          `json:"image_ids,omitempty"`
	PageContext *core.PageContext `json:"page_context,omitempty"`
}

// StreamChatInternal is a raw SSE endpoint used by the chatbot service.
// It expects a JSON POST body and returns an SSE stream. In production, restrict it as needed (network policy or shared secret).
//
//encore:api public raw method=POST path=/internal/chat/stream
func StreamChatInternal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", jsonEscape("failed to read body"))
		flusher.Flush()
		return
	}
	var req StreamChatInternalBody
	if err := json.Unmarshal(body, &req); err != nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", jsonEscape("invalid json body"))
		flusher.Flush()
		return
	}
	if req.Query == "" {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", jsonEscape("query is required"))
		flusher.Flush()
		return
	}

	if orchestratorFlow == nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", jsonEscape("orchestrator flow not initialized"))
		flusher.Flush()
		return
	}

	ctx := r.Context()
	// Auth: chatbot passes Bearer token so tools (e.g. create_product) see the user
	if h := r.Header.Get("Authorization"); h != "" {
		if token := strings.TrimPrefix(strings.TrimSpace(h), "Bearer "); token != "" {
			if resp, err := auth.ValidateToken(ctx, &auth.ValidateTokenParams{Token: token}); err == nil {
				user, err := auth.GetUserByID(ctx, &auth.GetUserByIDParams{UserID: resp.UserID})
				if err == nil {
					ctx = encauth.WithContext(ctx, encauth.UID(resp.UserID), &auth.AuthData{User: user, Token: token})
				}
			}
		}
	}
	if req.ShopID != "" {
		if _, err := uuid.Parse(req.ShopID); err == nil {
			ctx = tools.WithShopID(ctx, req.ShopID)
		}
	}
	// Sink for tool_start/tool_result and agent_step so chatbot can forward them to the client
	sink := &streamToolSink{w: w, flusher: flusher}
	ctx = core.WithToolSink(ctx, sink)
	ctx = core.WithAgentStepSink(ctx, sink)
	// Run the flow with a context that is not canceled when the HTTP request is (e.g. client
	// disconnect or server read timeout). Otherwise tool calls like create_product_variant get
	// "context canceled" and the response is cut off.
	flowCtx := context.WithoutCancel(ctx)
	imageParts := resolveImageParts(ctx, req.ImageIDs)
	streamCh := orchestratorFlow.Stream(flowCtx, flows.OrchestratorInput{
		Query:       req.Query,
		ShopID:      req.ShopID,
		History:     chatTurnsToMessages(req.History),
		ImageParts:  imageParts,
		ImageIDs:    req.ImageIDs,
		PageContext: req.PageContext,
	})

	tasksCompleted := 0
	for result, streamErr := range streamCh {
		if streamErr != nil {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", jsonEscape(streamErr.Error()))
			flusher.Flush()
			return
		}
		if result == nil {
			continue
		}
		if result.Done {
			if result.Output.TasksCompleted > 0 {
				tasksCompleted = result.Output.TasksCompleted
			}
			break
		}
		chunkStr := fmt.Sprintf("%q", result.Stream)
		fmt.Fprintf(w, "event: text_chunk\ndata: %s\n\n", chunkStr)
		flusher.Flush()
	}

	fmt.Fprintf(w, "event: done\ndata: {\"tasks_completed\":%d}\n\n", tasksCompleted)
	flusher.Flush()
}

// StreamCreateShopBody -  body for POST /ai/create-shop/stream (create shop via chat; no shop_id yet).
type StreamCreateShopBody struct {
	Query    string     `json:"query"`
	History  []ChatTurn `json:"history,omitempty"`
	ImageIDs []string   `json:"image_ids,omitempty"`
}

// StreamCreateShop -  SSE endpoint for the create-shop chat. User describes the shop (and can attach images); AI assists and will create the shop once tools are wired.
//
//encore:api public raw method=POST path=/ai/create-shop/stream
func StreamCreateShop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", jsonEscape("failed to read body"))
		flusher.Flush()
		return
	}
	var req StreamCreateShopBody
	if err := json.Unmarshal(body, &req); err != nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", jsonEscape("invalid json body"))
		flusher.Flush()
		return
	}
	if req.Query == "" {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", jsonEscape("query is required"))
		flusher.Flush()
		return
	}

	if createShopFlow == nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", jsonEscape("create-shop flow not initialized"))
		flusher.Flush()
		return
	}

	ctx := r.Context()
	imageParts := resolveImageParts(ctx, req.ImageIDs)
	streamCh := createShopFlow.Stream(ctx, flows.CreateShopFlowInput{
		Query:      req.Query,
		History:    chatTurnsToMessages(req.History),
		ImageParts: imageParts,
		ImageIDs:   req.ImageIDs,
	})

	var doneOutput *flows.CreateShopFlowOutput
	for result, streamErr := range streamCh {
		if streamErr != nil {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", jsonEscape(streamErr.Error()))
			flusher.Flush()
			return
		}
		if result == nil {
			continue
		}
		if result.Done {
			doneOutput = &result.Output
			break
		}
		chunkStr := fmt.Sprintf("%q", result.Stream)
		fmt.Fprintf(w, "data: %s\n\n", chunkStr)
		flusher.Flush()
	}

	donePayload := map[string]string{}
	if doneOutput != nil && doneOutput.ShopID != "" {
		donePayload["shop_id"] = doneOutput.ShopID
		if doneOutput.Name != "" {
			donePayload["name"] = doneOutput.Name
		}
	}
	doneJSON, _ := json.Marshal(donePayload)
	fmt.Fprintf(w, "event: done\ndata: %s\n\n", doneJSON)
	flusher.Flush()
}

// jsonEscape escapes a string for use inside a JSON string (for SSE data).
func jsonEscape(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// streamToolSink implements core.ToolEventSink and core.AgentStepSink for SSE.
type streamToolSink struct {
	w       http.ResponseWriter
	flusher http.Flusher
}

func (s *streamToolSink) AgentStep(agent, task string) {
	payload := map[string]string{"agent": agent, "task": task}
	b, _ := json.Marshal(payload)
	fmt.Fprintf(s.w, "event: agent_step\ndata: %s\n\n", b)
	if s.flusher != nil {
		s.flusher.Flush()
	}
}

func (s *streamToolSink) ToolStart(ctx context.Context, name, input string) {
	payload := map[string]interface{}{"tool_name": name, "input": input}
	if agent := core.GetCurrentAgent(ctx); agent != "" {
		payload["agent_type"] = agent
	}
	b, _ := json.Marshal(payload)
	fmt.Fprintf(s.w, "event: tool_start\ndata: %s\n\n", b)
	if s.flusher != nil {
		s.flusher.Flush()
	}
}

func (s *streamToolSink) ToolResult(ctx context.Context, name, output string) {
	payload := map[string]string{"tool_name": name, "output": output}
	if agent := core.GetCurrentAgent(ctx); agent != "" {
		payload["agent_type"] = agent
	}
	b, _ := json.Marshal(payload)
	fmt.Fprintf(s.w, "event: tool_result\ndata: %s\n\n", b)
	if s.flusher != nil {
		s.flusher.Flush()
	}
}

const maxChatImagesPerMessage = 10

// maxBase64Bytes limits the base64 payload size to avoid sending overly large data to the model.
const maxBase64Bytes = 6 * 1024 * 1024 // ~6MB base64

// resolveImageParts loads image bytes via media.GetImageBytes and returns ImageParts for inline model input.
func resolveImageParts(ctx context.Context, imageIDs []string) []flows.ImagePart {
	if len(imageIDs) == 0 {
		return nil
	}
	if len(imageIDs) > maxChatImagesPerMessage {
		imageIDs = imageIDs[:maxChatImagesPerMessage]
	}
	var out []flows.ImagePart
	for _, id := range imageIDs {
		if id == "" {
			continue
		}
		if _, err := uuid.Parse(id); err != nil {
			continue
		}
		resp, err := media.GetImageBytes(ctx, id)
		if err != nil || resp == nil || resp.Data == "" {
			continue
		}
		if len(resp.Data) > maxBase64Bytes {
			continue
		}
		if !isValidBase64(resp.Data) {
			continue
		}
		mime := resp.MimeType
		if mime == "" {
			mime = "image/jpeg"
		}
		out = append(out, flows.ImagePart{MimeType: mime, Data: resp.Data})
	}
	return out
}

func isValidBase64(s string) bool {
	_, err := base64.StdEncoding.DecodeString(s)
	return err == nil
}
