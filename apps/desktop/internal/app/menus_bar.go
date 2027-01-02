package app

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/ja"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	_ "github.com/egoist/mygo/locales/zh-Hant"

	"suzuka/apps/desktop/internal/i18n"
)

// macOS application menu bar following Apple Human Interface Guidelines
// (The menu bar & Menus):
//
//   Suzuka | File | Edit | View | Chat | Workspace | Window | Help
//
// Standard AppKit roles (RoleAppMenu, RoleEditMenu, RoleViewMenu, RoleWindow,
// RoleHelp) are wired so macOS attaches Services, Dictation, Emoji & Symbols,
// the open Windows list (setWindowsMenu:), and the native Help search bar
// (setHelpMenu:). All custom items use i18n, sync with user keybindings
// (settings.keybindings), reflect live state (disabled when unavailable,
// dynamic Show/Hide labels, checkmarks), and show native macOS SF Symbols.

// appMenuSnap captures every input that affects the menu bar's structure or
// item state. Compared by value on every frame in menusSync (~ns when idle).
type appMenuSnap struct {
	// Structural keys (trigger full rebuild when changed).
	lang   string
	tag    string
	kbHash string

	// Dynamic state keys (trigger cheap in-place SetEnabled/SetLabel/SetChecked).
	hasThread        bool
	hasConversation  bool // thread or open herdr chat
	hasWorkspace     bool // thread or herdr chat has a workspace/folder
	hasLocalProject  bool // ux53OpenProject() != ""
	hasPrevWorktree  bool // ux52Prev() != ""
	hasSideParent    bool // ux34Parent() != ""
	hasPRTarget      bool // artOwner() != ""
	isFavorited      bool
	isArchived       bool
	canNewWindow     bool
	sidebarShown     bool
	dockOpen         bool
	dockFill         bool
	dockTab          string
	canGoBack        bool
	canGoForward     bool
	previewShown     bool
	themeMode        string
	whisperEnabled   bool
	updatesSupported bool
	multiDisplay     bool
}

// appMenuRefs holds handles to dynamic menu items for in-place updates.
type appMenuRefs struct {
	checkUpdates *mygo.MenuItem

	newLocalChat *mygo.MenuItem
	newWindow    *mygo.MenuItem
	openInEditor *mygo.MenuItem
	exportSub    *mygo.MenuItem
	exportMD     *mygo.MenuItem
	exportMDFull *mygo.MenuItem
	exportJSON   *mygo.MenuItem

	searchInProject *mygo.MenuItem

	sidebarToggle   *mygo.MenuItem
	dockToggle      *mygo.MenuItem
	dockFill        *mygo.MenuItem
	dockTerminal    *mygo.MenuItem
	dockChanges     *mygo.MenuItem
	dockPreview     *mygo.MenuItem
	goBack          *mygo.MenuItem
	goForward       *mygo.MenuItem
	themeSystem     *mygo.MenuItem
	themeLight      *mygo.MenuItem
	themeDark       *mygo.MenuItem
	themeSoftDark   *mygo.MenuItem
	reloadPreview   *mygo.MenuItem

	toggleVoice     *mygo.MenuItem
	sideChat        *mygo.MenuItem
	favorite        *mygo.MenuItem
	regenTitle      *mygo.MenuItem
	markDone        *mygo.MenuItem
	prevTurn        *mygo.MenuItem
	nextTurn        *mygo.MenuItem
	copyThreadRef   *mygo.MenuItem
	copyPRNumber    *mygo.MenuItem
	archiveConv     *mygo.MenuItem
	deleteConv      *mygo.MenuItem

	findFile        *mygo.MenuItem
	switchBranch    *mygo.MenuItem
	prevWorktree    *mygo.MenuItem
	runLastAction   *mygo.MenuItem

	moveNextDisplay *mygo.MenuItem
	movePrevDisplay *mygo.MenuItem
}

// menusLocaleTag maps i18n's language/tag to a BCP 47 tag supported by MyGo's
// built-in menu role localizations ("en", "zh-Hans", "zh-Hant", "ja", "ru").
func menusLocaleTag(lang, tag string) string {
	l := strings.ToLower(strings.TrimSpace(tag))
	if l == "" {
		l = strings.ToLower(strings.TrimSpace(lang))
	}
	switch {
	case strings.HasPrefix(l, "zh-tw"), strings.HasPrefix(l, "zh-hk"), strings.HasPrefix(l, "zh-mo"), strings.HasPrefix(l, "zh-hant"):
		return "zh-Hant"
	case strings.HasPrefix(l, "zh"):
		return "zh-Hans"
	case strings.HasPrefix(l, "ja"):
		return "ja"
	case strings.HasPrefix(l, "ru"):
		return "ru"
	default:
		return "en"
	}
}

// menusMyGoAccel converts a Settings keybinding string (e.g. "Cmd+Alt+ArrowUp")
// into a MyGo menu accelerator string. Bare keys without modifiers (like
// "Enter" for sendMessage) return "" so the menu never hijacks typing.
func menusMyGoAccel(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || !strings.Contains(v, "+") {
		return ""
	}
	parts := strings.Split(v, "+")
	if strings.HasSuffix(v, "++") {
		parts = append(parts[:len(parts)-2], "+")
	}
	if len(parts) < 2 {
		return ""
	}
	last := parts[len(parts)-1]
	switch last {
	case "ArrowUp":
		last = "Up"
	case "ArrowDown":
		last = "Down"
	case "ArrowLeft":
		last = "Left"
	case "ArrowRight":
		last = "Right"
	}
	parts[len(parts)-1] = last
	return strings.Join(parts, "+")
}

// menusAccel returns the MyGo accelerator for a configurable keybinding id,
// or "" if unassigned or bare.
func (a *App) menusAccel(id string) string {
	v, ok := a.palBinding(id)
	if !ok {
		return ""
	}
	return menusMyGoAccel(v)
}

