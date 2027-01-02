package acphost

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"suzuka/apps/server-go/pkg/ai/jsjson"
	"suzuka/apps/server-go/internal/acpsession"
	"suzuka/apps/server-go/internal/httpx"
	"suzuka/apps/server-go/internal/nodebridge"
)

// Group is the router group that hands ACP turns and sessions to Go.
const Group = "acp"

// NodeBridgePath is Node's way into the Go-owned ACP sessions: its
// cleanupSession / cleanupAllSessions callers and the slash-commands
// endpoint.
const NodeBridgePath = "/__alma_go/acp-node"

// commandsWait and commandsPoll are the slash-commands endpoint's wait for a
// new session's available_commands_update.
var (
	commandsWait = 5 * time.Second
	commandsPoll = 100 * time.Millisecond
)

// ServeNode answers {op, ...} with {value} or {error}.
//
//	cleanup-thread {threadId}  acpSessionManager.cleanupSession
//	cleanup-all                acpSessionManager.cleanupAllSessions
//	commands {threadId, providerId, config, source}
//	                           GET /api/acp/:providerId/commands' session part
func (h *Host) ServeNode(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Op         string                   `json:"op"`
		ThreadID   string                   `json:"threadId"`
		ProviderID string                   `json:"providerId"`
		Config     nodebridge.TurnACPConfig `json:"config"`
		Source     string                   `json:"source"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.JSON(w, r, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	switch in.Op {
	case "cleanup-thread":
		h.mgr.CleanupThread(in.ThreadID)
		h.forgetThread(in.ThreadID)
		httpx.JSON(w, r, http.StatusOK, map[string]any{"value": true})
	case "cleanup-all":
		h.CleanupAll()
		httpx.JSON(w, r, http.StatusOK, map[string]any{"value": true})
	case "commands":
		cmds := h.Commands(context.WithoutCancel(r.Context()), in.ThreadID, in.ProviderID, in.Config, in.Source)
		httpx.JSON(w, r, http.StatusOK, map[string]any{"value": cmds})
	case "provider-commands":
		cmds := h.ProviderCommands(context.WithoutCancel(r.Context()), in.ProviderID, in.Config)
		httpx.JSON(w, r, http.StatusOK, map[string]any{"value": cmds})
	default:
		httpx.JSON(w, r, http.StatusBadRequest, map[string]any{"error": "unknown op " + in.Op})
	}
}

// CleanupAll stops every agent (app shutdown).
func (h *Host) CleanupAll() {
	h.mgr.CleanupAll()
	h.mu.Lock()
	clear(h.sources)
	clear(h.resets)
	clear(h.deniedThreads)
	clear(h.deniedIDs)
	clear(h.pins)
	clear(h.targets)
	h.mu.Unlock()
}

// Commands is the slash-commands endpoint's session part: a live thread session
// answers immediately; otherwise cached or live provider-level commands answer
// without spawning a cold process; if none are cached yet, the thread's session
// is initialized and waits up to commandsWait for available_commands_update.
func (h *Host) Commands(ctx context.Context, threadID, providerID string, c nodebridge.TurnACPConfig, source string) []acpsession.AvailableCommand {
	if cmds := h.mgr.AvailableCommands(threadID, providerID); len(cmds) > 0 {
		h.RecordProviderCommands(providerID, c.Command, cmds)
		return cmds
	}
	if cmds := h.cachedOrLiveProviderCommands(providerID, c.Command); len(cmds) > 0 {
		return cmds
	}
	needsInit := !h.mgr.Has(threadID, providerID)
	if needsInit {
		h.d.Log("[ACP] Creating session for commands request: thread=%s, provider=%s", threadID, providerID)
		m, err := h.session(threadID, providerID, c, source)
		if err != nil {
			h.d.Log("[ACP] Error creating session for commands: %v", err)
			return []acpsession.AvailableCommand{}
		}
		resp, err := m.InitSession(ctx, nil)
		if err != nil {
			h.d.Log("[ACP] Error initializing session for commands: %v", err)
		} else if cmds := sessionCommands(resp); len(cmds) > 0 {
			if s := h.mgr.Get(threadID, providerID); s != nil {
				h.mgr.SetAvailableCommands(s, cmds)
			}
		}
	}
	cmds := h.mgr.AvailableCommands(threadID, providerID)
	if len(cmds) > 0 || !needsInit {
		if cmds == nil {
			cmds = []acpsession.AvailableCommand{}
		}
		return cmds
	}
	got := make(chan []acpsession.AvailableCommand, 1)
	unsub := h.mgr.SubscribeCommands(threadID, providerID, func(c []acpsession.AvailableCommand) {
		select {
		case got <- c:
		default:
		}
	})
	defer unsub()
	tick := time.NewTicker(commandsPoll)
	defer tick.Stop()
	deadline := time.NewTimer(commandsWait)
	defer deadline.Stop()
	for {
		select {
		case c := <-got:
			if c == nil {
				c = []acpsession.AvailableCommand{}
			}
			return c
		case <-tick.C:
			if c := h.mgr.AvailableCommands(threadID, providerID); len(c) > 0 {
				return c
			}
		case <-deadline.C:
			h.d.Log("[ACP] Timeout waiting for commands")
			return []acpsession.AvailableCommand{}
		}
	}
}

// sessionCommands reads a session/new answer's availableCommands.
func sessionCommands(resp *jsjson.Object) []acpsession.AvailableCommand {
	if resp == nil {
		return nil
	}
	raw, ok := resp.Get("availableCommands")
	if !ok {
		return nil
	}
	if _, isArr := raw.([]any); !isArr {
		return nil
	}
	b, err := jsjson.Marshal(raw)
	if err != nil {
		return nil
	}
	var cmds []acpsession.AvailableCommand
	if json.Unmarshal(b, &cmds) != nil {
		return nil
	}
	return cmds
}
