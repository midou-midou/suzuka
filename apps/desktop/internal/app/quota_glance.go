package app

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"suzuka/apps/desktop/internal/api"
	"suzuka/apps/desktop/internal/i18n"
	"suzuka/apps/desktop/internal/theme"
)

// What is left on the accounts the agents run on, in the sidebar's foot: a
// mark and a figure each, every account and window in the panel a click
// opens (X: @Coffee12s). The figures were one page deep in Settings, a
// provider at a time.

const (
	quotaEvery   = time.Minute     // the server answers from what it has kept
	quotaAgain   = 3 * time.Second // some were still being read
	quotaFresh   = 15 * time.Second
	quotaMarkMax = 6
	quotaLow     = 10 // percent left from which a figure stands out
	quotaPinKey  = "alma-quota-pins"
	quotaPinSep  = "::"

	quotaPanelMinW = 332
	quotaPanelMaxW = 680
	quotaNameMinW  = 96 // minimum window-name column width, so every bar starts at one line
	quotaBarMinW   = 72
	quotaLeftMinW  = 34
	quotaResetMinW = 88
	quotaWinPinW   = 19.5
	quotaRowGap    = 8
	quotaRowIndent = 20.5
	quotaRowPad    = 6.5
)

type quotaGlance struct {
	from map[string]*quotaFrom // by computer; "" is this one
	open bool
	pres presence
	pins []string // the accounts chosen for the foot, by id; nil until read
	read bool
}

// quotaFrom is what one computer's server said.
type quotaFrom struct {
	at       time.Time // of the last answer or ask
	busy     bool
	spin     bool // asked by the refresh button
	off      bool // a server from before the route
	pending  bool
	armed    bool
	accounts []api.QuotaAccount
	ask      func(ctx context.Context, refresh bool) (api.QuotaReply, bool, error)
}

// quotaHere is this computer's.
func (a *App) quotaHere() *quotaFrom {
	return a.quotaBy("", func() func(context.Context, bool) (api.QuotaReply, bool, error) {
		if a.client == nil {
			return nil
		}
		client := a.client
		return func(ctx context.Context, refresh bool) (api.QuotaReply, bool, error) {
			r, err := client.Quotas(ctx, refresh)
			return r, api.BrOaMissing(err), err
		}
	})
}

// quotaOf is the selected computer's: another one's agents run on the
// accounts signed in there.
func (a *App) quotaOf(sel hdsSel) *quotaFrom {
	if sel.Host == nil || !sel.Host.Remote {
		return a.quotaHere()
	}
	if sel.Store == nil || !sel.State.Connected {
		return nil
	}
	be := sel.Store.Backend
	return a.quotaBy(sel.Host.ID, func() func(context.Context, bool) (api.QuotaReply, bool, error) {
		return func(ctx context.Context, refresh bool) (out api.QuotaReply, off bool, err error) {
			method, path := api.QuotaPath(refresh)
			r, err := be.Request(ctx, method, path, nil, nil)
			if err != nil {
				return out, false, err
			}
			if !r.OK {
				return out, r.Status == http.StatusNotFound || r.Status == http.StatusForbidden, errQuotaStatus
			}
			err = json.Unmarshal(r.Raw, &out)
			return out, false, err
		}
	})
}

type quotaError string

func (e quotaError) Error() string { return string(e) }

const errQuotaStatus = quotaError("quotas: not answered")

func (a *App) quotaBy(host string, ask func() func(context.Context, bool) (api.QuotaReply, bool, error)) *quotaFrom {
	if !a.featOn(featQuota) {
		return nil
	}
	fn := ask()
	if fn == nil {
		return nil
	}
	g := &a.sb.quota
	f := g.from[host]
	if f == nil {
		if g.from == nil {
			g.from = map[string]*quotaFrom{}
		}
		f = &quotaFrom{}
		g.from[host] = f
	}
	f.ask = fn // through the connection of now
	wait := quotaEvery
	if f.pending {
		wait = quotaAgain
	}
	if since := time.Since(f.at); !f.off && since >= wait {
		a.quotaFetch(f, false)
	} else if !f.off && !f.busy && !f.armed {
		// One frame when the next ask is due, which asks if the foot is
		// still shown; none while the window is out of sight.
		f.armed = true
		time.AfterFunc(wait-since, func() {
			a.updateIf(func() bool {
				f.armed = false
				return a.win == nil || (a.win.IsVisible() && !a.win.IsMinimized())
			})
		})
	}
	return f
}

