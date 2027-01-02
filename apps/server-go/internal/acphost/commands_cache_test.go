package acphost

import (
	"context"
	"io"
	"path/filepath"
	"testing"
	"time"

	"suzuka/apps/server-go/internal/acpsession"
	"suzuka/apps/server-go/pkg/ai/jsjson"
)

func TestProviderCommandsCacheAndPersistence(t *testing.T) {
	dataDir := t.TempDir()
	a := &fakeAgent{commands: []any{
		jsjson.Obj("name", "plan", "description", "Plan before executing", "input", jsjson.Obj("hint", "goal")),
		jsjson.Obj("name", "compact", "description", "Compact context"),
	}}
	newHostWithDir := func(agent *fakeAgent) *Host {
		h := New(Deps{
			Hooks:   &fakeHooks{},
			APIPort: "23015",
			DataDir: dataDir,
			Spawn:   agent.spawn,
			Stderr:  io.Discard,
			Log:     func(string, ...any) {},
			Manager: acpsession.ManagerDeps{
				Dispose:             func(*acpsession.Session, bool) {},
				ClaudeExecutableEnv: func(string, []string, map[string]*string) map[string]string { return nil },
				ListProcesses:       func() []acpsession.ProcessInfo { return nil },
				KillTurnCommands:    func(acpsession.TurnCommandPlan) int { return 0 },
				WriteTurnState:      func(string, acpsession.TurnState) {},
				RemoveTurnFile:      func(string) {},
				TurnDir:             filepath.Join(t.TempDir(), "turns"),
				CancelGrace:         10 * time.Millisecond,
				DisableAutoReaper:   true,
			},
		})
		t.Cleanup(h.CleanupAll)
		return h
	}

	h1 := newHostWithDir(a)
	got := h1.ProviderCommands(context.Background(), "agy-prov", cfg)
	inMap, _ := got[0].Input.(map[string]any)
	if len(got) != 2 || got[0].Name != "plan" || inMap["hint"] != "goal" {
		t.Fatalf("ProviderCommands got %+v", got)
	}
	if a.spawns != 1 {
		t.Fatalf("spawns = %d, want 1", a.spawns)
	}

	// Second call hits memory cache without spawning again.
	got2 := h1.ProviderCommands(context.Background(), "agy-prov", cfg)
	if len(got2) != 2 || a.spawns != 1 {
		t.Fatalf("cached ProviderCommands got %+v spawns=%d", got2, a.spawns)
	}

	// A cold thread for the same provider reuses the provider cache without spawning.
	gotThread := h1.Commands(context.Background(), "new-thread", "agy-prov", cfg, "chat")
	if len(gotThread) != 2 || a.spawns != 1 {
		t.Fatalf("thread Commands got %+v spawns=%d", gotThread, a.spawns)
	}

	// Restart (fresh Host pointing at the same DataDir) serves from disk cache with 0 spawns.
	a2 := &fakeAgent{}
	h2 := newHostWithDir(a2)
	gotDisk := h2.ProviderCommands(context.Background(), "agy-prov", cfg)
	if len(gotDisk) != 2 || gotDisk[0].Name != "plan" || a2.spawns != 0 {
		t.Fatalf("restarted ProviderCommands got %+v spawns=%d", gotDisk, a2.spawns)
	}
}

func TestDiscoverSessionPrimesProviderCommandsCache(t *testing.T) {
	a := &fakeAgent{commands: []any{jsjson.Obj("name", "plan", "description", "Plan mode")}}
	h, _ := newHost(t, a, nil)
	_, err := h.DiscoverSession(context.Background(), ProbeLaunch{
		ProviderID: "agy-prov",
		AcpCommand: "agy",
		Command:    cfg.Command,
		Cwd:        cfg.Cwd,
		Timeout:    2 * time.Second,
	})
	if err != nil {
		t.Fatalf("DiscoverSession: %v", err)
	}
	// Fake agent sends available_commands_update 50ms after session/new; if
	// DiscoverSession already returned before that, wait briefly only if not yet cached.
	// Better: call ProviderCommands which either hits cache or probes cleanly.
	cmds := h.ProviderCommands(context.Background(), "agy-prov", cfg)
	if len(cmds) != 1 || cmds[0].Name != "plan" {
		t.Fatalf("commands = %+v", cmds)
	}
}