// menusKeybindingSig returns a deterministic signature of all configurable
// shortcuts shown in the menu bar so edits in Settings trigger a rebuild.
func (a *App) menusKeybindingSig() string {
	var b strings.Builder
	for _, k := range kbSConfigs {
		v, _ := a.palBinding(k.id)
		b.WriteString(k.id)
		b.WriteByte('=')
		b.WriteString(v)
		b.WriteByte(';')
	}
	if truthy(a.settingAt("whisper.enabled")) {
		b.WriteString("whisper=1")
	}
	return b.String()
}

// menusTargetApp resolves the *App instance owning the focused window w,
// falling back to the root app a (supporting multi-window nw_window.go).
func (a *App) menusTargetApp(w *mygo.Window) *App {
	r := a.nwRoot()
	if w != nil && !w.IsDestroyed() {
		if r.win == w {
			return r
		}
		for k := range r.nw.kids {
			if k.win == w {
				return k
			}
		}
	}
	return r
}

// menusRunOn runs fn on the UI thread of the target window's App.
func (a *App) menusRunOn(w *mygo.Window, fn func(t *App)) {
	t := a.menusTargetApp(w)
	t.update(func() { fn(t) })
}

// menusBarSnap computes the current menu bar state snapshot for a.
func (a *App) menusBarSnap() appMenuSnap {
	th := a.threadByID(a.current)
	_, herdrOpen := a.convHerdrOpen()
	owner := a.artOwner()
	art := a.artS()
	displays := 1
	if a.menusLive() {
		if ds := mygo.Screen.Displays(); len(ds) > 0 {
			displays = len(ds)
		}
	}
	return appMenuSnap{
		lang:             i18n.Language(),
		tag:              i18n.Tag(),
		kbHash:           a.menusKeybindingSig(),
		hasThread:        th != nil,
		hasConversation:  th != nil || herdrOpen,
		hasWorkspace:     owner != "" || a.ux53OpenProject() != "",
		hasLocalProject:  a.ux53OpenProject() != "",
		hasPrevWorktree:  a.ux52Prev() != "",
		hasSideParent:    a.ux34Parent() != "",
		hasPRTarget:      owner != "",
		isFavorited:      th != nil && th.IsFavorited,
		isArchived:       th != nil && ux38Archived(th),
		canNewWindow:     a.nwCan(),
		sidebarShown:     a.sidebarShown,
		dockOpen:         owner != "" && art.open,
		dockFill:         owner != "" && a.bpFocusActive(),
		dockTab:          art.tab,
		canGoBack:        a.canGoBack(),
		canGoForward:     a.canGoForward(),
		previewShown:     a.bpS().shown,
		themeMode:        themeOf(a.themeSetting),
		whisperEnabled:   truthy(a.settingAt("whisper.enabled")),
		updatesSupported: aboutUpdatesEnabled(),
		multiDisplay:     displays > 1,
	}
}

// menusOpenNewWindow breaks the package-level init cycle between
// settingsCapturePages -> menusSync -> menusAppMenuBuild -> nwOpen -> View.
var menusOpenNewWindow func(*App)

func init() {
	menusOpenNewWindow = func(a *App) { a.nwOpen("") }
}

