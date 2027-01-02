package app

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"suzuka/apps/desktop/internal/api"
	"suzuka/apps/desktop/internal/i18n"
	"suzuka/apps/desktop/internal/theme"
)

// tkBoardRoute is the non-thread route for the multi-task kanban board.
const tkBoardRoute = "/tasks"

const (
	tkPrefKey        = "suzuka:task-board-prefs"
	tkDrawerMinW     = 360
	tkDrawerMaxW     = 820
	tkDrawerDefaultW = 500
	tkLaneW          = 286
	tkLaneCollapsedW = 44
)

// tkLaneID identifies a live-status lane (modeled after Better Paseo's Tasks board).
type tkLaneID string

const (
	tkLaneNeedsInput tkLaneID = "needs_input"
	tkLaneRunning    tkLaneID = "running"
	tkLaneReview     tkLaneID = "review"
	tkLaneDone       tkLaneID = "done"
	tkLaneArchived   tkLaneID = "archived"
)

var tkActiveLaneOrder = []tkLaneID{
	tkLaneNeedsInput,
	tkLaneRunning,
	tkLaneReview,
	tkLaneDone,
}

var tkAllLaneOrder = []tkLaneID{
	tkLaneNeedsInput,
	tkLaneRunning,
	tkLaneReview,
	tkLaneDone,
	tkLaneArchived,
}

// tkTimeWindow filters history lanes (Done & Archived) by last updated time.
type tkTimeWindow string

const (
	tkWin24h tkTimeWindow = "24h"
	tkWin7d  tkTimeWindow = "7d"
	tkWin30d tkTimeWindow = "30d"
	tkWinAll tkTimeWindow = "all"
)

var tkTimeWindows = []tkTimeWindow{tkWin24h, tkWin7d, tkWin30d, tkWinAll}

// tkSideSummary aggregates all side chats (旁聊) belonging to a main thread.
type tkSideSummary struct {
	Count   int
	Running bool
	Unread  bool
	Titles  []string
	IDs     []string
}

// tkCard is the view model for one independent session card on the board.
type tkCard struct {
	Thread       api.Thread
	Lane         tkLaneID
	HasApproval  bool
	HasQuestion  bool
	IsRunning    bool
	IsUnread     bool
	LastError    string
	ProjectID    string
	ProjectName  string
	Branch       string
	IsWorktree   bool
	ModelShort   string
	UpdatedAt    time.Time
	Side         tkSideSummary
}

// tkBoardPrefs is persisted locally via cvLocalSet.
type tkBoardPrefs struct {
	TimeWindow    tkTimeWindow `json:"timeWindow,omitempty"`
	ShowArchived  bool         `json:"showArchived,omitempty"`
	CollapseEmpty bool         `json:"collapseEmpty,omitempty"`
	DrawerWidth   float32      `json:"drawerWidth,omitempty"`
}

// tkBoardState holds the multi-task board's UI state on App.
type tkBoardState struct {
	inited        bool
	spaceID       string          // "" = all workspaces (ux72)
	projectIDs    []string        // empty = all projects (within space if set)
	timeWindow    tkTimeWindow    // default tkWin7d
	query         string
	showArchived  bool
	collapseEmpty bool

	// Dropdown popovers in the filter bar
	spaceMenuOpen   bool
	spaceMenuPres   presence
	projMenuOpen    bool
	projMenuPres    presence
	projSearch      string

	// Right-side conversation drawer
	drawerThreadID string
	drawerWidth    float32
	drawerResizing bool
	drawerDragX    float32
	drawerDragW    float32
	drawerBuilding bool
	panes          map[string]*cvSplitPane
	lists          map[string]*ui.ListState

	// Card context menu
	menuThreadID string
	menuX, menuY float32
	menuOpen     bool
	menuPres     presence

	// Last non-board route so clicking the top button again toggles back.
	prevRoute string
}

