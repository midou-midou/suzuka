package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yetone/alma/server-go/internal/herdr"
	"github.com/yetone/alma/server-go/internal/jsonx"
	"github.com/yetone/alma/server-go/internal/routetest"
)

type g143Setup struct{ bin, err string }

func (g g143Setup) Binary() string          { return g.bin }
func (g g143Setup) Start() bool             { return false }
func (g g143Setup) Install() bool           { return false }
func (g g143Setup) State() herdr.SetupState { return herdr.SetupState{Phase: "idle", Error: g.err} }

func g143Obj(t *testing.T, s string) *jsonx.Object {
	t.Helper()
	v, err := jsonx.Parse([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return v.(*jsonx.Object)
}

func g144State(t *testing.T, s *Server) string {
	t.Helper()
	w := httptest.NewRecorder()
	s.serveHerdrState(w, httptest.NewRequest(http.MethodPost, herdrStatePath, strings.NewReader("{}")))
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/json" {
		t.Fatal(w.Code, w.Header())
	}
	return w.Body.String()
}

func TestG143HerdrReads(t *testing.T) {
	db := routetest.DB(t, crystalReadsSchema)
	mustExec(t, db, `CREATE TABLE app_settings (id TEXT PRIMARY KEY, settings_data TEXT NOT NULL)`)
	s := &Server{db: db}
	ctx := context.Background()

	if _, ok := s.herdrGoAvailable(ctx); ok {
		t.Fatal("answered without the runtime")
	}
	if got := g144State(t, s); got != `{"available":false,"working":0}` {
		t.Fatal(got)
	}

	snap, _ := jsonx.Parse([]byte(`{"workspaces":[{"workspace_id":"w1","label":"Alma"}],"panes":[
		{"pane_id":"w1:p1","tab_id":"w1:t1","workspace_id":"w1","agent":"claude","agent_status":"working","cwd":"/w1","turn_title":"Fix login"},
		{"pane_id":"w1:p2","tab_id":"w1:t2","workspace_id":"w1","agent":"codex","agent_status":"idle","cwd":"/w1"}]}`))
	old := &g136Old{snap: snap.(*jsonx.Object)}
	data := t.TempDir()
	rt := herdr.NewRuntime(herdr.RuntimeOptions{
		DataDir:         filepath.Join(data, "herdr"),
		Old:             old,
		NoCore:          true,
		Hub:             herdr.HerdrHubOptions{Present: func(p string) bool { return p == "/x/herdr.sock" }},
		Getenv:          func(string) string { return "" },
		Home:            t.TempDir(),
		Now:             func() float64 { return 1000 },
		Lsof:            func(...string) string { return "" },
		ClaudeProcesses: func(context.Context) []string { return nil },
		ClaudeDirs:      func() []string { return nil },
		CodexHomes:      func() []string { return nil },
		Finders:         func(o herdr.SessionNamersOptions) herdr.SessionNamersOptions { return o },
	})
	rt.Calls.Pause = func(int) {}
	rt.Calls.Ps = func() string { return "" }
	rt.Calls.Kill = func(float64, string) {}
	s.herdrRT = rt
	for _, c := range []struct {
		setup herdr.MigrationSetup
		want  bool
	}{
		{nil, false},
		{g143Setup{}, false},
		{g143Setup{bin: "/opt/herdr-core"}, true},
		{g143Setup{bin: "/opt/herdr-core", err: "failed to start"}, false},
	} {
		rt.Setup = c.setup
		if got, ok := s.herdrGoAvailable(ctx); !ok || got != c.want {
			t.Errorf("setup %v: %v %v", c.setup, got, ok)
		}
	}

	rt.Watches.Watch(g143Obj(t, `{"paneId":"w1:p1","threadId":"main","task":"\n fix the login bug\nand test it","workspace":"Old","agent":"claude"}`))
	rt.Start()
	t.Cleanup(rt.Stop)
	for d := time.Now().Add(10 * time.Second); time.Now().Before(d); time.Sleep(10 * time.Millisecond) {
		if g144State(t, s) == `{"available":true,"working":1}` {
			break
		}
	}
	if got := g144State(t, s); got != `{"available":true,"working":1}` {
		t.Fatal(got)
	}
	setting := func(v string) {
		mustExec(t, db, `INSERT OR REPLACE INTO app_settings (id, settings_data) VALUES ('default', ?)`, v)
	}
	setting(`{"general":{"herdrEnabled":false}}`)
	if got := g144State(t, s); got != `{"available":false,"working":1}` {
		t.Fatal(got)
	}
	setting(`{"general":{"herdrEnabled":true},"chat":{"coderAgentProviderId":"__builtin__"}}`)
	if a, _ := s.herdrGoAvailable(ctx); !a {
		t.Fatal("herdr not available")
	}
}