// menusAppMenuBuild constructs the complete HIG-compliant macOS menu bar and
// returns both the menu and handles for live state updates.
func (a *App) menusAppMenuBuild() (*mygo.Menu, *appMenuRefs) {
	T := i18n.T
	r := &appMenuRefs{}

	// Helper to run an action on the focused window's *App.
	run := func(fn func(t *App)) func(*mygo.MenuItem, *mygo.Window) {
		return func(_ *mygo.MenuItem, w *mygo.Window) { a.menusRunOn(w, fn) }
	}
	// Helper for window tiling / display movement.
	tile := func(label, acc, symbol, mode string) *mygo.MenuItem {
		return &mygo.MenuItem{
			Label:       label,
			Accelerator: acc,
			Symbol:      symbol,
			Click: func(_ *mygo.MenuItem, w *mygo.Window) {
				menusTile(a.menusTarget(w), mode)
			},
		}
	}
	move := func(label, acc, symbol string, dir int) *mygo.MenuItem {
		return &mygo.MenuItem{
			Label:       label,
			Accelerator: acc,
			Symbol:      symbol,
			Click: func(_ *mygo.MenuItem, w *mygo.Window) {
				menusMoveToDisplay(a.menusTarget(w), dir)
			},
		}
	}

	// 1. App menu (Suzuka)
	r.checkUpdates = &mygo.MenuItem{
		ID:     "app.checkForUpdates",
		Label:  T("menuBar.app.checkForUpdates", "Check for Updates…"),
		Symbol: "arrow.triangle.2.circlepath",
		Click: run(func(t *App) {
			t.settingsApp().showSettings("about", "")
			st := pageState[aboutPage](&t.settingsApp().sw, "about")
			t.settingsApp().aboutCheck(st)
		}),
	}
	appMenu := &mygo.MenuItem{
		ID:   "menu.app",
		Role: mygo.RoleAppMenu,
		Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			mygo.Separator(),
			{
				ID:          "app.settings",
				Label:       T("menuBar.app.settings", "Settings…"),
				Accelerator: a.menusAccel("openSettings"),
				Symbol:      "gearshape",
				Click:       run(func(t *App) { t.settingsApp().showSettings("", "") }),
			},
			r.checkUpdates,
			{
				ID:          "app.usage",
				Label:       T("menuBar.app.usageAndCosts", "Usage & Costs…"),
				Accelerator: a.menusAccel("openUsage"),
				Symbol:      "chart.bar",
				Click:       run(func(t *App) { t.openSettingsTab("usage", "") }),
			},
			mygo.Separator(),
			{Role: mygo.RoleServices},
			mygo.Separator(),
			{Role: mygo.RoleHide},
			{Role: mygo.RoleHideOthers},
			{Role: mygo.RoleUnhide},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		},
	}

	// 2. File menu
	r.newLocalChat = &mygo.MenuItem{
		ID:          "file.newLocalChat",
		Label:       T("menuBar.file.newLocalChat", "New Local Chat"),
		Accelerator: a.menusAccel("newLocalChat"),
		Symbol:      "folder.badge.plus",
		Click:       run(func(t *App) { t.ux53NewLocal() }),
	}
	r.newWindow = &mygo.MenuItem{
		ID:          "file.newWindow",
		Label:       T("menuBar.file.newWindow", "New Window"),
		Accelerator: a.menusAccel("newWindow"),
		Symbol:      "macwindow.badge.plus",
		Click:       run(func(t *App) { menusOpenNewWindow(t) }),
	}
	r.openInEditor = &mygo.MenuItem{
		ID:          "file.openInEditor",
		Label:       T("menuBar.file.openInEditor", "Open in Editor"),
		Accelerator: a.menusAccel("openInEditor"),
		Symbol:      "chevron.left.forwardslash.chevron.right",
		Click:       run(func(t *App) { t.ux17OpenEditor() }),
	}
	exportItem := func(id, label, symbol string, kind int) *mygo.MenuItem {
		return &mygo.MenuItem{
			ID:     id,
			Label:  label,
			Symbol: symbol,
			Click: run(func(t *App) {
				if th := t.threadByID(t.current); th != nil {
					t.exExport(th.ID, sbTitle(th), kind)
				}
			}),
		}
	}
	r.exportMD = exportItem("file.export.md", T("menuBar.file.exportMarkdown", "Markdown…"), "doc.text", exMarkdown)
	r.exportMDFull = exportItem("file.export.mdFull", T("menuBar.file.exportMarkdownFull", "Markdown with Thinking & Tools…"), "doc.richtext", exMarkdownFull)
	r.exportJSON = exportItem("file.export.json", T("menuBar.file.exportJson", "JSON…"), "curlybraces", exJSON)
	r.exportSub = &mygo.MenuItem{
		ID:      "file.export",
		Label:   T("menuBar.file.exportConversation", "Export Conversation"),
		Symbol:  "square.and.arrow.up",
		Submenu: []*mygo.MenuItem{r.exportMD, r.exportMDFull, r.exportJSON},
	}
	fileMenu := &mygo.MenuItem{
		ID:    "menu.file",
		Label: T("menuBar.file.title", "File"),
		Submenu: []*mygo.MenuItem{
			{
				ID:          "file.newChat",
				Label:       T("menuBar.file.newChat", "New Chat"),
				Accelerator: a.menusAccel("newChatThread"),
				Symbol:      "square.and.pencil",
				Click: run(func(t *App) {
					if !t.hdncNewChat() {
						t.newChat()
					}
				}),
			},
			{
				ID:          "file.newChatWithoutProject",
				Label:       T("menuBar.file.newChatWithoutProject", "New Chat Without Project"),
				Accelerator: a.menusAccel("newChatWithoutProject"),
				Symbol:      "bubble.left",
				Click:       run(func(t *App) { t.ux17NewChatNoProject() }),
			},
			r.newLocalChat,
			r.newWindow,
			mygo.Separator(),
			{
				ID:     "file.openFolderOrFile",
				Label:  T("menuBar.file.openFolderOrFile", "Open Folder or File…"),
				Symbol: "folder",
				Click: func(_ *mygo.MenuItem, w *mygo.Window) {
					t := a.menusTargetApp(w)
					win := a.menusTarget(w)
					go func() {
						paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Multiple: true})
						if err != nil || len(paths) == 0 {
							return
						}
						t.update(func() {
							for _, p := range paths {
								t.openPathRequest(p)
							}
						})
					}()
				},
			},
			r.openInEditor,
			mygo.Separator(),
			r.exportSub,
			mygo.Separator(),
			{
				ID:          "file.closeWindow",
				Label:       T("menuBar.file.closeWindow", "Close Window"),
				Accelerator: "CmdOrCtrl+W",
				Click:       func(_ *mygo.MenuItem, w *mygo.Window) { a.menusCloseKey(w) },
			},
		},
	}

	// 3. Edit menu (standard AppKit roles + HIG Find submenu + Speech)
	r.searchInProject = &mygo.MenuItem{
		ID:          "edit.find.project",
		Label:       T("menuBar.edit.searchInProject", "Search in Project…"),
		Accelerator: a.menusAccel("projectSearch"),
		Symbol:      "doc.text.magnifyingglass",
		Click:       run(func(t *App) { t.ux18ToggleSearch() }),
	}
	editMenu := &mygo.MenuItem{
		ID:   "menu.edit",
		Role: mygo.RoleEditMenu,
		Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleUndo},
			{Role: mygo.RoleRedo},
			mygo.Separator(),
			{Role: mygo.RoleCut},
			{Role: mygo.RoleCopy},
			{Role: mygo.RolePaste},
			{Role: mygo.RolePasteAndMatchStyle},
			{Role: mygo.RoleDelete},
			{Role: mygo.RoleSelectAll},
			mygo.Separator(),
			{
				ID:     "edit.find",
				Label:  T("menuBar.edit.find", "Find"),
				Symbol: "magnifyingglass",
				Submenu: []*mygo.MenuItem{
					{
						ID:          "edit.find.conversation",
						Label:       T("menuBar.edit.findInConversation", "Find in Conversation…"),
						Accelerator: a.menusAccel("searchThreads"),
						Symbol:      "magnifyingglass",
						Click: run(func(t *App) {
							if !t.findKey(t.find.focused) {
								t.openPalette()
							}
						}),
					},
					{
						ID:          "edit.find.conversations",
						Label:       T("menuBar.edit.searchConversations", "Search Conversations…"),
						Accelerator: a.menusAccel("commandPalette"),
						Symbol:      "command",
						Click: run(func(t *App) {
							if t.pal.open {
								t.closePalette()
							} else {
								t.openPalette()
							}
						}),
					},
					r.searchInProject,
				},
			},
			mygo.Separator(),
			{
				Label: T("menuBar.edit.speech", "Speech"),
				Submenu: []*mygo.MenuItem{
					{Role: mygo.RoleStartSpeaking},
					{Role: mygo.RoleStopSpeaking},
				},
			},
		},
	}

	// 4. View menu (reuses fa6ViewMenu zoom/reload/devtools/fullscreen + HIG sidebar/panel/appearance)
	viewMenu := a.menusViewMenu(r, run)

	// 5. Chat menu (App-specific menu #1)
	voiceAccel := ""
	if truthy(a.settingAt("whisper.enabled")) {
		voiceAccel = a.menusAccel("toggleWhisper")
	}
	r.toggleVoice = &mygo.MenuItem{
		ID:          "chat.toggleVoice",
		Label:       T("menuBar.chat.toggleVoiceInput", "Toggle Voice Input"),
		Accelerator: voiceAccel,
		Symbol:      "mic",
		Click: run(func(t *App) {
			if fn := palHooks["toggle-whisper"]; fn != nil {
				fn(t)
			}
		}),
	}
	r.sideChat = &mygo.MenuItem{
		ID:          "chat.sideChat",
		Label:       T("menuBar.chat.sideChat", "Side Chat"),
		Accelerator: a.menusAccel("sideChat"),
		Symbol:      "rectangle.split.2x1",
		Click: run(func(t *App) {
			if parent := t.ux34Parent(); parent != "" {
				t.ux34Toggle(parent)
			}
		}),
	}
	r.favorite = &mygo.MenuItem{
		ID:          "chat.favorite",
		Label:       T("menuBar.chat.favorite", "Add to Favorites"),
		Accelerator: a.menusAccel("favoriteThread"),
		Symbol:      "star",
		Click: run(func(t *App) {
			if t.current != "" {
				t.sbToggleFavorite(t.current)
			}
		}),
	}
	r.regenTitle = &mygo.MenuItem{
		ID:          "chat.regenerateTitle",
		Label:       T("menuBar.chat.regenerateTitle", "Regenerate Title"),
		Accelerator: a.menusAccel("regenerateTitle"),
		Symbol:      "sparkles",
		Click: run(func(t *App) {
			if t.current != "" {
				t.ux23RegenTitle(t.current)
			}
		}),
	}
	r.markDone = &mygo.MenuItem{
		ID:          "chat.markDone",
		Label:       T("menuBar.chat.markDoneAndNext", "Mark Done and Next"),
		Accelerator: a.menusAccel("settleThread"),
		Symbol:      "checkmark.circle",
		Click: run(func(t *App) {
			if t.current != "" {
				t.ux17Settle()
			}
		}),
	}
	r.prevTurn = &mygo.MenuItem{
		ID:          "chat.prevTurn",
		Label:       T("menuBar.chat.previousTurn", "Previous Turn"),
		Accelerator: a.menusAccel("previousTurn"),
		Symbol:      "arrow.up",
		Click: run(func(t *App) {
			if t.current != "" {
				t.ux28StepTurn(-1)
			}
		}),
	}
	r.nextTurn = &mygo.MenuItem{
		ID:          "chat.nextTurn",
		Label:       T("menuBar.chat.nextTurn", "Next Turn"),
		Accelerator: a.menusAccel("nextTurn"),
		Symbol:      "arrow.down",
		Click: run(func(t *App) {
			if t.current != "" {
				t.ux28StepTurn(1)
			}
		}),
	}
	r.copyThreadRef = &mygo.MenuItem{
		ID:          "chat.copyThreadRef",
		Label:       T("menuBar.chat.copyThreadReference", "Copy Thread Reference"),
		Accelerator: a.menusAccel("copyThreadReference"),
		Symbol:      "link",
		Click: run(func(t *App) {
			if t.current != "" {
				mygo.Clipboard.WriteText(t.ux17ThreadRef(t.current))
			}
		}),
	}
	r.copyPRNumber = &mygo.MenuItem{
		ID:          "chat.copyPRNumber",
		Label:       T("menuBar.chat.copyPRNumber", "Copy PR Number"),
		Accelerator: a.menusAccel("copyPRNumber"),
		Symbol:      "number",
		Click: run(func(t *App) {
			if t.artOwner() != "" {
				t.ux51CopyPR(nil)
			}
		}),
	}
	r.archiveConv = &mygo.MenuItem{
		ID:          "chat.archive",
		Label:       T("menuBar.chat.archiveConversation", "Archive Conversation"),
		Accelerator: a.menusAccel("archiveConversation"),
		Symbol:      "archivebox",
		Click:       run(func(t *App) { t.convArchiveKey() }),
	}
	r.deleteConv = &mygo.MenuItem{
		ID:          "chat.delete",
		Label:       T("menuBar.chat.deleteConversation", "Delete Conversation"),
		Accelerator: a.menusAccel("deleteConversation"),
		Symbol:      "trash",
		Click:       run(func(t *App) { t.convDeleteKey() }),
	}
	chatMenu := &mygo.MenuItem{
		ID:    "menu.chat",
		Label: T("menuBar.chat.title", "Chat"),
		Submenu: []*mygo.MenuItem{
			{
				ID:          "chat.focusInput",
				Label:       T("menuBar.chat.focusInput", "Focus Input"),
				Accelerator: a.menusAccel("focusInput"),
				Symbol:      "character.cursor.ibeam",
				Click: run(func(t *App) {
					if bs := t.bpS(); bs.shown && t.f6.inDock {
						bs.addrFocus = true
						return
					}
					t.chatComposerFocus()
				}),
			},
			{
				ID:          "chat.chooseModel",
				Label:       T("menuBar.chat.chooseModel", "Choose Model…"),
				Accelerator: a.menusAccel("modelPicker"),
				Symbol:      "cpu",
				Click: run(func(t *App) {
					t.cmp.modelOpen = !t.cmp.modelOpen
					t.cmp.modelFor = t.current
					if t.cmp.modelOpen {
						t.cmp.modelQ, t.cmp.modelHi = "", 0
					}
				}),
			},
			{
				ID:          "chat.reasoningEffort",
				Label:       T("menuBar.chat.cycleReasoningEffort", "Cycle Reasoning Effort"),
				Accelerator: a.menusAccel("reasoningEffort"),
				Symbol:      "brain",
				Click:       run(func(t *App) { t.ux15StepEffort() }),
			},
			{
				// Intentionally no Cmd+S global accelerator so Settings window's Cmd+S save
				// and shortcut recording are never hijacked.
				ID:     "chat.stashDraft",
				Label:  T("menuBar.chat.stashDraft", "Stash or Restore Draft"),
				Symbol: "tray.and.arrow.down",
				Click: run(func(t *App) {
					text := t.draft[t.current]
					if t.stashKey(&text, time.Now()) {
						t.draft[t.current] = text
					}
				}),
			},
			r.toggleVoice,
			mygo.Separator(),
			r.sideChat,
			r.favorite,
			r.regenTitle,
			r.markDone,
			mygo.Separator(),
			{
				ID:          "chat.prevThread",
				Label:       T("menuBar.chat.previousThread", "Previous Thread"),
				Accelerator: a.menusAccel("previousThread"),
				Symbol:      "chevron.up",
				Click:       run(func(t *App) { t.palStepThread(-1) }),
			},
			{
				ID:          "chat.nextThread",
				Label:       T("menuBar.chat.nextThread", "Next Thread"),
				Accelerator: a.menusAccel("nextThread"),
				Symbol:      "chevron.down",
				Click:       run(func(t *App) { t.palStepThread(1) }),
			},
			r.prevTurn,
			r.nextTurn,
			mygo.Separator(),
			r.copyThreadRef,
			r.copyPRNumber,
			mygo.Separator(),
			r.archiveConv,
			r.deleteConv,
		},
	}

	// 6. Workspace menu (App-specific menu #2)
	r.findFile = &mygo.MenuItem{
		ID:          "workspace.findFile",
		Label:       T("menuBar.workspace.findFile", "Find File…"),
		Accelerator: a.menusAccel("filePicker"),
		Symbol:      "doc.text.magnifyingglass",
		Click:       run(func(t *App) { t.ux17FilePicker() }),
	}
	r.switchBranch = &mygo.MenuItem{
		ID:          "workspace.switchBranch",
		Label:       T("menuBar.workspace.switchBranch", "Switch Branch…"),
		Accelerator: a.menusAccel("branchPicker"),
		Symbol:      "arrow.triangle.branch",
		Click:       run(func(t *App) { t.ux17BranchPicker() }),
	}
	r.prevWorktree = &mygo.MenuItem{
		ID:          "workspace.prevWorktree",
		Label:       T("menuBar.workspace.previousWorktree", "New Chat in Previous Worktree"),
		Accelerator: a.menusAccel("previousWorktree"),
		Symbol:      "arrow.uturn.backward.circle",
		Click:       run(func(t *App) { t.ux52NewInPrev() }),
	}
	r.runLastAction = &mygo.MenuItem{
		ID:          "workspace.runLastAction",
		Label:       T("menuBar.workspace.runLastAction", "Run Last Action"),
		Accelerator: a.menusAccel("runAction"),
		Symbol:      "play",
		Click:       run(func(t *App) { t.ux35RunLast() }),
	}
	workspaceMenu := &mygo.MenuItem{
		ID:    "menu.workspace",
		Label: T("menuBar.workspace.title", "Workspace"),
		Submenu: []*mygo.MenuItem{
			{
				ID:          "workspace.selectProject",
				Label:       T("menuBar.workspace.selectProject", "Select Project…"),
				Accelerator: a.menusAccel("workspacePicker"),
				Symbol:      "folder",
				Click:       run(func(t *App) { t.ux17ToggleWorkspace() }),
			},
			{
				ID:     "workspace.addProject",
				Label:  T("menuBar.workspace.addProject", "Add Project…"),
				Symbol: "folder.badge.plus",
				Click:  run(func(t *App) { t.sbAddProject() }),
			},
			mygo.Separator(),
			r.findFile,
			r.switchBranch,
			r.prevWorktree,
			mygo.Separator(),
			r.runLastAction,
		},
	}

	// 7. Window menu (RoleWindow registers with AppKit setWindowsMenu:)
	r.moveNextDisplay = move(T("menuBar.window.moveNextDisplay", "Move to Next Display"), "Ctrl+Alt+Cmd+Right", "rectangle.on.rectangle.angled", 1)
	r.movePrevDisplay = move(T("menuBar.window.movePrevDisplay", "Move to Previous Display"), "Ctrl+Alt+Cmd+Left", "rectangle.on.rectangle", -1)
	windowMenu := &mygo.MenuItem{
		ID:   "menu.window",
		Role: mygo.RoleWindow,
		Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleMinimize},
			{Role: mygo.RoleZoom},
			mygo.Separator(),
			{
				ID:     "window.moveAndResize",
				Label:  T("menuBar.window.moveAndResize", "Move & Resize"),
				Symbol: "macwindow",
				Submenu: []*mygo.MenuItem{
					tile(T("menuBar.window.fill", "Fill"), "Ctrl+Alt+Return", "rectangle.inset.filled", "fill"),
					tile(T("menuBar.window.center", "Center"), "Ctrl+Alt+C", "rectangle.center.inset.filled", "center"),
					mygo.Separator(),
					tile(T("menuBar.window.leftHalf", "Left Half"), "Ctrl+Alt+Left", "rectangle.lefthalf.inset.filled", "left"),
					tile(T("menuBar.window.rightHalf", "Right Half"), "Ctrl+Alt+Right", "rectangle.righthalf.inset.filled", "right"),
					tile(T("menuBar.window.topHalf", "Top Half"), "Ctrl+Alt+Up", "rectangle.tophalf.inset.filled", "top"),
					tile(T("menuBar.window.bottomHalf", "Bottom Half"), "Ctrl+Alt+Down", "rectangle.bottomhalf.inset.filled", "bottom"),
					mygo.Separator(),
					r.moveNextDisplay,
					r.movePrevDisplay,
				},
			},
			mygo.Separator(),
			{
				ID:     "window.quickChat",
				Label:  T("menuBar.window.quickChat", "Quick Chat"),
				Symbol: "bolt",
				Click:  run(func(t *App) { t.nwRoot().qwQcShow() }),
			},
			{
				ID:     "window.localComputer",
				Label:  T("menuBar.window.localComputer", "Suzuka on This Computer"),
				Symbol: "desktopcomputer",
				Click: func(*mygo.MenuItem, *mygo.Window) {
					a.updRestoreCancelOSWorkspace("menu-show")
					a.gd1ShowLocal()
				},
			},
			mygo.Separator(),
			{Role: mygo.RoleFront},
		},
	}

	// 8. Help menu (RoleHelp registers with AppKit setHelpMenu: for native search)
	helpMenu := &mygo.MenuItem{
		ID:   "menu.help",
		Role: mygo.RoleHelp,
		Submenu: []*mygo.MenuItem{
			{
				// Accelerator Cmd+K lives on Edit > Find > Search Conversations…
				// to avoid duplicate NSMenuItem key equivalents.
				ID:     "help.commandPalette",
				Label:  T("menuBar.help.commandPalette", "Command Palette…"),
				Symbol: "command",
				Click: run(func(t *App) {
					if t.pal.open {
						t.closePalette()
					} else {
						t.openPalette()
					}
				}),
			},
			{
				ID:     "help.keyboardShortcuts",
				Label:  T("menuBar.help.keyboardShortcuts", "Keyboard Shortcuts…"),
				Symbol: "keyboard",
				Click:  run(func(t *App) { t.openSettingsTab("keybindings", "") }),
			},
			mygo.Separator(),
			{
				ID:     "help.openLogsFolder",
				Label:  T("menuBar.help.openLogsFolder", "Open Logs Folder"),
				Symbol: "doc.text.magnifyingglass",
				Click:  func(*mygo.MenuItem, *mygo.Window) { go fa6OpenLogs() },
			},
			{
				ID:     "help.whatsNew",
				Label:  T("menuBar.help.whatsNew", "What's New"),
				Symbol: "sparkles",
				Click:  run(func(t *App) { t.openSettingsTab("about", "") }),
			},
			mygo.Separator(),
			{
				ID:     "help.sendFeedback",
				Label:  T("menuBar.help.sendFeedback", "Send Feedback…"),
				Symbol: "exclamationmark.bubble",
				Click:  func(*mygo.MenuItem, *mygo.Window) { openExternal(aboutFeedbackURL) },
			},
			{
				ID:     "help.discord",
				Label:  T("menuBar.help.discordCommunity", "Discord Community…"),
				Symbol: "bubble.left.and.bubble.right",
				Click:  func(*mygo.MenuItem, *mygo.Window) { openExternal(aboutDiscordURL) },
			},
		},
	}

	m := mygo.NewMenu([]*mygo.MenuItem{
		appMenu,
		fileMenu,
		editMenu,
		viewMenu,
		chatMenu,
		workspaceMenu,
		windowMenu,
		helpMenu,
	})
	return m, r
}