var (
	tkIKanban       = lucide(`<rect width="18" height="18" x="3" y="3" rx="2"/><path d="M8 7v7"/><path d="M12 7v4"/><path d="M16 7v9"/>`)
	tkIExternalLink = lucide(`<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>`)
	tkIArchive      = lucide(`<rect width="20" height="5" x="2" y="3" rx="1"/><path d="M4 8v11a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8"/><path d="M10 12h4"/>`)
	tkIRefresh      = lucide(`<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>`)
	tkICollapse     = lucide(`<path d="M4 14h6v6"/><path d="M20 10h-6V4"/><path d="m14 10 7-7"/><path d="m3 21 7-7"/>`)
	tkIStop         = lucide(`<rect width="12" height="12" x="6" y="6" rx="2"/>`)
	tkICheck        = lucide(`<path d="M20 6 9 17l-5-5"/>`)
	tkIBranch       = lucide(`<line x1="6" x2="6" y1="3" y2="15"/><circle cx="18" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="M18 9a9 9 0 0 1-9 9"/>`)
)

func init() {
	palHooks["action:task-board"] = func(a *App) { a.tkBoardToggle() }
	paletteActions = append(paletteActions,
		paletteActionItem{
			id:       "action:task-board",
			labelKey: "taskBoard.title",
			label:    "Task Board",
			keywords: []string{"task", "board", "kanban", "multi", "看板", "多任务"},
			icon:     tkIKanban,
		})
}

func (a *App) tkInit() {
	st := &a.tkb
	if st.inited {
		return
	}
	st.inited = true
	st.timeWindow = tkWin7d
	st.drawerWidth = tkDrawerDefaultW

	if raw, ok := cvLocalGet(tkPrefKey); ok && raw != "" {
		var pr tkBoardPrefs
		if json.Unmarshal([]byte(raw), &pr) == nil {
			if slices.Contains(tkTimeWindows, pr.TimeWindow) {
				st.timeWindow = pr.TimeWindow
			}
			st.showArchived = pr.ShowArchived
			st.collapseEmpty = pr.CollapseEmpty
			if pr.DrawerWidth >= tkDrawerMinW && pr.DrawerWidth <= tkDrawerMaxW {
				st.drawerWidth = pr.DrawerWidth
			}
		}
	}

	// Inherit current sidebar workspace/project scope on first entry.
	if sp := a.ux72Cur(); sp != nil {
		st.spaceID = sp.ID
	} else if sc := a.ux39Scopes(); len(sc) > 0 {
		st.projectIDs = slices.Clone(sc)
	}
}

func (a *App) tkSavePrefs() {
	st := &a.tkb
	pr := tkBoardPrefs{
		TimeWindow:    st.timeWindow,
		ShowArchived:  st.showArchived,
		CollapseEmpty: st.collapseEmpty,
		DrawerWidth:   st.drawerWidth,
	}
	if b, err := json.Marshal(pr); err == nil {
		cvLocalSet(tkPrefKey, string(b))
	}
}

// tkBoardToggle switches between the multi-task board and the previous route.
func (a *App) tkBoardToggle() {
	a.tkInit()
	if a.cvRoute() == tkBoardRoute {
		target := a.tkb.prevRoute
		if target == tkBoardRoute {
			target = ""
		}
		a.navigate(target)
		return
	}
	a.tkb.prevRoute = a.cvRoute()
	a.navigate(tkBoardRoute)
}

// tkBoardTopButton renders the Task Board trigger button in sbChrome,
// on the same row as the traffic lights, toggle sidebar, and Crystallization.
func (a *App) tkBoardTopButton(c *ui.Context, p *theme.Palette) {
	a.tkInit()
	active := a.cvRoute() == tkBoardRoute
	label := i18n.T("taskBoard.title", "Task Board")
	b := a.sbIconButton(c, p, tkIKanban, label, 0)
	if active {
		b.Background(p.Muted).Opacity(1)
	}
	needs, running := a.tkQuickCounts()
	if needs > 0 || running > 0 {
		dotColor := sbSky
		if needs > 0 {
			dotColor = hdsOrange500
		}
		b.Children(func() {
			ui.Box(c).Absolute().Right(1.625).Top(1.625).Size(5.5, 5.5).Radius(2.75).Background(dotColor).PassThrough()
		})
	}
	if b.Clicked() {
		a.tkBoardToggle()
	}
}

