package threadshttp

import (
	"context"
	"database/sql"
	"testing"

	"suzuka/apps/server-go/internal/jsonx"
)

// TestG397ACPCommands: an agent with slash commands is answered through
// the Go ACP host's hook; the hook declining, or the switch, is Node's.
func TestG397ACPCommands(t *testing.T) {
	_, _, svc, _, obj, def := setupB97(t)
	exec(t, svc.DB(), `INSERT INTO providers (id, name, type, models, available_models, api_key, acp_command, enabled, created_at, updated_at)
		VALUES ('claude', 'p', 'acp', '[]', '[]', '', 'claude-code-acp', 1, ?, ?)`, ts, ts)
	var gotThread, gotProvider, gotCmd string
	ok := true
	svc.ACPCommands = func(_ context.Context, db *sql.DB, threadID, providerID string, p *jsonx.Object) (any, bool) {
		if db == nil {
			t.Error("no db")
		}
		gotThread, gotProvider, gotCmd = threadID, providerID, p.Val("acpCommand").(string)
		v, _ := jsonx.Parse([]byte(`[{"name":"init","description":"Set up"}]`))
		return v, ok
	}
	u := "/api/threads/t/providers/claude/acp-commands"
	got := string(jsonx.Marshal(obj("GET", u, "", 200)))
	if got != `{"commands":[{"name":"init","description":"Set up"}],"threadId":"t","providerId":"claude"}` {
		t.Fatalf("answer %s", got)
	}
	if gotThread != "t" || gotProvider != "claude" || gotCmd != "claude-code-acp" {
		t.Fatalf("hook got %q %q %q", gotThread, gotProvider, gotCmd)
	}
	// Gemini still has none, without asking the host.
	gotThread = ""
	exec(t, svc.DB(), `INSERT INTO providers (id, name, type, models, available_models, api_key, acp_command, enabled, created_at, updated_at)
		VALUES ('gem', 'p', 'acp', '[]', '[]', '', 'gemini', 1, ?, ?)`, ts, ts)
	obj("GET", "/api/threads/t/providers/gem/acp-commands", "", 200)
	if gotThread != "" {
		t.Fatal("gemini asked the host")
	}
	ok = false
	def("GET", u, "")
	ok = true
	t.Setenv("ALMA_NODE_ACP_COMMANDS", "1")
	def("GET", u, "")
}

func TestProviderACPCommandsRoute(t *testing.T) {
	_, _, svc, _, obj, def := setupB97(t)
	exec(t, svc.DB(), `INSERT INTO providers (id, name, type, models, available_models, api_key, acp_command, enabled, created_at, updated_at)
		VALUES ('agy', 'Agy', 'acp', '[]', '[]', '', 'agy', 1, ?, ?)`, ts, ts)
	exec(t, svc.DB(), `INSERT INTO providers (id, name, type, models, available_models, api_key, acp_command, enabled, created_at, updated_at)
		VALUES ('gem', 'Gem', 'acp', '[]', '[]', '', 'gemini', 1, ?, ?)`, ts, ts)
	var gotProvider, gotWS string
	ok := true
	svc.ProviderACPCommands = func(_ context.Context, db *sql.DB, providerID, workspacePath string, p *jsonx.Object) (any, bool) {
		gotProvider, gotWS = providerID, workspacePath
		v, _ := jsonx.Parse([]byte(`[{"name":"plan","description":"Plan mode"}]`))
		return v, ok
	}
	got := string(jsonx.Marshal(obj("GET", "/api/providers/agy/acp-commands?workspacePath=%2Fwork%2Frepo", "", 200)))
	if got != `{"commands":[{"name":"plan","description":"Plan mode"}],"providerId":"agy"}` {
		t.Fatalf("answer %s", got)
	}
	if gotProvider != "agy" || gotWS != "/work/repo" {
		t.Fatalf("hook got provider=%q ws=%q", gotProvider, gotWS)
	}
	gotProvider = ""
	obj("GET", "/api/providers/gem/acp-commands", "", 200)
	if gotProvider != "" {
		t.Fatal("gemini asked the host")
	}
	obj("GET", "/api/providers/missing/acp-commands", "", 404)
	ok = false
	def("GET", "/api/providers/agy/acp-commands", "")
}
