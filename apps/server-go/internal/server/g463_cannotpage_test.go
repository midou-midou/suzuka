package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"suzuka/apps/server-go/internal/nodechild"
)

// G463: a path no Node route takes outside /api, while Node is idle and
// serves no web UI, gets finalhandler's 404 page in Go.
func TestG463CannotPage(t *testing.T) {
	plugins := filepath.Join(t.TempDir(), "plugins")
	if err := os.MkdirAll(plugins, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SUZUKA_USER_DATA_DIR", t.TempDir())
	t.Setenv("SUZUKA_PLUGINS_DIR", plugins)
	s := &Server{Child: nodechild.New(nodechild.Config{Lazy: true}),
		nodeEnv: []string{"ALMA_VERSION=0.0.1"}}
	serve := func(method, target string) (*httptest.ResponseRecorder, bool) {
		w := httptest.NewRecorder()
		return w, s.nodeUnknownRoute(w, httptest.NewRequest(method, target, nil))
	}
	w, ok := serve("GET", "/favicon.ico?x=1")
	want := "<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n<title>Error</title>\n</head>\n<body>\n<pre>Cannot GET /favicon.ico</pre>\n</body>\n</html>\n"
	if !ok || w.Code != 404 || w.Body.String() != want {
		t.Fatalf("%v %d %q", ok, w.Code, w.Body.String())
	}
	h := w.Header()
	for k, v := range map[string]string{
		"Content-Type":                "text/html; charset=utf-8",
		"Content-Security-Policy":     "default-src 'none'",
		"X-Content-Type-Options":      "nosniff",
		"X-Powered-By":                "Express",
		"Access-Control-Allow-Origin": "",
		"Content-Length":              "150",
	} {
		if h.Get(k) != v {
			t.Fatalf("%s: %q", k, h.Get(k))
		}
	}
	if h.Get("ETag") != "" {
		t.Fatal("finalhandler sends no ETag")
	}
	if w, ok := serve("HEAD", "/a/b.png"); !ok || w.Body.Len() != 0 || w.Header().Get("Content-Length") != "147" {
		t.Fatal("HEAD", ok, w.Body.String(), w.Header().Get("Content-Length"))
	}
	if w, ok := serve("GET", "/api/nothing-here"); !ok || !strings.HasPrefix(w.Body.String(), `{"error":"Route not found"`) {
		t.Fatal("/api keeps the JSON 404", ok)
	}
	// Node's: its routes in any case, the /api mount's case-folded paths,
	// what it would decode, and any method cors() answers.
	for _, c := range [][2]string{
		{"GET", "/mcp/oauth/callback?state=x"},
		{"GET", "/MCP/oauth/callback"},
		{"GET", "/iab-rtc-bridge"},
		{"GET", "/API/x"},
		{"GET", "/Api"},
		{"GET", "/a%20b"},
		{"GET", "/a/../b"},
		{"OPTIONS", "/favicon.ico"},
	} {
		if _, ok := serve(c[0], c[1]); ok {
			t.Fatalf("%s %s answered", c[0], c[1])
		}
	}
	// A body could be express.json's 400 first.
	r := httptest.NewRequest("POST", "/x", strings.NewReader("{"))
	r.Header.Set("Content-Type", "application/json")
	if s.nodeUnknownRoute(httptest.NewRecorder(), r) {
		t.Fatal("a body answered")
	}
	t.Setenv("ALMA_NODE_GEN_LAZY_UNKNOWNROUTE", "1")
	if _, ok := serve("GET", "/favicon.ico"); ok {
		t.Fatal("kill switch")
	}
}
