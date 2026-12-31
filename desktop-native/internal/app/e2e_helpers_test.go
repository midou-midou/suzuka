//go:build e2e

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yetone/alma/desktop-native/internal/api"
)

// Shared E2E test helpers used across multiple e2e_*_test.go files.

func d6FakeLLM(t *testing.T) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"object":"list","data":[{"id":"fake-1","object":"model"}]}`)
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Stream bool `json:"stream"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if !req.Stream {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"id":"x","object":"chat.completion","created":1,"model":"fake-1","choices":[{"index":0,"message":{"role":"assistant","content":"Say hi"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		write := func(delta map[string]any, finish string) {
			ch := map[string]any{"index": 0, "delta": delta, "finish_reason": nil}
			if finish != "" {
				ch["finish_reason"] = finish
			}
			b, _ := json.Marshal(map[string]any{"id": "x", "object": "chat.completion.chunk", "created": 1, "model": "fake-1", "choices": []any{ch}})
			fmt.Fprintf(w, "data: %s\n\n", b)
			fl.Flush()
		}
		reply := "Done. The forecast says sunny all week."
		for _, wd := range strings.SplitAfter(reply, " ") {
			write(map[string]any{"content": wd}, "")
			time.Sleep(10 * time.Millisecond)
		}
		write(map[string]any{}, "stop")
		fmt.Fprint(w, "data: [DONE]\n\n")
		fl.Flush()
	})
	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	return "http://" + ln.Addr().String() + "/v1"
}

func d6Req(t *testing.T, method, url string, body any) {
	t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode >= 300 && !strings.HasSuffix(url, "/api/providers") {
		t.Fatalf("%s %s: %d", method, url, resp.StatusCode)
	}
}

func d6Center(r ui.Rect) (float32, float32) { return r.X + r.W/2, r.Y + r.H/2 }

func d6Uniq(tt *ui.Tester, s string) []ui.Rect {
	var out []ui.Rect
	for _, r := range tt.FindAll(s) {
		dup := false
		for _, o := range out {
			if math.Abs(float64(o.Y+o.H/2-r.Y-r.H/2)) < 4 && math.Abs(float64(o.X+o.W/2-r.X-r.W/2)) < 4 {
				dup = true
			}
		}
		if !dup {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Y < out[j].Y })
	return out
}

type n2Harness struct {
	t      *testing.T
	base   string
	c      *api.Client
	a      *App
	st, mt *ui.Tester
	p      *pump
	main   string
}

func n2Setup(t *testing.T) *n2Harness {
	base := os.Getenv("ALMA_E2E_URL")
	if base == "" {
		t.Skip("ALMA_E2E_URL not set")
	}
	ctx := context.Background()
	llm := d6FakeLLM(t)
	prov := map[string]any{"id": "fake", "name": "Fake", "type": "custom", "apiKey": "x", "baseURL": llm,
		"enabled": true, "models": []string{"fake-1"}, "apiFormat": "openai-chat"}
	d6Req(t, http.MethodPost, base+"/api/providers", prov)
	d6Req(t, http.MethodPut, base+"/api/providers/fake", prov)
	d6Req(t, http.MethodPut, base+"/api/settings", map[string]any{"chat": map[string]any{"defaultModel": "fake:fake-1"},
		"onboarding": map[string]any{"dismissed": true, "permissionsDismissed": true}})
	c := api.NewClient(base)
	main, err := c.CreateThread(ctx, map[string]any{"title": "Main", "model": "fake:fake-1"})
	if err != nil {
		t.Fatal(err)
	}
	h := &n2Harness{t: t, base: base, c: c, p: &pump{ch: make(chan func(), 4096)}, main: main.ID}
	h.a = New()
	h.a.post = h.p.post
	h.st = ui.NewTester(h.a.SettingsView, 980, 740)
	h.st.SetScale(2)
	h.mt = ui.NewTester(h.a.View, 1280, 800)
	h.mt.SetScale(2)
	h.a.Connect(base)
	return h
}

func (h *n2Harness) settle(d time.Duration) {
	end := time.Now().Add(d)
	for v := time.Duration(0); v < d || time.Now().Before(end); v += 8 * time.Millisecond {
		for drained := false; !drained; {
			select {
			case fn := <-h.p.ch:
				fn()
			default:
				drained = true
			}
		}
		h.st.Advance(8 * time.Millisecond)
		h.mt.Advance(8 * time.Millisecond)
		h.st.Frame()
		h.mt.Frame()
		time.Sleep(2 * time.Millisecond)
	}
}

func (h *n2Harness) until(what string, d time.Duration, cond func() bool) {
	h.t.Helper()
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			h.t.Fatalf("timed out waiting for %s", what)
		}
		h.settle(16 * time.Millisecond)
	}
}

func (h *n2Harness) shotBoth(tt *ui.Tester, name string, prep func()) {
	for _, scheme := range []string{"light", "dark"} {
		tt.SetDark(scheme == "dark")
		if prep != nil {
			prep()
		}
		h.settle(500 * time.Millisecond)
		shot(h.t, tt, scheme+"-"+name)
	}
	tt.SetDark(false)
}