func (a *App) quotaFetch(f *quotaFrom, refresh bool) {
	if f.busy {
		return
	}
	f.busy, f.spin, f.at = true, refresh, time.Now()
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ask := f.ask
	go func() {
		ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
		defer cancel()
		r, off, err := ask(ctx, refresh)
		a.updateIf(func() bool {
			spun := f.spin
			f.busy, f.spin, f.at, f.off = false, false, time.Now(), off
			f.pending = err == nil && r.Pending
			if off {
				r.Accounts = nil
			} else if err != nil {
				return spun // the figures known stay
			}
			same := reflect.DeepEqual(f.accounts, r.Accounts)
			f.accounts = r.Accounts
			// Pending needs a frame too: it arms the next ask.
			return !same || spun || f.pending
		})
	}()
}

// ---- the figures ----

// quotaLeft is what is left of the account in percent, and the window that
// says so: its tightest one, of the group of models with the most left when
// it counts by group. A window of one model only ("7 days · Fable") is not
// the account's. ok is false when no window gives a figure.
func quotaLeft(q *api.QuotaAccount) (left float64, by api.GatewayQuotaWindow, ok bool) {
	type tight struct {
		left float64
		by   api.GatewayQuotaWindow
	}
	var groups []string
	least := map[string]tight{}
	for pass := 0; pass < 2 && len(groups) == 0; pass++ {
		for _, w := range q.Windows {
			if w.Text != "" || w.Unlimited || (pass == 0 && strings.Contains(w.Name, " · ")) {
				continue
			}
			l := max(0, min(100, 100-w.Used))
			t, seen := least[w.Group]
			if !seen {
				groups = append(groups, w.Group)
			}
			if !seen || l < t.left {
				least[w.Group] = tight{l, w}
			}
		}
	}
	for i, g := range groups {
		if t := least[g]; i == 0 || t.left > left {
			left, by, ok = t.left, t.by, true
		}
	}
	return left, by, ok
}

// quotaFigure is the account's figure in the foot.
func quotaFigure(q *api.QuotaAccount) (text string, low bool) {
	if left, _, ok := quotaLeft(q); ok {
		return brOaPct(math.Round(left)), left <= quotaLow
	}
	return q.Balance, false
}

// quotaWindowFigure is one window's figure in the foot.
func quotaWindowFigure(w api.GatewayQuotaWindow) (text string, low bool) {
	if w.Text == "" && !w.Unlimited {
		left := max(0, min(100, 100-w.Used))
		return brOaPct(math.Round(left)), left <= quotaLow
	}
	return gwQuotaWindowLeft(w), false
}

// quotaWinPinID uniquely identifies a window of an account for pinning.
func quotaWinPinID(accountID string, w api.GatewayQuotaWindow) string {
	return accountID + quotaPinSep + w.Group + quotaPinSep + w.Name
}

type quotaPick struct {
	key  string
	q    *api.QuotaAccount
	win  *api.GatewayQuotaWindow
	text string
	tag  string
	low  bool
}

// quotaShortGroup shortens a model group name for the compact footer pill.
func quotaShortGroup(group string) string {
	group = strings.TrimSpace(group)
	if head, _, ok := strings.Cut(group, " "); ok && head != "" {
		return head
	}
	return group
}

// quotaShortWindow shortens a canonical window name for the compact footer pill.
func quotaShortWindow(w api.GatewayQuotaWindow) string {
	head, rest, more := strings.Cut(w.Name, " · ")
	if more && rest != "" {
		return rest
	}
	switch head {
	case "5 hours":
		return "5h"
	case "7 days", "Weekly":
		return "7d"
	case "Month", "Monthly":
		return "1m"
	default:
		return gwQuotaWindowName(w)
	}
}

