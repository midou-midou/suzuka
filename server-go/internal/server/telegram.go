package server

import (
	"context"
	"strconv"
	"strings"

	"github.com/yetone/alma/server-go/internal/jsonx"
	"github.com/yetone/alma/server-go/internal/router"
	"github.com/yetone/alma/server-go/internal/telegram"
	"github.com/yetone/alma/server-go/internal/telegrambridge"
)

// telegramChildEnv tells Node (ALMA_GO_TELEGRAM_URL) that the Go server
// makes the Telegram bot's Bot API requests and runs its getUpdates poll
// (B19), and (ALMA_GO_TELEGRAM_BRAIN=1) that its MessageBridge hands the
// bot's messages to internal/telegrambridge. ALMA_NODE_TELEGRAM=1 sets
// neither: the whole bot stays in Node. With the bot Go's (G39,
// ALMA_GO_TELEGRAM_BOT=1) Node starts no TelegramBot at all. Exactly one
// process owns the bot, chosen here, at startup.
func telegramChildEnv(env []string, r *router.Registry, port int) []string {
	out := env[:0:0]
	for _, kv := range env {
		if !strings.HasPrefix(kv, "ALMA_GO_TELEGRAM_URL=") && !strings.HasPrefix(kv, telegrambridge.EnvBrain+"=") && !strings.HasPrefix(kv, telegrambridge.EnvBot+"=") {
			out = append(out, kv)
		}
	}
	if r.Enabled(telegram.Group) && telegrambridge.Enabled() {
		out = append(out, "ALMA_GO_TELEGRAM_URL=http://127.0.0.1:"+strconv.Itoa(port), telegrambridge.EnvBrain+"=1")
		if telegramBotInGo(r) {
			out = append(out, telegrambridge.EnvBot+"=1") // G39: Node makes no TelegramBot
		}
	}
	return out
}

// telegramBotInGo is whether the whole Telegram bot runs here (G39): its
// settings, poll and intake (telegrambridge/owned.go).
func telegramBotInGo(r *router.Registry) bool {
	return r.Enabled(telegram.Group) && telegrambridge.BotInGo()
}

func (s *Server) telegramBotGo() bool {
	return s.TelegramBrain != nil && s.Registry != nil && telegramBotInGo(s.Registry)
}

// chatSendTelegram is chatsend's Telegram hook (G40): the bot Go owns
// outright sends; ok=false is Node's.
func (s *Server) chatSendTelegram(ctx context.Context, req *jsonx.Object) (*jsonx.Object, bool) {
	if !s.telegramBotGo() {
		return nil, false
	}
	return s.TelegramBrain.ChatSend(ctx, req)
}