// tkQuickCounts returns how many independent threads need user input or are running.
func (a *App) tkQuickCounts() (needs, running int) {
	needsSet := a.tkNeedsInputMap()
	for i := range a.threads {
		t := &a.threads[i]
		if !a.tkIsIndependentThread(t) || ux38Archived(t) {
			continue
		}
		if needsSet[t.ID] {
			needs++
		} else if a.sbThreadWorking(t.ID) {
			running++
		}
	}
	return needs, running
}

// tkIsIndependentThread reports whether t should appear as its own card on the board.
// Side chats (ux34) and hidden/system threads are excluded.
func (a *App) tkIsIndependentThread(t *api.Thread) bool {
	if t == nil || t.ID == "" {
		return false
	}
	if hiddenFromThreadList(*t) || a.sb.mo.smoked[t.ID] || bgRunTucked(t) {
		return false
	}
	if ux34Of(t.ID) != nil {
		return false
	}
	return true
}

// tkSideChatMap groups all non-deleted side chats by their parent main thread ID.
func (a *App) tkSideChatMap() map[string]tkSideSummary {
	sides := ux34Load()
	if len(sides) == 0 {
		return nil
	}
	out := map[string]tkSideSummary{}
	for sideID, rec := range sides {
		if rec == nil || rec.Parent == "" || rec.Parent == sideID || rec.Agent != nil {
			continue
		}
		if a.goneThreads[sideID] || a.sb.mo.smoked[sideID] {
			continue
		}
		s := out[rec.Parent]
		s.Count++
		s.IDs = append(s.IDs, sideID)
		if a.sbThreadWorking(sideID) {
			s.Running = true
		}
		if a.threadUnread(sideID) {
			s.Unread = true
		}
		title := strings.TrimSpace(rec.Title)
		if title == "" {
			if th := a.threadByID(sideID); th != nil {
				title = strings.TrimSpace(th.Title)
			}
		}
		if title != "" && len(s.Titles) < 4 {
			s.Titles = append(s.Titles, title)
		}
		out[rec.Parent] = s
	}
	return out
}

// tkNeedsInputMap returns thread IDs waiting on a tool approval or user question.
func (a *App) tkNeedsInputMap() map[string]bool {
	out := map[string]bool{}
	if s := a.msgPend; s != nil {
		for _, r := range s.approvals {
			if r.ThreadID != "" {
				out[r.ThreadID] = true
			}
		}
		for _, q := range s.questions {
			if q.ThreadID != "" {
				out[q.ThreadID] = true
			}
		}
	}
	return out
}

// tkClassifyThread determines a thread's live lane and status flags.
func (a *App) tkClassifyThread(t *api.Thread) (lane tkLaneID, hasApproval, hasQuestion, isRunning, isUnread bool, lastErr string) {
	if s := a.msgPend; s != nil {
		for _, r := range s.approvals {
			if r.ThreadID == t.ID {
				hasApproval = true
				break
			}
		}
		for _, q := range s.questions {
			if q.ThreadID == t.ID {
				hasQuestion = true
				break
			}
		}
	}
	isRunning = a.sbThreadWorking(t.ID)
	isUnread = a.threadUnread(t.ID)
	if ts := a.states[t.ID]; ts != nil && ts.lastError != "" {
		lastErr = ts.lastError
	} else if lim := a.ux33[t.ID]; lim != nil && lim.err != "" {
		lastErr = lim.err
	}

	switch {
	case ux38Archived(t):
		lane = tkLaneArchived
	case hasApproval || hasQuestion:
		lane = tkLaneNeedsInput
	case isRunning:
		lane = tkLaneRunning
	case isUnread || lastErr != "":
		lane = tkLaneReview
	default:
		lane = tkLaneDone
	}
	return
}

