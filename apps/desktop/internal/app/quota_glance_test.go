package app

import (
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"suzuka/apps/desktop/internal/api"
	"suzuka/apps/desktop/internal/i18n"
)

func quotaAcct(id, provider string, w ...api.GatewayQuotaWindow) api.QuotaAccount {
	return api.QuotaAccount{ID: id, Provider: provider, GatewayQuotaCard: api.GatewayQuotaCard{Name: provider, Windows: w}}
}

func quotaWin(name string, used float64) api.GatewayQuotaWindow {
	return api.GatewayQuotaWindow{Name: name, Used: used}
}

// The account's figure is its tightest window: not one model's own, nor the
// words and the unlimited ones, and of groups the one with the most left.
func TestQuotaLeft(t *testing.T) {
	grouped := func(group, name string, used float64) api.GatewayQuotaWindow {
		return api.GatewayQuotaWindow{Name: name, Group: group, Used: used}
	}
	for _, x := range []struct {
		name string
		q    api.QuotaAccount
		want string
		by   string
		low  bool
	}{
		{"tightest", quotaAcct("a", "claude", quotaWin("5 hours", 20), quotaWin("7 days", 61.6)), "38%", "7 days", false},
		{"one model's", quotaAcct("a", "claude", quotaWin("5 hours", 20), quotaWin("7 days · Fable", 100)), "80%", "5 hours", false},
		{"only one model's", quotaAcct("a", "claude", quotaWin("7 days · Fable", 40)), "60%", "7 days · Fable", false},
		{"groups", quotaAcct("a", "agy", grouped("Claude", "5 hours", 100), grouped("Claude", "Weekly", 10), grouped("Gemini", "5 hours", 30), grouped("Gemini", "Weekly", 5)), "70%", "5 hours", false},
		{"words", quotaAcct("a", "x", api.GatewayQuotaWindow{Name: "Plan", Text: "Pro"}, api.GatewayQuotaWindow{Name: "Chat", Unlimited: true}, quotaWin("Month", 95)), "5%", "Month", true},
		{"over", quotaAcct("a", "x", quotaWin("Month", 130)), "0%", "Month", true},
	} {
		text, low := quotaFigure(&x.q)
		_, by, _ := quotaLeft(&x.q)
		if text != x.want || low != x.low || by.Name != x.by {
			t.Errorf("%s: %s by %s low %v, want %s by %s low %v", x.name, text, by.Name, low, x.want, x.by, x.low)
		}
	}
	bal := quotaAcct("a", "deepseek")
	bal.Balance = "$3.20"
	if text, _ := quotaFigure(&bal); text != "$3.20" {
		t.Errorf("a balance reads %q", text)
	}
}

// Without a choice the foot has each vendor's account with the most left,
// the agents' own first; a pinned account is shown instead.
func TestQuotaChosen(t *testing.T) {
	bal := quotaAcct("bal", "deepseek")
	bal.Balance = "$3.20"
	list := quotaOrder([]api.QuotaAccount{
		quotaAcct("kimi", "kimi", quotaWin("7 days", 10)),
		bal,
		quotaAcct("cx1", "codex", quotaWin("7 days", 90)),
		quotaAcct("cx2", "codex", quotaWin("7 days", 30)),
		quotaAcct("agy", "agy-tui", quotaWin("Weekly", 50)),
		quotaAcct("cc", "claude", quotaWin("5 hours", 1)),
	})
	ids := func(l []*api.QuotaAccount) string {
		var s []string
		for _, q := range l {
			s = append(s, q.ID)
		}
		return strings.Join(s, " ")
	}
	if got, want := ids(list), "cc cx1 cx2 agy kimi bal"; got != want {
		t.Errorf("listed %s, want %s", got, want)
	}
	if got, want := ids(quotaChosen(list, nil)), "cc cx2 agy kimi"; got != want {
		t.Errorf("chosen %s, want %s", got, want)
	}
	if got, want := ids(quotaChosen(list, []string{"bal", "cx1", "gone"})), "cx1 bal"; got != want {
		t.Errorf("pinned %s, want %s", got, want)
	}
	if got, want := ids(quotaChosen(list, []string{"gone"})), "cc cx2 agy kimi"; got != want {
		t.Errorf("a signed-out account pinned: %s, want %s", got, want)
	}
}