// menusViewMenu builds the View menu with sidebar, workspace panel, navigation,
// appearance, zoom, preview reload, DevTools, and Full Screen.
func (a *App) menusViewMenu(r *appMenuRefs, run func(func(t *App)) func(*mygo.MenuItem, *mygo.Window)) *mygo.MenuItem {
	T := i18n.T
	zoom := func(role mygo.MenuRole, dir int) *mygo.MenuItem {
		return &mygo.MenuItem{Role: role, Click: func(*mygo.MenuItem, *mygo.Window) {
			if dir != 0 {
				a.fa6Zoom(dir)
				return
			}
			a.update(func() {
				if !a.lgToCommander() {
					a.fa6Zoom(0)
				}
			})
		}}
	}
	themeItem := func(id, label, val string) *mygo.MenuItem {
		return &mygo.MenuItem{
			ID:    id,
			Label: label,
			Type:  mygo.MenuItemRadio,
			Click: run(func(t *App) { t.nwRoot().a2PutTheme(val) }),
		}
	}

	r.sidebarToggle = &mygo.MenuItem{
		ID:          "view.sidebar",
		Label:       T("menuBar.view.hideSidebar", "Hide Sidebar"),
		Accelerator: a.menusAccel("toggleSidebar"),
		Symbol:      "sidebar.left",
		Click:       run(func(t *App) { t.sidebarShown = !t.sidebarShown }),
	}
	r.dockToggle = &mygo.MenuItem{
		ID:          "view.workspacePanel",
		Label:       T("menuBar.view.showWorkspacePanel", "Show Workspace Panel"),
		Accelerator: a.menusAccel("toggleArtifacts"),
		Symbol:      "sidebar.right",
		Click:       run(func(t *App) { t.ux17DockToggle() }),
	}
	r.dockFill = &mygo.MenuItem{
		ID:          "view.workspacePanelFill",
		Label:       T("menuBar.view.fillWorkspacePanel", "Fill With Workspace Panel"),
		Accelerator: a.menusAccel("toggleDockFill"),
		Symbol:      "arrow.up.left.and.arrow.down.right",
		Click:       run(func(t *App) { t.ux17DockFill() }),
	}
	r.dockTerminal = &mygo.MenuItem{
		ID:          "view.terminal",
		Label:       T("menuBar.view.terminal", "Terminal"),
		Type:        mygo.MenuItemCheckbox,
		Accelerator: a.menusAccel("toggleTerminal"),
		Symbol:      "terminal",
		Click:       run(func(t *App) { t.ux17DockTab(artTabTerminal) }),
	}
	r.dockChanges = &mygo.MenuItem{
		ID:          "view.changes",
		Label:       T("menuBar.view.changes", "Changes"),
		Type:        mygo.MenuItemCheckbox,
		Accelerator: a.menusAccel("toggleDiff"),
		Symbol:      "doc.badge.gearshape",
		Click:       run(func(t *App) { t.ux17DockTab(artTabDiff) }),
	}
	r.dockPreview = &mygo.MenuItem{
		ID:          "view.preview",
		Label:       T("menuBar.view.preview", "Preview"),
		Type:        mygo.MenuItemCheckbox,
		Accelerator: a.menusAccel("togglePreview"),
		Symbol:      "safari",
		Click:       run(func(t *App) { t.ux17DockTab(artTabPreview) }),
	}
	r.goBack = &mygo.MenuItem{
		ID:          "view.back",
		Label:       T("menuBar.view.back", "Back"),
		Accelerator: a.menusAccel("goBack"),
		Symbol:      "chevron.left",
		Click:       run(func(t *App) { t.goBack() }),
	}
	r.goForward = &mygo.MenuItem{
		ID:          "view.forward",
		Label:       T("menuBar.view.forward", "Forward"),
		Accelerator: a.menusAccel("goForward"),
		Symbol:      "chevron.right",
		Click:       run(func(t *App) { t.goForward() }),
	}
	r.themeSystem = themeItem("view.theme.system", T("menuBar.view.themeSystem", "System"), "system")
	r.themeLight = themeItem("view.theme.light", T("menuBar.view.themeLight", "Light"), "light")
	r.themeDark = themeItem("view.theme.dark", T("menuBar.view.themeDark", "Dark"), "dark")
	r.themeSoftDark = themeItem("view.theme.softDark", T("menuBar.view.themeSoftDark", "Soft Dark"), themeSoftDark)
	r.reloadPreview = &mygo.MenuItem{
		ID:    "view.reloadPreview",
		Role:  mygo.RoleReload,
		Label: T("menuBar.view.reloadPreview", "Reload Preview"),
		Click: run(func(t *App) { t.bpReloadShown() }),
	}

	return &mygo.MenuItem{
		ID:   "menu.view",
		Role: mygo.RoleViewMenu,
		Submenu: []*mygo.MenuItem{
			r.sidebarToggle,
			{
				ID:          "view.switchSidebar",
				Label:       T("menuBar.view.switchSidebar", "Switch Sidebar"),
				Accelerator: a.menusAccel("switchSidebar"),
				Symbol:      "arrow.left.arrow.right",
				Click:       run(func(t *App) { t.menusSwitchSidebar() }),
			},
			mygo.Separator(),
			r.dockToggle,
			r.dockFill,
			r.dockTerminal,
			r.dockChanges,
			r.dockPreview,
			mygo.Separator(),
			r.goBack,
			r.goForward,
			mygo.Separator(),
			{
				ID:     "view.appearance",
				Label:  T("menuBar.view.appearance", "Appearance"),
				Symbol: "paintbrush",
				Submenu: []*mygo.MenuItem{
					r.themeSystem,
					r.themeLight,
					r.themeDark,
					r.themeSoftDark,
					mygo.Separator(),
					{
						ID:          "view.theme.picker",
						Label:       T("menuBar.view.chooseColorTheme", "Choose Color Theme…"),
						Accelerator: a.menusAccel("themePicker"),
						Symbol:      "swatchpalette",
						Click: run(func(t *App) {
							dark, forced := themeForced(t.themeSetting)
							if !forced {
								dark = mygo.Theme.IsDark()
							}
							t.ux19ToggleThemes(dark)
						}),
					},
					{
						ID:          "view.theme.cycle",
						Label:       T("menuBar.view.cycleAppearance", "Cycle Appearance"),
						Accelerator: a.menusAccel("cycleTheme"),
						Symbol:      "circle.lefthalf.filled",
						Click:       run(func(t *App) { t.ux15CycleTheme() }),
					},
				},
			},
			mygo.Separator(),
			zoom(mygo.RoleResetZoom, 0),
			zoom(mygo.RoleZoomIn, 1),
			zoom(mygo.RoleZoomOut, -1),
			mygo.Separator(),
			r.reloadPreview,
			// No Force Reload: its ⇧⌘R belongs to Workspace > Run Last Action.
			{Role: mygo.RoleToggleDevTools},
			mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen},
		},
	}
}