// quotaShortTag builds a compact disambiguator when multiple windows of the
// same account are pinned to the footer.
func quotaShortTag(w api.GatewayQuotaWindow, peers []*api.GatewayQuotaWindow) string {
	if len(peers) < 2 {
		return ""
	}
	diffGroup, diffName := false, false
	for _, other := range peers {
		if other.Group != w.Group {
			diffGroup = true
		}
		if other.Name != w.Name {
			diffName = true
		}
	}
	switch {
	case diffGroup && diffName:
		g := quotaShortGroup(w.Group)
		n := quotaShortWindow(w)
		if g == "" {
			return n
		}
		return g + " " + n
	case diffGroup:
		if g := quotaShortGroup(w.Group); g != "" {
			return g
		}
		return quotaShortWindow(w)
	default:
		return quotaShortWindow(w)
	}
}

// quotaPicks resolves the items to display in the sidebar footer: pinned
// accounts and/or individual windows if any match, otherwise the default
// best account per vendor.
func quotaPicks(list []*api.QuotaAccount, pins []string) []quotaPick {
	if len(pins) > 0 {
		var out []quotaPick
		acctWinIdx := map[string][]int{}
		for _, q := range list {
			if slices.Contains(pins, q.ID) {
				if text, low := quotaFigure(q); text != "" {
					out = append(out, quotaPick{key: q.ID, q: q, text: text, low: low})
				}
			}
			for i := range q.Windows {
				w := &q.Windows[i]
				id := quotaWinPinID(q.ID, *w)
				if !slices.Contains(pins, id) {
					continue
				}
				if text, low := quotaWindowFigure(*w); text != "" {
					acctWinIdx[q.ID] = append(acctWinIdx[q.ID], len(out))
					out = append(out, quotaPick{key: id, q: q, win: w, text: text, low: low})
				}
			}
		}
		if len(out) > 0 {
			for _, idxs := range acctWinIdx {
				if len(idxs) < 2 {
					continue
				}
				peers := make([]*api.GatewayQuotaWindow, len(idxs))
				for i, idx := range idxs {
					peers[i] = out[idx].win
				}
				for _, idx := range idxs {
					out[idx].tag = quotaShortTag(*out[idx].win, peers)
				}
			}
			return out
		}
	}
	chosen := quotaChosen(list, nil)
	out := make([]quotaPick, 0, len(chosen))
	for _, q := range chosen {
		if text, low := quotaFigure(q); text != "" {
			out = append(out, quotaPick{key: q.ID, q: q, text: text, low: low})
		}
	}
	return out
}

// quotaVendor names whose account it is: the agent it is for when there is
// one.
func quotaVendor(q *api.QuotaAccount) string {
	switch p := strings.ToLower(q.Provider); p {
	case "claude", "anthropic", "claude-subscription":
		return "claude"
	case "codex", "openai", "chatgpt":
		return "codex"
	case "agy", "agy-cli", "agy-tui", "antigravity":
		return "agy"
	case "grok", "xai":
		return "grok"
	case "opencode", "opencode-go", "opencode-zen":
		return "opencode"
	default:
		return p
	}
}

// quotaOrder is the accounts as listed: the agents' own vendors first, each
// vendor's together.
func quotaOrder(all []api.QuotaAccount) []*api.QuotaAccount {
	rank := map[string]int{"claude": 0, "codex": 1, "agy": 2}
	out := make([]*api.QuotaAccount, len(all))
	for i := range all {
		out[i] = &all[i]
		if v := quotaVendor(&all[i]); !quotaRanked(rank, v) {
			rank[v] = len(rank)
		}
	}
	slices.SortStableFunc(out, func(x, y *api.QuotaAccount) int {
		return rank[quotaVendor(x)] - rank[quotaVendor(y)]
	})
	return out
}

func quotaRanked(rank map[string]int, v string) bool { _, ok := rank[v]; return ok }

// quotaChosen are the accounts for the foot: the ones pinned, else each
// vendor's account with the most left, which is the one to go on with.
func quotaChosen(list []*api.QuotaAccount, pins []string) (out []*api.QuotaAccount) {
	for _, q := range list {
		if text, _ := quotaFigure(q); text != "" && slices.Contains(pins, q.ID) {
			out = append(out, q)
		}
	}
	if len(out) > 0 {
		return out
	}
	at := map[string]int{}
	for _, q := range list {
		left, _, ok := quotaLeft(q)
		if !ok {
			continue // a bare balance only when asked for
		}
		v := quotaVendor(q)
		i, seen := at[v]
		if !seen {
			at[v] = len(out)
			out = append(out, q)
		} else if most, _, _ := quotaLeft(out[i]); left > most {
			out[i] = q
		}
	}
	return out
}

