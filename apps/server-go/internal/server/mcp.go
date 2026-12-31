package server

import (
	"crypto/subtle"
	"net/http"
	"runtime"
	"strconv"
	"strings"

	"suzuka/apps/server-go/internal/cron"
	"suzuka/apps/server-go/internal/email"
	"suzuka/apps/server-go/internal/heartbeat"
	"suzuka/apps/server-go/internal/herdrsock"
	"suzuka/apps/server-go/internal/mcpclient"
	"suzuka/apps/server-go/internal/nodebridge"
	"suzuka/apps/server-go/internal/router"
	"suzuka/apps/server-go/internal/terminal"
)

// mcpChildEnv tells Node where the MCP connections live: with the
// mcp-client group on, Node's MCPClientManager forwards to this server
// (ALMA_GO_MCP_URL) and never connects a server itself.
func mcpChildEnv(env []string, r *router.Registry, port int) []string {
	out := env[:0:0]
	for _, kv := range env {
		if !strings.HasPrefix(kv, "ALMA_GO_MCP_URL=") {
			out = append(out, kv)
		}
	}
	if r.Enabled(mcpclient.Group) {
		out = append(out, "ALMA_GO_MCP_URL=http://127.0.0.1:"+strconv.Itoa(port))
	}
	return out
}

// fromNode checks the per-launch bridge secret.
func (s *Server) fromNode(r *http.Request) bool {
	got := r.Header.Get(nodebridge.SecretHeader)
	return got != "" && subtle.ConstantTimeCompare([]byte(got), []byte(s.Secret)) == 1
}

// cronChildEnv tells Node (ALMA_GO_CRON_URL, ALMA_GO_HEARTBEAT_URL,
// ALMA_GO_TERMINAL_URL, ALMA_GO_EMAIL_URL) that the Go server owns the cron
// scheduler, the heartbeat timer, the terminals and the IMAP runners, when
// the groups are on: Node then starts none of them, and asks Go instead;
// and where to report plugin provider registry changes
// (ALMA_GO_PLUGIN_SET_URL, nodebridge.PluginSetPath).
func cronChildEnv(env []string, r *router.Registry, port int) []string {
	out := env[:0:0]
	for _, kv := range env {
		if !strings.HasPrefix(kv, "ALMA_GO_CRON_URL=") && !strings.HasPrefix(kv, "ALMA_GO_HEARTBEAT_URL=") && !strings.HasPrefix(kv, "ALMA_GO_TERMINAL_URL=") && !strings.HasPrefix(kv, "ALMA_GO_EMAIL_URL=") && !strings.HasPrefix(kv, "ALMA_GO_PLUGIN_SET_URL=") && !strings.HasPrefix(kv, "ALMA_GO_HERDR_CALL_URL=") && !strings.HasPrefix(kv, "ALMA_GO_SYSTEM_PROXY_URL=") {
			out = append(out, kv)
		}
	}
	url := "http://127.0.0.1:" + strconv.Itoa(port)
	if r.Enabled(cron.Group) {
		out = append(out, "ALMA_GO_CRON_URL="+url)
	}
	if r.Enabled(heartbeat.Group) {
		out = append(out, "ALMA_GO_HEARTBEAT_URL="+url)
	}
	if terminal.On(r) {
		out = append(out, "ALMA_GO_TERMINAL_URL="+url)
	}
	if r.Enabled(email.Group) {
		out = append(out, "ALMA_GO_EMAIL_URL="+url)
	}
	// herdr's socket calls go through Go, which writes the request before
	// herdr's first read (herdrsock); Windows' named pipes stay with Node.
	if runtime.GOOS != "windows" {
		out = append(out, "ALMA_GO_HERDR_CALL_URL="+url+herdrsock.Path)
	}
	// Always: the plugin lists Go asks Node for (providers, models,
	// consult) skip the ask while the registry is known empty.
	out = append(out, "ALMA_GO_PLUGIN_SET_URL="+url)
	// G359: Node's "system" proxy is Go's reading of the OS settings.
	if !nodeSystemProxy() {
		out = append(out, "ALMA_GO_SYSTEM_PROXY_URL="+url)
	}
	return out
}