// menusSwitchSidebar switches the sidebar between Suzuka and Herdr, matching
// the Cmd+Shift+A handler in hds_state.go.
func (a *App) menusSwitchSidebar() {
	r := a.nwRoot()
	route := a.cvRoute()
	if !a.hdsShownAlmaOn() {
		if hdsAlmaRoute(route) {
			r.hdsReplace(r.hdsSidePath(true))
		} else if hdsOnScreen(route) {
			r.navigate(r.hdsSidePath(true))
		}
		return
	}
	if a.hdsMergeHeld() {
		a.hds.mergeStay = false
	} else if a.hdsSideHold() != hdsHoldNone {
		a.hds.sideHold = hdsHoldNone
	} else if hdsOnScreen(route) {
		a.navigate(a.hdsSidePath(false))
	} else {
		r.navigate(r.hdsSidePath(true))
	}
}

// menusAppMenuApplyState updates dynamic labels, checkmarks, symbols, and
// enabled/disabled states on existing menu items without rebuilding the menu.
func menusAppMenuApplyState(r *appMenuRefs, snap appMenuSnap) {
	if r == nil {
		return
	}
	T := i18n.T

	r.checkUpdates.SetEnabled(snap.updatesSupported)

	r.newLocalChat.SetEnabled(snap.hasLocalProject)
	r.newWindow.SetEnabled(snap.canNewWindow)
	r.openInEditor.SetEnabled(snap.hasWorkspace)
	r.exportSub.SetEnabled(snap.hasThread)
	r.exportMD.SetEnabled(snap.hasThread)
	r.exportMDFull.SetEnabled(snap.hasThread)
	r.exportJSON.SetEnabled(snap.hasThread)

	r.searchInProject.SetEnabled(snap.hasWorkspace)

	if snap.sidebarShown {
		r.sidebarToggle.SetLabel(T("menuBar.view.hideSidebar", "Hide Sidebar"))
	} else {
		r.sidebarToggle.SetLabel(T("menuBar.view.showSidebar", "Show Sidebar"))
	}
	r.dockToggle.SetEnabled(snap.hasPRTarget)
	if snap.dockOpen {
		r.dockToggle.SetLabel(T("menuBar.view.hideWorkspacePanel", "Hide Workspace Panel"))
	} else {
		r.dockToggle.SetLabel(T("menuBar.view.showWorkspacePanel", "Show Workspace Panel"))
	}
	r.dockFill.SetEnabled(snap.hasPRTarget)
	if snap.dockFill {
		r.dockFill.SetLabel(T("menuBar.view.restoreWorkspacePanel", "Restore Workspace Panel"))
	} else {
		r.dockFill.SetLabel(T("menuBar.view.fillWorkspacePanel", "Fill With Workspace Panel"))
	}
	r.dockTerminal.SetEnabled(snap.hasPRTarget)
	r.dockTerminal.SetChecked(snap.dockOpen && snap.dockTab == artTabTerminal)
	r.dockChanges.SetEnabled(snap.hasPRTarget)
	r.dockChanges.SetChecked(snap.dockOpen && snap.dockTab == artTabDiff)
	r.dockPreview.SetEnabled(snap.hasPRTarget)
	r.dockPreview.SetChecked(snap.dockOpen && snap.dockTab == artTabPreview)

	r.goBack.SetEnabled(snap.canGoBack)
	r.goForward.SetEnabled(snap.canGoForward)

	r.themeSystem.SetChecked(snap.themeMode == "system")
	r.themeLight.SetChecked(snap.themeMode == "light")
	r.themeDark.SetChecked(snap.themeMode == "dark")
	r.themeSoftDark.SetChecked(snap.themeMode == themeSoftDark)
	r.reloadPreview.SetEnabled(snap.previewShown)

	r.toggleVoice.SetEnabled(snap.whisperEnabled)
	r.sideChat.SetEnabled(snap.hasSideParent)
	r.favorite.SetEnabled(snap.hasThread)
	if snap.isFavorited {
		r.favorite.SetLabel(T("menuBar.chat.unfavorite", "Remove from Favorites"))
		r.favorite.SetSymbol("star.fill")
	} else {
		r.favorite.SetLabel(T("menuBar.chat.favorite", "Add to Favorites"))
		r.favorite.SetSymbol("star")
	}
	r.regenTitle.SetEnabled(snap.hasThread)
	r.markDone.SetEnabled(snap.hasThread)
	r.prevTurn.SetEnabled(snap.hasThread)
	r.nextTurn.SetEnabled(snap.hasThread)
	r.copyThreadRef.SetEnabled(snap.hasThread)
	r.copyPRNumber.SetEnabled(snap.hasPRTarget)
	r.archiveConv.SetEnabled(snap.hasConversation)
	if snap.isArchived {
		r.archiveConv.SetLabel(T("menuBar.chat.unarchiveConversation", "Unarchive Conversation"))
	} else {
		r.archiveConv.SetLabel(T("menuBar.chat.archiveConversation", "Archive Conversation"))
	}
	r.deleteConv.SetEnabled(snap.hasConversation)

	r.findFile.SetEnabled(snap.hasPRTarget)
	r.switchBranch.SetEnabled(snap.hasPRTarget)
	r.prevWorktree.SetEnabled(snap.hasPrevWorktree)
	r.runLastAction.SetEnabled(snap.hasThread)

	r.moveNextDisplay.SetEnabled(snap.multiDisplay)
	r.movePrevDisplay.SetEnabled(snap.multiDisplay)
}