// A gateway's icon or provider name finds the vendor's mark.
func TestQuotaBrand(t *testing.T) {
	for _, x := range []struct{ provider, icon, brand string }{
		{"deepseek", "deepseek-color", "DeepSeek"},
		{"copilot", "githubcopilot", "GithubCopilot"},
		{"kimi-code-cn", "", "Kimi"},
		{"openrouter", "file:abc.svg", "OpenRouter"},
	} {
		if got := quotaBrand(&api.QuotaAccount{Provider: x.provider, Icon: x.icon}); got != provBrand(x.brand) || got == nil {
			t.Errorf("%s (%s) is not %s's mark", x.provider, x.icon, x.brand)
		}
	}
	if got := quotaBrand(&api.QuotaAccount{Provider: "nobody"}); got != siProvBlocks {
		t.Error("an unknown vendor has no mark")
	}
}

func quotaTestReply(now time.Time) string {
	at := func(d time.Duration) string { return now.Add(d).UTC().Format(time.RFC3339) }
	return fmt.Sprintf(`{"accounts":[
	{"id":"codex:1","provider":"codex","name":"Codex","account":"me@example.com","plan":"Pro","windows":[{"name":"5 hours","used":12,"resetsAt":%q},{"name":"7 days","used":38,"resetsAt":%q}]},
	{"id":"codex:2","provider":"codex","name":"Codex","account":"work@example.com","plan":"Plus","asOf":%q,"windows":[{"name":"7 days","used":94,"resetsAt":%q}]},
	{"id":"claude:1","provider":"claude","name":"Claude","account":"me@example.com","plan":"Max","windows":[{"name":"5 hours","used":76,"resetsAt":%q},{"name":"7 days","used":41,"resetsAt":%q},{"name":"7 days · Fable","used":100,"resetsAt":%q}]},
	{"id":"agy:1","provider":"agy","name":"Antigravity","windows":[{"name":"Weekly","group":"Gemini","used":4,"resetsAt":%q},{"name":"Weekly","group":"Claude","used":80,"resetsAt":%q}]},
	{"id":"deepseek:1","provider":"deepseek","icon":"deepseek-color","name":"DeepSeek","balance":"¥42.10","windows":[]}
	]}`, at(2*time.Hour), at(90*time.Hour), at(-26*time.Hour), at(50*time.Hour), at(time.Hour), at(70*time.Hour), at(70*time.Hour), at(100*time.Hour), at(100*time.Hour))
}