func (g *quotaGlance) pinned() []string {
	if !g.read {
		g.read = true
		if raw, ok := cvLocalGet(quotaPinKey); ok {
			_ = json.Unmarshal([]byte(raw), &g.pins)
		}
	}
	return g.pins
}

func (g *quotaGlance) setPins(pins []string) {
	g.pins = pins
	raw, _ := json.Marshal(pins)
	cvLocalSet(quotaPinKey, string(raw))
}

func (a *App) quotaSyncPins(pins []string) {
	if a.client == nil {
		return
	}
	out := make([]string, len(pins))
	copy(out, pins)
	c := a.client
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	go func() {
		reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		_ = c.UpdateSettings(reqCtx, map[string]any{"ui": map[string]any{"quotaPins": out}})
	}()
}

func (a *App) quotaApplySettings(tree map[string]any) {
	g := &a.sb.quota
	u, _ := tree["ui"].(map[string]any)
	if u != nil {
		if raw, ok := u["quotaPins"]; ok {
			var pins []string
			if arr, ok := raw.([]any); ok {
				for _, item := range arr {
					if s, ok := item.(string); ok && s != "" {
						pins = append(pins, s)
					}
				}
			}
			prev := g.pinned()
			g.read = true
			if !slices.Equal(prev, pins) {
				g.setPins(pins)
			}
			return
		}
	}
	// Migrate existing local pins to server settings once so mobile clients can read them.
	if local := g.pinned(); len(local) > 0 {
		a.quotaSyncPins(local)
	}
}

func (g *quotaGlance) togglePin(id string) {
	pins := slices.Clone(g.pinned())
	if i := slices.Index(pins, id); i >= 0 {
		pins = slices.Delete(pins, i, i+1)
	} else {
		pins = append(pins, id)
	}
	g.setPins(pins)
}

func (g *quotaGlance) toggleAccountPin(q *api.QuotaAccount) {
	pins := slices.Clone(g.pinned())
	if i := slices.Index(pins, q.ID); i >= 0 {
		pins = slices.Delete(pins, i, i+1)
	} else {
		prefix := q.ID + quotaPinSep
		pins = slices.DeleteFunc(pins, func(p string) bool { return strings.HasPrefix(p, prefix) })
		pins = append(pins, q.ID)
	}
	g.setPins(pins)
}

func (g *quotaGlance) toggleWindowPin(accountID string, w api.GatewayQuotaWindow) {
	id := quotaWinPinID(accountID, w)
	pins := slices.Clone(g.pinned())
	if i := slices.Index(pins, id); i >= 0 {
		pins = slices.Delete(pins, i, i+1)
	} else {
		pins = slices.DeleteFunc(pins, func(p string) bool { return p == accountID })
		pins = append(pins, id)
	}
	g.setPins(pins)
}

// quotaTip is a mark's line in the tooltip.
func quotaTip(q *api.QuotaAccount, now time.Time) string {
	s := q.Name
	if _, by, ok := quotaLeft(q); ok {
		s += " · " + gwQuotaWindowName(by) + " · " + brOaClT("left", "{{pct}} left", "pct", brOaPct(math.Round(100-by.Used)))
		if by.ResetsAt != "" {
			s += " · " + brOaClT("resetsAt", "resets {{time}}", "time", brOaResetTime(by.ResetsAt, now))
		}
	} else if q.Balance != "" {
		s += " · " + q.Balance
	}
	return s
}

func quotaPickTip(pk quotaPick, now time.Time) string {
	if pk.win == nil {
		return quotaTip(pk.q, now)
	}
	w := *pk.win
	s := pk.q.Name + " · " + gwQuotaWindowName(w)
	if w.Text == "" && !w.Unlimited {
		left := max(0, min(100, 100-w.Used))
		s += " · " + brOaClT("left", "{{pct}} left", "pct", brOaPct(math.Round(left)))
	} else {
		s += " · " + gwQuotaWindowLeft(w)
	}
	if w.ResetsAt != "" {
		s += " · " + brOaClT("resetsAt", "resets {{time}}", "time", brOaResetTime(w.ResetsAt, now))
	}
	return s
}

