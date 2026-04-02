package ai

import (
	"context"
	"encoding/json"
	"net/http"

	"encore.app/ai/core"
	"encore.app/ai/flows"
	"encore.app/ai/tools"
	"github.com/coder/websocket"
)

// ChatWS is a WebSocket endpoint for chat. Messages use an envelope: { "event": "...", "payload": { ... } }.
//
// Client sends: event "chat", payload { "query": "...", "shop_id": "...", "history": [...] }.
// Server replies: event "text_chunk" (payload.text), then "done" (payload.tasks_completed) or "error" (payload.message).
//
//encore:api public raw method=GET path=/ai/chat/ws
func ChatWS(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // for development; use OriginPatterns in production
	})
	if err != nil {
		return
	}
	defer conn.Close(websocket.StatusInternalError, "")

	ctx := r.Context()
	conn.SetReadLimit(64 << 10)

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}

		var env Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			writeError(conn, ctx, "invalid envelope json")
			continue
		}

		switch env.Event {
		case EventPing:
			continue
		case EventChat:
			var payload ChatPayload
			if err := json.Unmarshal(env.Payload, &payload); err != nil {
				writeError(conn, ctx, "invalid chat payload")
				continue
			}
			if payload.Query == "" {
				writeError(conn, ctx, "query is required")
				continue
			}
			runChat(ctx, conn, payload)
		default:
			writeError(conn, ctx, "unknown event: "+env.Event)
		}
	}
}

func runChat(ctx context.Context, conn *websocket.Conn, payload ChatPayload) {
	if orchestratorFlow == nil {
		writeError(conn, ctx, "orchestrator not initialized")
		return
	}
	if payload.ShopID != "" {
		ctx = tools.WithShopID(ctx, payload.ShopID)
	}

	streamCh := orchestratorFlow.Stream(ctx, flows.OrchestratorInput{
		Query:       payload.Query,
		ShopID:      payload.ShopID,
		History:     chatTurnsToMessages(payload.History),
		PageContext: payload.PageContext,
	})

	tasksCompleted := 0
	for result, streamErr := range streamCh {
		if streamErr != nil {
			writeError(conn, ctx, streamErr.Error())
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
		env, err := EnvelopeTextChunk(result.Stream)
		if err != nil {
			continue
		}
		_ = writeEnvelope(conn, ctx, env)
	}

	doneEnv, _ := EnvelopeDone(tasksCompleted)
	_ = writeEnvelope(conn, ctx, doneEnv)
}

func chatTurnsToMessages(turns []ChatTurn) []core.Message {
	if len(turns) == 0 {
		return nil
	}
	out := make([]core.Message, 0, len(turns))
	for _, t := range turns {
		role := t.Role
		if role != "user" && role != "assistant" {
			role = "user"
		}
		if t.ImageIDs == nil {
			t.ImageIDs = []string{}
		}
		out = append(out, core.Message{Role: role, Content: t.Content, ImageIDs: t.ImageIDs})
	}
	return out
}

func writeEnvelope(conn *websocket.Conn, ctx context.Context, env Envelope) error {
	data, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return conn.Write(ctx, websocket.MessageText, data)
}

func writeError(conn *websocket.Conn, ctx context.Context, message string) {
	env, _ := EnvelopeError(message)
	_ = writeEnvelope(conn, ctx, env)
}