// The foot has a figure for each vendor on both sides of the sidebar; a
// click lists every account, a pin there puts one in the foot, and hiding
// the feature stops the asking.
func TestQuotaGlance(t *testing.T) {
	prev := i18n.Language()
	i18n.SetLanguage("en")
	t.Cleanup(func() { i18n.SetLanguage(prev) })
	var asked, refreshed atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/quotas":
			asked.Add(1)
		case "/api/quotas/refresh":
			refreshed.Add(1)
		default:
			w.Write([]byte(`{}`))
			return
		}
		w.Write([]byte(quotaTestReply(time.Now())))
	}))
	t.Cleanup(srv.Close)
	store, path := filepath.Join(t.TempDir(), "local.json"), cvLocalPath
	cvLocalPath = func() string { return store }
	t.Cleanup(func() { localFiles.flush(); cvLocalPath = path })
	env := newHdtLayoutHarness(t, 1200, &hdtLayoutHost{}, true, 260)
	a, tt := env.a, env.tt
	a.client = api.NewClient(srv.URL)
	frames := func(n int) {
		for range n {
			env.step(16 * time.Millisecond)
			tt.Frame()
			time.Sleep(time.Millisecond)
		}
	}
	shot := func(name string) {
		dir := os.Getenv("ALMA_SHOTS")
		if dir == "" {
			return
		}
		f, err := os.Create(filepath.Join(dir, "quota-"+name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	waitFor := func(what string, cond func() bool) {
		t.Helper()
		for i := 0; i < 400; i++ {
			frames(1)
			if cond() {
				return
			}
		}
		shot("failed")
		t.Fatalf("no %s; texts: %q", what, tt.Texts())
	}
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatal(err)
		}
		frames(20)
	}

	waitFor("figures in the foot", func() bool { return tt.HasText("24%") })
	for _, want := range []string{"62%", "96%"} { // Codex's account with the most left, agy's group with the most
		if !tt.HasText(want) {
			t.Errorf("the foot lacks %s", want)
		}
	}
	for _, not := range []string{"6%", "0%", "¥42.10"} { // whole texts: "96%" has a 6%
		if slices.Contains(tt.Texts(), not) {
			t.Errorf("the foot shows %s", not)
		}
	}
	foot, _ := tt.Find("24%")
	if foot.X+foot.W > 260 {
		t.Errorf("a figure past the sidebar's end: %+v", foot)
	}
	shot("foot")

	click("24%")
	for _, want := range []string{"work@example.com · Plus", "7-day · Fable", "¥42.10", "Quota left"} {
		if !tt.HasText(want) {
			t.Errorf("the panel lacks %q; texts: %q", want, tt.Texts())
		}
	}
	shot("panel")
	click("Refresh")
	waitFor("ask of the vendors", func() bool { return refreshed.Load() == 1 })

	// The balance is in the foot once pinned, and nothing else is.
	at, _ := tt.Find("¥42.10")
	tt.Move(at.X+at.W/2, at.Y+at.H/2)
	frames(5)
	click("Show in the sidebar")
	if got := a.sb.quota.pinned(); len(got) != 1 || got[0] != "deepseek:1" {
		t.Fatalf("pinned %v", got)
	}
	tt.Key(0, ui.KeyEscape)
	frames(40)
	if a.sb.quota.open || tt.HasText("work@example.com · Plus") {
		t.Error("Escape leaves the panel open")
	}
	if !tt.HasText("¥42.10") || tt.HasText("24%") {
		t.Errorf("the foot does not show the pinned account alone; texts: %q", tt.Texts())
	}
	shot("pinned")
	if again := (&quotaGlance{}).pinned(); len(again) != 1 {
		t.Errorf("the choice is not kept: %v", again)
	}
	a.sb.quota.togglePin("deepseek:1")

	// A narrow sidebar has what fits, whole.
	a.sb.width = 150
	frames(10)
	n := 0
	for _, s := range []string{"24%", "62%", "96%"} {
		if r, ok := tt.Find(s); ok {
			n++
			if r.X+r.W > a.sb.width {
				t.Errorf("%s runs past the sidebar's end: %+v", s, r)
			}
		}
	}
	if n == 0 || n == 3 {
		t.Errorf("a sidebar %.0f wide shows %d figures", a.sb.width, n)
	}
	a.sb.width = 260
	frames(10)

	// The agents' side has them too.
	click("Herdr")
	waitFor("figures on the agents' side", func() bool { return a.hdsSidebarOn() && tt.HasText("24%") && tt.HasText("96%") })
	shot("herdr")
	i18n.SetLanguage("zh")
	tt.SetDark(true)
	click("24%")
	if !tt.HasText("剩余额度") {
		t.Errorf("no Chinese title; texts: %q", tt.Texts())
	}
	shot("panel-zh-dark")
	tt.Key(0, ui.KeyEscape)
	frames(40)

	a.settingsTree = map[string]any{"general": map[string]any{"hiddenFeatures": []any{featQuota}}}
	frames(3)
	was := asked.Load()
	a.sb.quota.from[""].at = time.Time{}
	frames(10)
	if tt.HasText("24%") || asked.Load() != was {
		t.Error("hidden, it still shows or asks")
	}
}

// With no room for a figure the foot has none, and does not keep drawing.
func TestQuotaNoRoom(t *testing.T) {
	a := New()
	f := &quotaFrom{accounts: []api.QuotaAccount{quotaAcct("cc", "claude", quotaWin("5 hours", 20))}}
	taken := float32(290)
	tt := ui.NewTester(func(c *ui.Context) {
		row := ui.Row(c).Width(300).Height(40)
		row.Children(func() { a.quotaMarks(c, a.palette(c), f, row.LayoutBounds().W, taken) })
	}, 320, 80)
	for range 5 {
		tt.Advance(16 * time.Millisecond)
	}
	if tt.HasText("80%") || tt.FramePending() {
		t.Errorf("no room: texts %q, a frame pending %v", tt.Texts(), tt.FramePending())
	}
	taken = 100
	tt.Frame()
	if !tt.HasText("80%") {
		t.Errorf("room for one: %q", tt.Texts())
	}
}