// quotaIcon is the account's mark in one grey.
func quotaIcon(c *ui.Context, p *theme.Palette, q *api.QuotaAccount, box float32) {
	switch v := quotaVendor(q); v {
	case "claude", "codex", "agy", "grok", "opencode", "devin":
		hdsAgentMarkSized(c, p, v, box, true)
	default:
		ui.Row(c).Size(box, box).Shrink(0).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, quotaBrand(q)).Size(box-1, box-1).TextColor(hdsAgentMarkInk(p))
		})
	}
}

var quotaBrands map[string]string // provBrand's ids, by lower case

// quotaBrand finds the vendor's mark by the icon a gateway names
// ("deepseek-color") or the provider's own name ("kimi-code-cn").
func quotaBrand(q *api.QuotaAccount) *ui.SVG {
	if quotaBrands == nil {
		quotaBrands = map[string]string{}
		for id := range provBrandData {
			quotaBrands[strings.ToLower(id)] = id
		}
	}
	head, _, _ := strings.Cut(strings.ToLower(q.Provider), "-")
	icon := strings.TrimSuffix(strings.ToLower(q.Icon), "-color")
	for _, k := range []string{icon, strings.ReplaceAll(strings.ToLower(q.Provider), "-", ""), head} {
		if id, ok := quotaBrands[k]; ok && k != "" {
			if b := provBrand(id); b != nil {
				return b
			}
		}
	}
	return siProvBlocks
}

// ---- the foot ----

const (
	quotaMarkBox    = 12
	quotaMarkGap    = 3.5
	quotaMarkTagGap = 2.5
	quotaMarkSep    = 8
	quotaMarkPad    = 5.6875
)

// quotaMarks draws as many of the chosen accounts/metrics as fit in a foot w
// wide with taken of it in use.
func (a *App) quotaMarks(c *ui.Context, p *theme.Palette, f *quotaFrom, w, taken float32) {
	g := &a.sb.quota
	if f == nil || len(f.accounts) == 0 {
		g.open = false
		return
	}
	list := quotaOrder(f.accounts)
	var marks []quotaPick
	var tips []string
	used, now := float32(2*quotaMarkPad), time.Now()
	for _, pk := range quotaPicks(list, g.pinned()) {
		tw, _ := c.MeasureText(0, ui.Span{Text: pk.text, Size: 11, Weight: 500})
		need := quotaMarkBox + quotaMarkGap + tw + 1
		if pk.tag != "" {
			tagW, _ := c.MeasureText(0, ui.Span{Text: pk.tag, Size: 10})
			need += tagW + quotaMarkTagGap
		}
		if len(marks) > 0 {
			need += quotaMarkSep
		}
		if len(marks) == quotaMarkMax || used+need > w-taken {
			break
		}
		used += need
		marks = append(marks, pk)
		tips = append(tips, quotaPickTip(pk, now))
	}
	title := i18n.T("sidebar.quota.title", "Quota left")
	if len(marks) == 0 {
		if w == 0 {
			c.AnimationFrame() // the row's first layout: no width to go by yet
		}
		if !g.open {
			return
		}
	}
	b := ui.ButtonBase(c.Key("quota")).Shrink(0).Height(iconBtn).Padding(0, quotaMarkPad).Gap(quotaMarkSep).Radius(8.125).
		AlignItems(ui.Center).Label(title + ": " + strings.Join(tips, ", "))
	if !g.open {
		b.Tooltip(strings.Join(tips, "\n"))
	}
	if b.Hovered() || g.open {
		b.Background(p.Muted.Alpha(0.5))
	}
	b.Transition(colorFade(hoverDuration))
	b.Children(func() {
		for _, m := range marks {
			ui.Row(c.Key(m.key)).Gap(quotaMarkGap).AlignItems(ui.Center).Shrink(0).Children(func() {
				quotaIcon(c, p, m.q, quotaMarkBox)
				fg := p.MutedForeground
				if m.low {
					fg = brOaRed500
				}
				if m.q.AsOf != "" {
					fg = fg.Alpha(0.55) // the figure of an earlier day
				}
				if m.tag != "" {
					ui.Text(c, m.tag).FontSize(10).LineHeight(lhXs).TextColor(p.MutedForeground.Alpha(0.8)).NoWrap()
				}
				ui.Text(c, m.text).FontSize(11).FontWeight(500).LineHeight(lhXs).TextColor(fg).NoWrap()
			})
		}
	})
	if b.Clicked() {
		g.open = !g.open
		if g.open && time.Since(f.at) > quotaFresh {
			a.quotaFetch(f, false)
		}
	}
	a.quotaPanel(c, p, b, f, list, title)
}

