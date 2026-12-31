//go:build e2e

package app

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestE2EA2Settings checks the a2 feature fixes against a real server:
// the theme tile saves at once and settings pages refetch on re-entry.
func TestE2EA2Settings(t *testing.T) {
	base := os.Getenv("ALMA_E2E_URL")
	if base == "" {
		t.Skip("ALMA_E2E_URL not set")
	}
	a2NoAlert = true
	p := &pump{ch: make(chan func(), 4096)}
	a := New()
	a.post = p.post
	tt := ui.NewTester(a.SettingsView, 980, 740)
	a.Connect(base)
	defer a.Close()
	p.until(t, "settings", 20*time.Second, tt, func() bool { return a.settingsTree != nil })
	step := func() {
		select {
		case fn := <-p.ch:
			fn()
		default:
		}
		tt.Advance(8 * time.Millisecond)
		tt.Frame()
		time.Sleep(2 * time.Millisecond)
	}
	settle := func(d time.Duration) {
		end := time.Now().Add(d)
		for i := time.Duration(0); i < d || time.Now().Before(end); i += 8 * time.Millisecond {
			step()
		}
	}
	tab := func(id string) {
		a.sw.tab = id
		settle(800 * time.Millisecond)
	}
	serverTheme := func() string {
		resp, err := http.Get(base + "/api/settings")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var s struct {
			General struct {
				Theme string `json:"theme"`
			} `json:"general"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&s)
		return s.General.Theme
	}

	// 1. ThemeSettings' setTheme persists without the Save bar.
	tab("ui")
	r, ok := tt.Find("Dark")
	if !ok {
		t.Fatal("no Dark tile")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	settle(800 * time.Millisecond)
	if got := serverTheme(); got != "dark" {
		t.Errorf("server theme after the tile = %q, want dark", got)
	}

	// 4. Agents: the model list is asked again on re-entry.
	tab("agents")
	ag := pageState[agState](&a.sw, "agents")
	settle(400 * time.Millisecond)
	if !ag.modelsAsked {
		t.Fatal("agents never asked for models")
	}
	ag.models = []chModelOpt{{}, {}, {}} // a sentinel the refetch replaces
	tab("general")
	tab("agents")
	if !ag.modelsAsked || len(ag.models) == 3 {
		t.Error("agents did not refetch models on re-entry")
	}
}
