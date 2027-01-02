package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"suzuka/apps/desktop/internal/api"
)

func TestTkSlashNewChatLoadsProviderACPCommandsAndRetriesEmpty(t *testing.T) {
	var providerCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/plugins/commands":
			_ = json.NewEncoder(w).Encode([]any{})
		case "/api/providers/agy/acp-commands":
			n := providerCalls.Add(1)
			if n == 1 {
				// Simulate cold timeout returning empty on first attempt.
				_ = json.NewEncoder(w).Encode(map[string]any{"commands": []any{}, "providerId": "agy"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"commands":   []map[string]any{{"name": "plan", "description": "Plan mode"}},
				"providerId": "agy",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	var mu sync.Mutex
	done := make(chan struct{}, 16)
	a := &App{
		ctx:        context.Background(),
		client:     api.NewClient(srv.URL),
		draft:      map[string]string{},
		states:     map[string]*threadState{},
		draftModel: "agy:gemini-neon",
	}
	a.cmpInit()
	a.cmp.models = []api.CmpModel{{ID: "gemini-neon", ProviderID: "agy", ProviderType: "acp", Name: "Gemini Neon"}}
	a.post = func(fn func()) {
		mu.Lock()
		fn()
		mu.Unlock()
		select {
		case done <- struct{}{}:
		default:
		}
	}

	if got := a.tkACPProvider(""); got != "agy" {
		t.Fatalf("tkACPProvider(\"\") = %q, want agy", got)
	}

	// First "/" on new chat hits provider route and gets empty list.
	a.tkSlashLoad("", "/pl")
	deadline := time.After(2 * time.Second)
	for {
		mu.Lock()
		l := a.tk.acp["\x00agy"]
		ready := l != nil && !l.loading && !l.triedAt.IsZero()
		mu.Unlock()
		if ready {
			break
		}
		select {
		case <-done:
		case <-deadline:
			t.Fatal("timed out waiting for first provider acp-commands call")
		}
	}
	if providerCalls.Load() != 1 {
		t.Fatalf("providerCalls = %d, want 1", providerCalls.Load())
	}

	// Expire retry cooldown and trigger "/" again: must retry and populate commands.
	mu.Lock()
	a.tk.acp["\x00agy"].triedAt = time.Now().Add(-tkACPRetryCooldown - time.Second)
	a.tkSlashLoad("", "/pl")
	mu.Unlock()
	deadline = time.After(2 * time.Second)
	for {
		mu.Lock()
		l := a.tkACPList("")
		ready := l != nil && len(l.cmds) == 1
		mu.Unlock()
		if ready {
			break
		}
		select {
		case <-done:
		case <-deadline:
			t.Fatal("timed out waiting for retry provider acp-commands call")
		}
	}
	if providerCalls.Load() != 2 {
		t.Fatalf("providerCalls = %d, want 2", providerCalls.Load())
	}

	// Another thread using the same provider sees cached commands immediately.
	mu.Lock()
	l := a.tkACPList("thread-123")
	mu.Unlock()
	if l == nil || len(l.cmds) != 1 || l.cmds[0].Name != "plan" {
		t.Fatalf("tkACPList(thread-123) = %+v, want [plan]", l)
	}
}