type quotaPanelLayout struct {
	panelW float32
	nameW  float32
	leftW  float32
	resetW float32
}

// measureQuotaPanel computes column and panel widths so every metric label
// fits cleanly without ellipsis truncation.
func measureQuotaPanel(c *ui.Context, list []*api.QuotaAccount, now time.Time) quotaPanelLayout {
	lay := quotaPanelLayout{
		panelW: quotaPanelMinW,
		nameW:  quotaNameMinW,
		leftW:  quotaLeftMinW,
	}
	chrome := float32(2*(menuPanelPad+menuPanelBorder) + 2*quotaRowPad + 6)
	var headMaxW, textWinMaxW float32
	hasBar := false
	for _, q := range list {
		nw, _ := c.MeasureText(0, ui.Span{Text: q.Name, Size: textXs, Weight: 500})
		hw := float32(14) + 6.5 + float32(math.Ceil(float64(nw))) + 6.5 + quotaWinPinW
		who := q.Account
		if q.Plan != "" {
			who = strings.TrimPrefix(who+" · "+q.Plan, " · ")
		}
		if who != "" {
			ww, _ := c.MeasureText(0, ui.Span{Text: who, Size: 11})
			hw += float32(math.Ceil(float64(ww))) + 6.5
		}
		if q.Balance != "" {
			bw, _ := c.MeasureText(0, ui.Span{Text: q.Balance, Size: 11, Weight: 500})
			hw += float32(math.Ceil(float64(bw))) + 6.5
		}
		if hw > headMaxW {
			headMaxW = hw
		}
		for _, w := range q.Windows {
			name := gwQuotaWindowName(w)
			tw, _ := c.MeasureText(0, ui.Span{Text: name, Size: 11})
			needName := float32(math.Ceil(float64(tw))) + 4
			if w.Text != "" || w.Unlimited {
				lw, _ := c.MeasureText(0, ui.Span{Text: gwQuotaWindowLeft(w), Size: 11})
				rowW := quotaRowIndent + needName + quotaRowGap + float32(math.Ceil(float64(lw))) + 4 + quotaRowGap + quotaWinPinW
				if rowW > textWinMaxW {
					textWinMaxW = rowW
				}
				continue
			}
			hasBar = true
			if needName > lay.nameW {
				lay.nameW = needName
			}
			left := max(0, min(100, 100-w.Used))
			pct := brOaPct(math.Round(left))
			pw, _ := c.MeasureText(0, ui.Span{Text: pct, Size: 11, Weight: 500})
			if needLeft := float32(math.Ceil(float64(pw))) + 2; needLeft > lay.leftW {
				lay.leftW = needLeft
			}
			if w.ResetsAt != "" {
				reset := brOaClT("resetsAt", "resets {{time}}", "time", quotaResetTime(w.ResetsAt, now))
				rw, _ := c.MeasureText(0, ui.Span{Text: reset, Size: 11})
				needReset := max(float32(quotaResetMinW), float32(math.Ceil(float64(rw)))+4)
				if needReset > lay.resetW {
					lay.resetW = needReset
				}
			}
		}
	}
	var barRowW float32
	if hasBar {
		// indent + name + gap + bar + gap + left + [gap + reset] + gap + pin
		barRowW = quotaRowIndent + lay.nameW + quotaRowGap + quotaBarMinW + quotaRowGap + lay.leftW + quotaRowGap + quotaWinPinW
		if lay.resetW > 0 {
			barRowW += quotaRowGap + lay.resetW
		}
	}
	wantW := max(float32(quotaPanelMinW), chrome+max(barRowW, max(headMaxW, textWinMaxW)))
	if wantW > quotaPanelMaxW {
		excess := wantW - quotaPanelMaxW
		lay.nameW = max(float32(quotaNameMinW), lay.nameW-excess)
		wantW = quotaPanelMaxW
	}
	lay.panelW = wantW
	return lay
}