// menusSyncLocale keeps MyGo's native role menu strings aligned with i18n.
func (a *App) menusSyncLocale(lang, tag string) {
	if !mygo.App.IsReady() {
		return
	}
	s := &a.menus.sys
	if !s.localesRegistered {
		s.localesRegistered = true
		mygo.App.SetLanguages("en", "zh-Hans", "zh-Hant", "ja", "ru")
	}
	want := menusLocaleTag(lang, tag)
	if want == s.mygoLocale {
		return
	}
	s.mygoLocale = want
	mygo.App.SetLocale(want)
}

// menusAppMenuSync keeps the macOS menu bar and Dock menu in sync with
// language, keybindings, and UI state. Called every frame from menusSync.
func (a *App) menusAppMenuSync() {
	if runtime.GOOS != "darwin" || !a.menusLive() || a.nwExtra() {
		return
	}
	s := &a.menus.sys
	snap := a.menusBarSnap()
	if s.barRefs != nil && snap == s.barSnap {
		return
	}
	needRebuild := s.barRefs == nil ||
		snap.lang != s.barSnap.lang ||
		snap.tag != s.barSnap.tag ||
		snap.kbHash != s.barSnap.kbHash
	if needRebuild {
		a.menusSyncLocale(snap.lang, snap.tag)
		m, refs := a.menusAppMenuBuild()
		menusAppMenuApplyState(refs, snap)
		mygo.App.SetMenu(m)
		s.barRefs = refs
		s.barSnap = snap
		a.menusDockMenu()
		return
	}
	menusAppMenuApplyState(s.barRefs, snap)
	s.barSnap = snap
}

// menusDockMenu installs the macOS Dock icon right-click menu in the current
// language (Apple HIG: expose core actions in Dock menu alongside MenuBarExtra).
func (a *App) menusDockMenu() {
	if runtime.GOOS != "darwin" || !a.menusLive() {
		return
	}
	T := i18n.T
	key := fmt.Sprintf("%s:%s", i18n.Language(), i18n.Tag())
	if key == a.menus.sys.dockMenu {
		return
	}
	a.menus.sys.dockMenu = key
	click := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { a.update(fn) }
	}
	mygo.App.Dock.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: T("menuBar.dock.newChat", "New Chat"),
			Click: click(func() {
				a.menusShowWindow()
				if !a.hdncNewChat() {
					a.newChat()
				}
			}),
		},
		{
			Label: T("menuBar.dock.newWindow", "New Window"),
			Click: click(func() { menusOpenNewWindow(a) }),
		},
		{
			Label: T("menuBar.dock.quickChat", "Quick Chat"),
			Click: click(a.qwQcShow),
		},
		mygo.Separator(),
		{
			Label: T("menuBar.dock.settings", "Settings…"),
			Click: click(func() { a.showSettings("", "") }),
		},
	}))
}