func TestQuotaResetTime(t *testing.T) {
	now := time.Date(2026, 12, 26, 20, 0, 0, 0, time.Local)
	for at, date := range map[time.Duration]bool{2 * time.Hour: false, 23 * time.Hour: false, 25 * time.Hour: true, 90 * time.Hour: true} {
		x := now.Add(at)
		want := fxSysTime(x)
		if date {
			want = fxSysMonthDay(x)
		}
		if got := quotaResetTime(x.Format(time.RFC3339), now); got != want {
			t.Errorf("in %v: %q, want %q", at, got, want)
		}
	}
}

// An older server has no such route: nothing shows, and it is not asked
// again.
func TestQuotaOldServer(t *testing.T) {
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	posts := make(chan func(), 8)
	a := New()
	a.post = func(fn func()) { posts <- fn }
	a.client = api.NewClient(srv.URL)
	f := a.quotaHere()
	(<-posts)()
	f.at = time.Time{}
	if f = a.quotaHere(); !f.off || f.busy || f.armed || asked.Load() != 1 {
		t.Errorf("asked %d times, off %v busy %v armed %v", asked.Load(), f.off, f.busy, f.armed)
	}
}

func TestQuotaPicks(t *testing.T) {
	grouped := func(group, name string, used float64) api.GatewayQuotaWindow {
		return api.GatewayQuotaWindow{Name: name, Group: group, Used: used}
	}
	agy := quotaAcct("agy:1", "agy",
		grouped("Gemini Models", "Weekly", 27),
		grouped("Gemini Models", "5 hours", 23),
		grouped("Claude and GPT models", "Weekly", 34),
		grouped("Claude and GPT models", "5 hours", 0),
	)
	codex := quotaAcct("codex:1", "codex", quotaWin("5 hours", 0), quotaWin("7 days", 26))
	list := quotaOrder([]api.QuotaAccount{codex, agy})

	// Single window pinned per account -> no tag needed.
	pins := []string{
		quotaWinPinID("codex:1", codex.Windows[0]),
		quotaWinPinID("agy:1", agy.Windows[2]),
	}
	picks := quotaPicks(list, pins)
	if len(picks) != 2 {
		t.Fatalf("got %d picks, want 2", len(picks))
	}
	if picks[0].text != "100%" || picks[0].tag != "" {
		t.Errorf("codex pick: text=%q tag=%q, want 100%% and empty tag", picks[0].text, picks[0].tag)
	}
	if picks[1].text != "66%" || picks[1].tag != "" {
		t.Errorf("agy pick: text=%q tag=%q, want 66%% and empty tag", picks[1].text, picks[1].tag)
	}

	// Multiple windows from the same account -> compact disambiguator tags.
	pins = []string{
		quotaWinPinID("codex:1", codex.Windows[0]),
		quotaWinPinID("codex:1", codex.Windows[1]),
		quotaWinPinID("agy:1", agy.Windows[0]),
		quotaWinPinID("agy:1", agy.Windows[2]),
	}
	picks = quotaPicks(list, pins)
	if len(picks) != 4 {
		t.Fatalf("got %d picks, want 4", len(picks))
	}
	wantTags := []string{"5h", "7d", "Gemini", "Claude"}
	wantTexts := []string{"100%", "74%", "73%", "66%"}
	for i := range picks {
		if picks[i].tag != wantTags[i] || picks[i].text != wantTexts[i] {
			t.Errorf("pick[%d]: tag=%q text=%q, want tag=%q text=%q", i, picks[i].tag, picks[i].text, wantTags[i], wantTexts[i])
		}
	}

	// toggleWindowPin removes parent account pin; toggleAccountPin removes child window pins.
	store, path := filepath.Join(t.TempDir(), "local.json"), cvLocalPath
	cvLocalPath = func() string { return store }
	t.Cleanup(func() { localFiles.flush(); cvLocalPath = path })
	g := &quotaGlance{}
	g.toggleAccountPin(&agy)
	if got := g.pinned(); len(got) != 1 || got[0] != "agy:1" {
		t.Fatalf("after account pin: %v", got)
	}
	g.toggleWindowPin("agy:1", agy.Windows[2])
	wantWin := quotaWinPinID("agy:1", agy.Windows[2])
	if got := g.pinned(); len(got) != 1 || got[0] != wantWin {
		t.Fatalf("after window pin: %v, want [%s]", got, wantWin)
	}
	g.toggleAccountPin(&agy)
	if got := g.pinned(); len(got) != 1 || got[0] != "agy:1" {
		t.Fatalf("after re-pinning account: %v", got)
	}
}