// tkThreadRootProject resolves a thread's root project ID (or sbUncat) and metadata.
func (a *App) tkThreadRootProject(t *api.Thread) (projID, projName, branch string, isWorktree bool) {
	if t == nil || t.WorkspaceID == nil || *t.WorkspaceID == "" {
		return sbUncat, "", "", false
	}
	ws := a.sbWorkspace(*t.WorkspaceID)
	if ws == nil || ws.IsTemporary {
		return sbUncat, "", "", false
	}
	isWorktree = ws.IsWorktree
	if ws.WorktreeBranch != nil {
		branch = *ws.WorktreeBranch
	}
	rootID := a.ux39Root(ws.ID)
	rootWS := a.sbWorkspace(rootID)
	if rootWS == nil || rootWS.IsTemporary {
		return sbUncat, "", branch, isWorktree
	}
	return rootWS.ID, sbWsName(rootWS), branch, isWorktree
}

// tkMatchesFilters checks workspace (ux72), project folders, time window, and search query.
func (a *App) tkMatchesFilters(card *tkCard, now time.Time) bool {
	st := &a.tkb

	// 1. Workspace (Space) filter
	if st.spaceID != "" {
		var allowed []string
		for _, sp := range a.ux72Spaces() {
			if sp.ID == st.spaceID {
				allowed = sp.Projects
				break
			}
		}
		if len(allowed) == 0 || !slices.Contains(allowed, card.ProjectID) {
			return false
		}
	}

	// 2. Project folder filter (multi-select)
	if len(st.projectIDs) > 0 && !slices.Contains(st.projectIDs, card.ProjectID) {
		return false
	}

	// 3. Time window filter (applies to Done & Archived history lanes)
	if card.Lane == tkLaneDone || card.Lane == tkLaneArchived {
		if cutoff, ok := tkWindowCutoff(st.timeWindow, now); ok && !card.UpdatedAt.IsZero() && card.UpdatedAt.Before(cutoff) {
			return false
		}
	}

	// 4. Search query (matches title, project name, branch, model, or side-chat titles)
	if q := strings.ToLower(strings.TrimSpace(st.query)); q != "" {
		hay := strings.ToLower(card.Thread.Title + " " + card.ProjectName + " " + card.Branch + " " + card.ModelShort)
		if !strings.Contains(hay, q) {
			matchedSide := false
			for _, stitle := range card.Side.Titles {
				if strings.Contains(strings.ToLower(stitle), q) {
					matchedSide = true
					break
				}
			}
			if !matchedSide {
				return false
			}
		}
	}

	return true
}

func tkWindowCutoff(win tkTimeWindow, now time.Time) (time.Time, bool) {
	switch win {
	case tkWin24h:
		return now.Add(-24 * time.Hour), true
	case tkWin7d:
		return now.Add(-7 * 24 * time.Hour), true
	case tkWin30d:
		return now.Add(-30 * 24 * time.Hour), true
	default:
		return time.Time{}, false
	}
}

// tkBuildLanes builds all visible cards grouped into lanes, sorted by recency.
func (a *App) tkBuildLanes(now time.Time) (map[tkLaneID][]tkCard, int) {
	a.tkInit()
	sideMap := a.tkSideChatMap()
	lanes := map[tkLaneID][]tkCard{
		tkLaneNeedsInput: {},
		tkLaneRunning:    {},
		tkLaneReview:     {},
		tkLaneDone:       {},
		tkLaneArchived:   {},
	}
	total := 0
	for i := range a.threads {
		t := &a.threads[i]
		if !a.tkIsIndependentThread(t) {
			continue
		}
		lane, hasApp, hasQ, isRun, isUnr, lastErr := a.tkClassifyThread(t)
		if lane == tkLaneArchived && !a.tkb.showArchived {
			continue
		}
		projID, projName, branch, isWT := a.tkThreadRootProject(t)
		card := tkCard{
			Thread:      *t,
			Lane:        lane,
			HasApproval: hasApp,
			HasQuestion: hasQ,
			IsRunning:   isRun,
			IsUnread:    isUnr,
			LastError:   lastErr,
			ProjectID:   projID,
			ProjectName: projName,
			Branch:      branch,
			IsWorktree:  isWT,
			ModelShort:  tkShortModel(t.Model),
			UpdatedAt:   sbParseTime(t.UpdatedAt),
			Side:        sideMap[t.ID],
		}
		if !a.tkMatchesFilters(&card, now) {
			continue
		}
		lanes[lane] = append(lanes[lane], card)
		total++
	}
	for id := range lanes {
		list := lanes[id]
		sort.SliceStable(list, func(i, j int) bool {
			return list[i].UpdatedAt.After(list[j].UpdatedAt)
		})
		lanes[id] = list
	}
	return lanes, total
}

