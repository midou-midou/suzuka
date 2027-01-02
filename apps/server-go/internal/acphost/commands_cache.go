package acphost

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"suzuka/apps/server-go/internal/acpsession"
	"suzuka/apps/server-go/internal/nodebridge"
	"suzuka/apps/server-go/pkg/ai/acp"
	"suzuka/apps/server-go/pkg/ai/jsjson"
)

const providerCommandsCacheFile = "acp-commands-cache.json"

type cachedProviderCommands struct {
	Command   string                        `json:"command"`
	Commands  []acpsession.AvailableCommand `json:"commands"`
	UpdatedAt int64                         `json:"updatedAt"`
}

type providerCmdCache struct {
	mu      sync.Mutex
	path    string
	loaded  bool
	entries map[string]cachedProviderCommands
}

func newProviderCmdCache(dataDir string) *providerCmdCache {
	path := ""
	if dataDir != "" {
		path = filepath.Join(dataDir, providerCommandsCacheFile)
	}
	return &providerCmdCache{path: path, entries: map[string]cachedProviderCommands{}}
}

func (c *providerCmdCache) loadLocked() {
	if c.loaded {
		return
	}
	c.loaded = true
	if c.path == "" {
		return
	}
	b, err := os.ReadFile(c.path)
	if err != nil {
		return
	}
	var entries map[string]cachedProviderCommands
	if json.Unmarshal(b, &entries) != nil || entries == nil {
		return
	}
	c.entries = entries
}

func (c *providerCmdCache) get(providerID, command string) []acpsession.AvailableCommand {
	if providerID == "" {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loadLocked()
	e, ok := c.entries[providerID]
	if !ok || len(e.Commands) == 0 {
		return nil
	}
	if command != "" && e.Command != "" && e.Command != command {
		return nil
	}
	return append([]acpsession.AvailableCommand{}, e.Commands...)
}

func (c *providerCmdCache) set(providerID, command string, cmds []acpsession.AvailableCommand) {
	if providerID == "" || len(cmds) == 0 {
		return
	}
	c.mu.Lock()
	c.loadLocked()
	cp := append([]acpsession.AvailableCommand{}, cmds...)
	c.entries[providerID] = cachedProviderCommands{
		Command:   command,
		Commands:  cp,
		UpdatedAt: time.Now().UnixMilli(),
	}
	path := c.path
	var data []byte
	if path != "" {
		data, _ = json.MarshalIndent(c.entries, "", "  ")
	}
	c.mu.Unlock()
	if path == "" || len(data) == 0 {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}

type cmdProbeFlight struct {
	done chan struct{}
	cmds []acpsession.AvailableCommand
}

// RecordProviderCommands saves a provider's latest non-empty ACP slash commands
// into the host's in-memory and on-disk cache so new chats and restarted sessions
// can show them immediately.
func (h *Host) RecordProviderCommands(providerID, command string, cmds []acpsession.AvailableCommand) {
	if h == nil || h.cmdCache == nil || len(cmds) == 0 {
		return
	}
	h.cmdCache.set(providerID, command, cmds)
}

// CachedProviderCommands returns the last cached ACP slash commands for a provider
// matching command (or any command when empty).
func (h *Host) CachedProviderCommands(providerID, command string) []acpsession.AvailableCommand {
	if h == nil || h.cmdCache == nil {
		return nil
	}
	return h.cmdCache.get(providerID, command)
}

// cachedOrLiveProviderCommands checks the persistent provider cache first, then
// any currently live session for the same provider.
func (h *Host) cachedOrLiveProviderCommands(providerID, command string) []acpsession.AvailableCommand {
	if cmds := h.CachedProviderCommands(providerID, command); len(cmds) > 0 {
		return cmds
	}
	if h.mgr != nil {
		if cmds := h.mgr.ProviderAvailableCommands(providerID, command); len(cmds) > 0 {
			h.RecordProviderCommands(providerID, command, cmds)
			return cmds
		}
	}
	return nil
}

// ProviderCommands returns ACP slash commands for a provider without binding to
// a thread (e.g. a new chat draft). Cached or live-session commands answer
// immediately; otherwise a single-flight throwaway session probes the agent and
// disposes itself once commands arrive or commandsWait elapses.
func (h *Host) ProviderCommands(ctx context.Context, providerID string, c nodebridge.TurnACPConfig) []acpsession.AvailableCommand {
	if cmds := h.cachedOrLiveProviderCommands(providerID, c.Command); len(cmds) > 0 {
		return cmds
	}
	probeKey := providerID + "\x00" + c.Command
	h.mu.Lock()
	if f := h.cmdProbes[probeKey]; f != nil {
		h.mu.Unlock()
		select {
		case <-f.done:
			if f.cmds == nil {
				return []acpsession.AvailableCommand{}
			}
			return append([]acpsession.AvailableCommand{}, f.cmds...)
		case <-ctx.Done():
			return []acpsession.AvailableCommand{}
		}
	}
	f := &cmdProbeFlight{done: make(chan struct{})}
	h.cmdProbes[probeKey] = f
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.cmdProbes, probeKey)
		h.mu.Unlock()
		close(f.done)
	}()

	cmds := h.probeProviderCommands(ctx, providerID, c)
	if len(cmds) > 0 {
		h.RecordProviderCommands(providerID, c.Command, cmds)
		f.cmds = append([]acpsession.AvailableCommand{}, cmds...)
		return cmds
	}
	return []acpsession.AvailableCommand{}
}