func TestQuotaPanelWidth(t *testing.T) {
	prev := i18n.Language()
	i18n.SetLanguage("en")
	t.Cleanup(func() { i18n.SetLanguage(prev) })
	agy := quotaAcct("agy:1", "agy",
		api.GatewayQuotaWindow{Name: "Weekly", Group: "Gemini Models", Used: 27, ResetsAt: time.Now().Add(48 * time.Hour).UTC().Format(time.RFC3339)},
		api.GatewayQuotaWindow{Name: "5 hours", Group: "Claude and GPT models", Used: 34, ResetsAt: time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)},
	)
	list := quotaOrder([]api.QuotaAccount{agy})
	var lay quotaPanelLayout
	var measured float32
	tt := ui.NewTester(func(c *ui.Context) {
		lay = measureQuotaPanel(c, list, time.Now())
		measured, _ = c.MeasureText(0, ui.Span{Text: gwQuotaWindowName(agy.Windows[1]), Size: 11})
	}, 800, 200)
	tt.Frame()
	if lay.nameW < measured {
		t.Errorf("nameW %.1f < measured %.1f (label would truncate)", lay.nameW, measured)
	}
	if lay.panelW <= quotaPanelMinW {
		t.Errorf("panelW %.1f did not expand beyond min %.1f for long labels", lay.panelW, float32(quotaPanelMinW))
	}
}

func TestQuotaWindowPinUI(t *testing.T) {
	prev := i18n.Language()
	i18n.SetLanguage("en")
	t.Cleanup(func() { i18n.SetLanguage(prev) })
	store, path := filepath.Join(t.TempDir(), "local.json"), cvLocalPath
	cvLocalPath = func() string { return store }
	t.Cleanup(func() { localFiles.flush(); cvLocalPath = path })

	a := New()
	f := &quotaFrom{
		at: time.Now(),
		accounts: []api.QuotaAccount{
			quotaAcct("codex:1", "codex",
				quotaWin("5 hours", 0),
				quotaWin("7 days", 26),
			),
			quotaAcct("agy:1", "agy",
				api.GatewayQuotaWindow{Name: "Weekly", Group: "Gemini Models", Used: 27},
				api.GatewayQuotaWindow{Name: "Weekly", Group: "Claude and GPT models", Used: 34},
			),
		},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		p := a.palette(c)
		ui.Column(c).Size(800, 520).Justify(ui.End).Children(func() {
			row := ui.Row(c).Width(320).Height(40).AlignItems(ui.Center)
			row.Children(func() {
				a.quotaMarks(c, p, f, row.LayoutBounds().W, 40)
			})
		})
	}, 800, 520)
	frames := func(n int) {
		for range n {
			tt.Advance(16 * time.Millisecond)
		}
	}
	frames(5)
	// Default: codex 74% (tightest) and agy 73% (Gemini group has most left).
	if !tt.HasText("74%") || !tt.HasText("73%") {
		t.Fatalf("default marks missing; texts=%q", tt.Texts())
	}

	// Open popover and verify full long window name is present.
	if err := tt.Click("73%"); err != nil {
		t.Fatal(err)
	}
	frames(25)
	if !tt.HasText("Claude and GPT models · Weekly") {
		t.Fatalf("popover missing full window label; texts=%q", tt.Texts())
	}

	// Hover the Claude and GPT models row and pin it.
	at, ok := tt.Find("Claude and GPT models · Weekly")
	if !ok {
		t.Fatal("could not find Claude and GPT models · Weekly")
	}
	tt.Move(at.X+at.W/2, at.Y+at.H/2)
	frames(5)
	if err := tt.Click("Show in the sidebar"); err != nil {
		t.Fatal(err)
	}
	frames(10)

	// Close popover and verify footer shows 66% (the pinned Claude & GPT metric) alone.
	tt.Key(0, ui.KeyEscape)
	frames(35)
	if !tt.HasText("66%") || tt.HasText("73%") || tt.HasText("74%") {
		t.Fatalf("footer did not switch to pinned window 66%%; texts=%q", tt.Texts())
	}
}