func tkShortModel(model string) string {
	model = strings.TrimSpace(model)
	if model == "" {
		return ""
	}
	if _, after, ok := strings.Cut(model, ":"); ok && after != "" {
		model = after
	}
	if idx := strings.LastIndex(model, "/"); idx >= 0 && idx+1 < len(model) {
		model = model[idx+1:]
	}
	return model
}

func tkFormatRelative(t, now time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := now.Sub(t)
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return i18n.T("taskBoard.time.justNow", "just now")
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	default:
		return t.Format("01/02")
	}
}

func tkLaneTitle(lane tkLaneID) string {
	switch lane {
	case tkLaneNeedsInput:
		return i18n.T("taskBoard.lane.needsInput", "Needs Input")
	case tkLaneRunning:
		return i18n.T("taskBoard.lane.running", "Running")
	case tkLaneReview:
		return i18n.T("taskBoard.lane.review", "Review")
	case tkLaneDone:
		return i18n.T("taskBoard.lane.done", "Done")
	case tkLaneArchived:
		return i18n.T("taskBoard.lane.archived", "Archived")
	default:
		return string(lane)
	}
}

func tkWinLabel(win tkTimeWindow) string {
	switch win {
	case tkWin24h:
		return "24h"
	case tkWin7d:
		return "7d"
	case tkWin30d:
		return "30d"
	default:
		return i18n.T("taskBoard.window.all", "All")
	}
}

// tkOpenFullThread navigates from the board or drawer into the normal full
// chat window. If the thread has associated side chats (旁聊), it automatically
// opens the right-dock Side chat tab so they appear right away.
func (a *App) tkOpenFullThread(threadID string) {
	if threadID == "" {
		return
	}
	sideCount := a.tkSideChatMap()[threadID].Count
	a.tkb.drawerThreadID = ""
	a.navigate(threadID)
	if sideCount > 0 {
		s := a.artSFor(false)
		s.keepTab = true
		a.artThreadSwitch()
		a.ux34DockFrame()
		s.keepTab = true
		a.artOpen(artTabSideChat)
	}
}

// tkOpenDrawer selects a card to show in the right-side conversation drawer.
func (a *App) tkOpenDrawer(threadID string) {
	if threadID == "" {
		return
	}
	a.tkb.drawerThreadID = threadID
	a.rsRead(threadID)
	ts := a.state(threadID)
	if ts.data == nil && ts.fetching == 0 {
		ts.raiseEntryFence()
		a.fetchThread(threadID)
	}
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *App) tkCloseDrawer() {
	a.tkb.drawerThreadID = ""
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *App) tkToggleProjectFilter(projID string) {
	st := &a.tkb
	if idx := slices.Index(st.projectIDs, projID); idx >= 0 {
		st.projectIDs = append(st.projectIDs[:idx], st.projectIDs[idx+1:]...)
	} else {
		st.projectIDs = append(st.projectIDs, projID)
	}
}

func (a *App) tkHasActiveFilters() bool {
	st := &a.tkb
	return st.spaceID != "" || len(st.projectIDs) > 0 || strings.TrimSpace(st.query) != ""
}

func (a *App) tkClearFilters() {
	st := &a.tkb
	st.spaceID = ""
	st.projectIDs = nil
	st.query = ""
}

func tkSideBadgeText(n int) string {
	return i18n.T("taskBoard.sideChatBadge", "Side chat · {{count}}", "count", strconv.Itoa(n))
}