// quotaPanel is every account with its windows, over the foot.
func (a *App) quotaPanel(c *ui.Context, p *theme.Palette, b ui.Element, f *quotaFrom, list []*api.QuotaAccount, title string) {
	g := &a.sb.quota
	if !g.pres.shown(g.open) {
		return
	}
	lay := measureQuotaPanel(c, list, time.Now())
	keep := true
	ui.PopoverBase(c, b, &keep, func(panel ui.Element) {
		menuPanel(panel, p, lay.panelW).MaxHeight(460)
		panel.AttachTo(b, ui.AnchorTopLeft, ui.AnchorBottomLeft).Margin(0, 0, 6.5, 0)
		v := g.pres.progress(panel, g.open, radixDuration, ui.CubicBezier(.23, 1, .32, 1))
		sc := .95 + .05*v
		panel.TransformOrigin(0, 1).Opacity(v).Scale(sc, sc)
		if !g.open {
			panel.IgnoreInput(true)
		}
		panel.Children(func() {
			ui.Row(c.Key("quota-head")).Shrink(0).Padding(1.625, 1.625, 1.625, 6.5).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(textXs).FontWeight(500).LineHeight(lhXs).TextColor(p.Foreground).Grow(1).MinWidth(0)
				label := i18n.T("common.refresh", "Refresh")
				rb := ui.ButtonBase(c.Key("refresh")).Size(22.75, 22.75).Shrink(0).Radius(radiusSm).Justify(ui.Center).AlignItems(ui.Center).
					Label(label).Tooltip(label).Disabled(f.busy)
				if rb.Hovered() && !f.busy {
					rb.Background(p.Muted)
				}
				rb.Children(func() {
					if f.spin {
						provSpinner(c, rb, brOaIRefreshCw, 11.375, p.MutedForeground)
					} else {
						ui.Icon(c, brOaIRefreshCw).Size(11.375, 11.375).TextColor(p.MutedForeground)
					}
				})
				if rb.Clicked() {
					a.quotaFetch(f, true)
				}
			})
			ui.Scroll(c.Key("quota-list")).Grow(1).Shrink(1).Children(func() {
				ui.Column(c).Children(func() {
					for i, q := range list {
						if i > 0 {
							ui.Box(c.Key("line-"+q.ID)).Height(1).Shrink(0).Margin(0, 6.5).Background(p.Border.Alpha(0.6))
						}
						a.quotaRow(c, p, q, lay)
					}
				})
			})
		})
	})
	if !keep {
		g.open = false
	}
}

// quotaResetTime is short enough for its column: the hour within a day, the
// date after that. The tooltip has both.
func quotaResetTime(iso string, now time.Time) string {
	t, err := time.Parse(time.RFC3339Nano, iso)
	if err != nil {
		return iso
	}
	if t = t.Local(); t.Sub(now) < 24*time.Hour {
		return fxSysTime(t)
	}
	return fxSysMonthDay(t)
}

func quotaPinButton(c *ui.Context, p *theme.Palette, key string, pinned bool) bool {
	icon, label := sbIPin, i18n.T("sidebar.quota.pin", "Show in the sidebar")
	fg := p.MutedForeground
	if pinned {
		icon, label = sbIPinFill, i18n.T("sidebar.quota.unpin", "Take out of the sidebar")
		fg = p.Foreground
	}
	pb := ui.ButtonBase(c.Key(key)).Size(quotaWinPinW, quotaWinPinW).Shrink(0).Radius(radiusSm).Justify(ui.Center).AlignItems(ui.Center).Label(label).Tooltip(label)
	if pb.Hovered() {
		pb.Background(p.Muted)
	}
	pb.Children(func() { ui.Icon(c, icon).Size(11, 11).TextColor(fg) })
	return pb.Clicked()
}