func (h *Host) probeProviderCommands(ctx context.Context, providerID string, c nodebridge.TurnACPConfig) []acpsession.AvailableCommand {
	h.d.Log("[ACP] Probing slash commands for provider=%s command=%s", providerID, c.Command)
	env := h.mgr.LaunchEnv(c.Command, c.Args, c.APIProviderEnv)
	mcpServers := c.MCPServers
	if mcpServers == nil {
		mcpServers = []any{}
	}
	p := acp.NewProvider(acp.Settings{
		Command:      c.Command,
		Args:         c.Args,
		Env:          env,
		Session:      jsjson.Obj("cwd", c.Cwd, "mcpServers", mcpServers),
		AuthMethodID: c.AuthMethodID,
		Stderr:       h.d.Stderr,
		Spawn:        h.d.Spawn,
	})
	defer h.mgr.DisposeLoose(&acpsession.ModelAgent{Provider: p})

	got := make(chan []acpsession.AvailableCommand, 1)
	m := p.Call()
	m.SetSessionUpdateObserver(func(n *jsjson.Object) *jsjson.Object {
		if cmds := updateAvailableCommands(n); len(cmds) > 0 {
			select {
			case got <- cmds:
			default:
			}
		}
		return n
	})

	initTimeout := time.Duration(acpsession.AcpInitTimeoutMs("")) * time.Millisecond
	if initTimeout <= 0 || initTimeout > 30*time.Second {
		initTimeout = 30 * time.Second
	}
	initCtx, cancel := context.WithTimeout(ctx, initTimeout)
	defer cancel()
	resp, err := m.InitSession(initCtx, nil)
	if err != nil {
		h.d.Log("[ACP] Error probing commands for provider %s: %v", providerID, err)
		return nil
	}
	if cmds := sessionCommands(resp); len(cmds) > 0 {
		return cmds
	}
	select {
	case cmds := <-got:
		return cmds
	default:
	}

	timer := time.NewTimer(commandsWait)
	defer timer.Stop()
	select {
	case cmds := <-got:
		return cmds
	case <-timer.C:
		h.d.Log("[ACP] Timeout waiting for commands from provider %s", providerID)
		return nil
	case <-ctx.Done():
		return nil
	}
}

// updateAvailableCommands extracts availableCommands from a session/update
// notification when sessionUpdate == "available_commands_update".
func updateAvailableCommands(n *jsjson.Object) []acpsession.AvailableCommand {
	if n == nil {
		return nil
	}
	uVal, _ := n.Get("update")
	upd, _ := uVal.(*jsjson.Object)
	if upd == nil || upd.GetString("sessionUpdate") != "available_commands_update" {
		return nil
	}
	raw, ok := upd.Get("availableCommands")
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
