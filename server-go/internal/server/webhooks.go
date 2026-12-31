package server

import (
	"context"
	"database/sql"
	"errors"
	"log"

	"github.com/yetone/alma/server-go/internal/jsonx"
	"github.com/yetone/alma/server-go/internal/webhooks"
)

// webhookDeliver starts the work a webhook delivery asks for (Discord:
// Taichi94): a turn in the thread the trigger names.
func (s *Server) webhookDeliver() webhooks.Deliverer {
	return func(ctx context.Context, w webhooks.Work) (string, error) {
		t := w.Trigger
		if t.Target != webhooks.TargetThread {
			return "", errors.New("webhook target must be a thread")
		}
		db := s.DB()
		if db == nil {
			return "", errors.New("database not open")
		}
		thread, ok := readThreadSendRow(ctx, db, t.ThreadID)
		if !ok || thread == nil {
			return "", errors.New("thread " + t.ThreadID + " not found")
		}
		model, _ := s.automatedTurnModel(ctx, db, t.ThreadID, "Webhooks", t.Model, thread.model)
		if model == "" {
			model = t.Model
		}
		if model == "" {
			model, _ = thread.model.(string)
		}
		if model == "" {
			model = s.defaultChatModel(ctx, db)
		}
		if model == "" {
			return "", errors.New("no model configured")
		}
		if s.Threads == nil {
			return "", errors.New("threads service not running")
		}
		meta := jsonx.NewObject()
		meta.Set("webhook", t.Name)
		if w.Delivery != "" {
			meta.Set("webhookDelivery", w.Delivery)
		}
		frame := webhookTurnFrame(t.ThreadID, model, w.Text, meta)
		go func() {
			if s.Threads.Busy(t.ThreadID) {
				if served, _ := s.Threads.SteerSend(webhookSteerFrame(t.ThreadID, w.Text, meta)); served {
					return
				}
			}
			if _, sent, _ := s.Threads.StartTurn(t.ThreadID, frame); !sent {
				log.Printf("[Webhooks] %s: turn in %s not started", t.Name, t.ThreadID)
			}
		}()
		return t.ThreadID, nil
	}
}

func (s *Server) defaultChatModel(ctx context.Context, db *sql.DB) string {
	var raw string
	if err := db.QueryRowContext(ctx, `SELECT settings_data FROM app_settings WHERE id = 'default'`).Scan(&raw); err != nil {
		return ""
	}
	v, err := jsonx.Parse([]byte(raw))
	if err != nil {
		return ""
	}
	o, _ := jsonx.AsObject(v)
	chat, _ := jsonx.AsObject(o.Val("chat"))
	if chat == nil {
		return ""
	}
	m, _ := chat.Val("defaultModel").(string)
	return m
}

func webhookTurnFrame(threadID, model, text string, meta *jsonx.Object) []byte {
	part := jsonx.NewObject()
	part.Set("type", "text")
	part.Set("text", text)
	um := jsonx.NewObject()
	um.Set("role", "user")
	um.Set("parts", []any{part})
	data := jsonx.NewObject()
	data.Set("threadId", threadID)
	data.Set("model", model)
	data.Set("userMessage", um)
	data.Set("source", "webhook")
	if meta != nil {
		data.Set("userMessageMetadata", meta)
	}
	f := jsonx.NewObject()
	f.Set("type", "generate_response")
	f.Set("data", data)
	return jsonx.Marshal(f)
}

func webhookSteerFrame(threadID, text string, meta *jsonx.Object) []byte {
	part := jsonx.NewObject()
	part.Set("type", "text")
	part.Set("text", text)
	um := jsonx.NewObject()
	um.Set("role", "user")
	um.Set("parts", []any{part})
	data := jsonx.NewObject()
	data.Set("threadId", threadID)
	data.Set("userMessage", um)
	data.Set("source", "webhook")
	if meta != nil {
		data.Set("userMessageMetadata", meta)
	}
	f := jsonx.NewObject()
	f.Set("type", "steer_generation")
	f.Set("data", data)
	return jsonx.Marshal(f)
}