func (a *App) quotaRow(c *ui.Context, p *theme.Palette, q *api.QuotaAccount, lay quotaPanelLayout) {
	g := &a.sb.quota
	small := func(text string, fg ui.Color) ui.Element {
		return ui.Text(c, text).FontSize(11).LineHeight(lhXs).TextColor(fg).MaxLines(1).Ellipsis("…")
	}
	row := ui.Column(c.Key("acct-" + q.ID)).Padding(quotaRowPad).Gap(3.25)
	row.Children(func() {
		head := ui.Row(c.Key("head")).Height(quotaWinPinW).Gap(6.5).AlignItems(ui.Center)
		head.Children(func() {
			quotaIcon(c, p, q, 14)
			ui.Text(c, q.Name).FontSize(textXs).FontWeight(500).LineHeight(lhXs).TextColor(p.Foreground).NoWrap().Shrink(0)
			who := q.Account
			if q.Plan != "" {
				who = strings.TrimPrefix(who+" · "+q.Plan, " · ")
			}
			small(who, p.MutedForeground).Grow(1).Shrink(1).MinWidth(0)
			if q.Balance != "" {
				small(q.Balance, p.Foreground).FontWeight(500).Shrink(0)
			}
			acctPinned := slices.Contains(g.pinned(), q.ID)
			if acctPinned || head.Hovered() {
				if quotaPinButton(c, p, "pin", acctPinned) {
					g.toggleAccountPin(q)
					a.quotaSyncPins(g.pinned())
				}
			} else {
				ui.Box(c).Size(quotaWinPinW, quotaWinPinW).Shrink(0)
			}
		})
		for i, w := range q.Windows {
			winID := quotaWinPinID(q.ID, w)
			winPinned := slices.Contains(g.pinned(), winID)
			wRow := ui.Row(c.Key(i)).Height(20).Gap(quotaRowGap).AlignItems(ui.Center).PaddingStart(quotaRowIndent).Radius(radiusSm)
			if wRow.Hovered() {
				wRow.Background(p.Muted.Alpha(0.45))
			}
			wRow.Children(func() {
				if w.Text != "" || w.Unlimited {
					small(gwQuotaWindowName(w), p.MutedForeground).Grow(1).MinWidth(0)
					small(gwQuotaWindowLeft(w), p.MutedForeground).Shrink(1).MinWidth(0)
					if winPinned || wRow.Hovered() {
						if quotaPinButton(c, p, "wpin", winPinned) {
							g.toggleWindowPin(q.ID, w)
							a.quotaSyncPins(g.pinned())
						}
					} else {
						ui.Box(c).Size(quotaWinPinW, quotaWinPinW).Shrink(0)
					}
					return
				}
				left := max(0, min(100, 100-w.Used))
				ink := p.Foreground.Alpha(0.55)
				switch {
				case left <= quotaLow:
					ink = brOaRed500
				case left <= 30:
					ink = brOaYellow
				}
				small(gwQuotaWindowName(w), p.MutedForeground).Width(lay.nameW).Shrink(0)
				ui.Row(c).Height(3).Grow(1).MinWidth(quotaBarMinW).Radius(999).Background(p.Foreground.Alpha(0.08)).Clip().Children(func() {
					ui.Box(c).Height(3).Grow(float32(left / 100)).Background(ink)
					ui.Box(c).Height(3).Grow(float32(1 - left/100))
				})
				small(brOaPct(math.Round(left)), p.Foreground).FontWeight(500).Width(lay.leftW).Shrink(0).TextAlign(ui.End)
				if lay.resetW > 0 {
					reset, full := "", ""
					if w.ResetsAt != "" {
						now := time.Now()
						reset = brOaClT("resetsAt", "resets {{time}}", "time", quotaResetTime(w.ResetsAt, now))
						full = brOaClT("resetsAt", "resets {{time}}", "time", brOaResetTime(w.ResetsAt, now))
					}
					at := small(reset, p.MutedForeground).Width(lay.resetW).Shrink(0).TextAlign(ui.End)
					if full != reset {
						at.Tooltip(full)
					}
				}
				if winPinned || wRow.Hovered() {
					if quotaPinButton(c, p, "wpin", winPinned) {
						g.toggleWindowPin(q.ID, w)
					}
				} else {
					ui.Box(c).Size(quotaWinPinW, quotaWinPinW).Shrink(0)
				}
			})
		}
		if q.AsOf != "" {
			small(gwQuotaT("asOf", "as of {{time}}", "time", brOaResetTime(q.AsOf, time.Now())), p.MutedForeground).PaddingStart(quotaRowIndent)
		}
	})
}
