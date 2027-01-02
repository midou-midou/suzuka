package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo"

	"suzuka/apps/desktop/internal/i18n"
)

func TestMenusBarHIGStructureAndRoles(t *testing.T) {
	prev := i18n.Language()
	i18n.SetLanguage("en")
	t.Cleanup(func() { i18n.SetLanguage(prev) })

	a := New()
	m, _ := a.menusAppMenuBuild()
	items := m.Items()
	if len(items) != 8 {
		t.Fatalf("top-level menu count = %d, want 8", len(items))
	}

	wantOrder := []struct {
		id    string
		role  mygo.MenuRole
		label string
	}{
		{"menu.app", mygo.RoleAppMenu, ""},
		{"menu.file", "", "File"},
		{"menu.edit", mygo.RoleEditMenu, ""},
		{"menu.view", mygo.RoleViewMenu, ""},
		{"menu.chat", "", "Chat"},
		{"menu.workspace", "", "Workspace"},
		{"menu.window", mygo.RoleWindow, ""},
		{"menu.help", mygo.RoleHelp, ""},
	}
	for i, w := range wantOrder {
		got := items[i]
		if got.ID != w.id {
			t.Errorf("top[%d].ID = %q, want %q", i, got.ID, w.id)
		}
		if w.role != "" && got.Role != w.role {
			t.Errorf("top[%d].Role = %q, want %q", i, got.Role, w.role)
		}
		if w.label != "" && got.Label != w.label {
			t.Errorf("top[%d].Label = %q, want %q", i, got.Label, w.label)
		}
	}

	// App menu must contain Settings… right after About + separator, and Check for Updates….
	if it := m.ItemByID("app.settings"); it == nil || it.Label != "Settings…" || it.Symbol == "" {
		t.Fatalf("app.settings = %+v, want Settings… with SF Symbol", it)
	}
	if it := m.ItemByID("app.checkForUpdates"); it == nil {
		t.Fatalf("missing app.checkForUpdates")
	}

	// Window menu must nest tiling under Move & Resize.
	mr := m.ItemByID("window.moveAndResize")
	if mr == nil || len(mr.Submenu) < 8 {
		t.Fatalf("window.moveAndResize missing or incomplete: %+v", mr)
	}
}

func TestMenusBarNoDuplicateOrConflictingAccelerators(t *testing.T) {
	prev := i18n.Language()
	i18n.SetLanguage("en")
	t.Cleanup(func() { i18n.SetLanguage(prev) })

	a := New()
	a.settingsTree = map[string]any{"whisper": map[string]any{"enabled": true}}
	m, _ := a.menusAppMenuBuild()

	seen := map[string]string{}
	var walk func(list []*mygo.MenuItem)
	walk = func(list []*mygo.MenuItem) {
		for _, it := range list {
			if it.Role == mygo.RoleForceReload {
				t.Errorf("menu contains RoleForceReload, which conflicts with Run Last Action (Cmd+Shift+R)")
			}
			if it.ID == "chat.stashDraft" && it.Accelerator != "" {
				t.Errorf("chat.stashDraft should not claim global Cmd+S accelerator, got %q", it.Accelerator)
			}
			if acc := strings.ToLower(strings.TrimSpace(it.Accelerator)); acc != "" {
				if prevLabel, dup := seen[acc]; dup {
					t.Errorf("duplicate accelerator %q on %q and %q", it.Accelerator, prevLabel, it.Label)
				}
				seen[acc] = it.Label
			}
			if len(it.Submenu) > 0 {
				walk(it.Submenu)
			}
		}
	}
	walk(m.Items())

	// Custom keybinding override and unassign propagate to built menu.
	a.settingsTree = map[string]any{
		"keybindings": map[string]any{
			"newChatThread": "Cmd+Shift+T",
			"openUsage":     "",
		},
	}
	m2, _ := a.menusAppMenuBuild()
	if got := m2.ItemByID("file.newChat").Accelerator; got != "Cmd+Shift+T" {
		t.Errorf("custom newChatThread accel = %q, want Cmd+Shift+T", got)
	}
	if got := m2.ItemByID("app.usage").Accelerator; got != "" {
		t.Errorf("unassigned openUsage accel = %q, want empty", got)
	}
}

func TestMenusMyGoAccelAndLocaleTag(t *testing.T) {
	accelCases := [][2]string{
		{"Enter", ""},
		{"", ""},
		{"Cmd+N", "Cmd+N"},
		{"Cmd+Alt+ArrowUp", "Cmd+Alt+Up"},
		{"Cmd+Alt+ArrowDown", "Cmd+Alt+Down"},
		{"Ctrl+Alt+ArrowLeft", "Ctrl+Alt+Left"},
		{"Ctrl+Alt+ArrowRight", "Ctrl+Alt+Right"},
		{"Cmd+Shift+Backspace", "Cmd+Shift+Backspace"},
	}
	for _, tc := range accelCases {
		if got := menusMyGoAccel(tc[0]); got != tc[1] {
			t.Errorf("menusMyGoAccel(%q) = %q, want %q", tc[0], got, tc[1])
		}
	}

	localeCases := [][3]string{
		{"zh", "zh-CN", "zh-Hans"},
		{"zh", "zh-TW", "zh-Hant"},
		{"zh", "zh-HK", "zh-Hant"},
		{"zh", "", "zh-Hans"},
		{"ja", "ja-JP", "ja"},
		{"ru", "ru-RU", "ru"},
		{"en", "en-US", "en"},
	}
	for _, tc := range localeCases {
		if got := menusLocaleTag(tc[0], tc[1]); got != tc[2] {
			t.Errorf("menusLocaleTag(%q, %q) = %q, want %q", tc[0], tc[1], got, tc[2])
		}
	}
}

func TestMenusBarDynamicStateAndTranslations(t *testing.T) {
	prev := i18n.Language()
	t.Cleanup(func() { i18n.SetLanguage(prev) })

	i18n.SetLanguage("en")
	a := New()
	_, refs := a.menusAppMenuBuild()

	// Empty state: context-dependent items disabled, Show Sidebar / Show Workspace Panel.
	menusAppMenuApplyState(refs, appMenuSnap{
		sidebarShown: false,
		dockOpen:     false,
		themeMode:    "dark",
		multiDisplay: false,
	})
	if refs.exportSub.IsEnabled() || refs.favorite.IsEnabled() || refs.openInEditor.IsEnabled() || refs.moveNextDisplay.IsEnabled() {
		t.Errorf("context-dependent items should be disabled when inactive")
	}
	if refs.sidebarToggle.Label != "Show Sidebar" {
		t.Errorf("sidebarToggle = %q, want Show Sidebar", refs.sidebarToggle.Label)
	}
	if refs.dockToggle.Label != "Show Workspace Panel" {
		t.Errorf("dockToggle = %q, want Show Workspace Panel", refs.dockToggle.Label)
	}
	if !refs.themeDark.IsChecked() || refs.themeLight.IsChecked() {
		t.Errorf("expected dark theme checked")
	}

	// Active thread + workspace + multi-display state.
	menusAppMenuApplyState(refs, appMenuSnap{
		hasThread:       true,
		hasConversation: true,
		hasWorkspace:    true,
		hasPRTarget:     true,
		isFavorited:     true,
		isArchived:      true,
		sidebarShown:    true,
		dockOpen:        true,
		dockFill:        true,
		dockTab:         artTabTerminal,
		canGoBack:       true,
		themeMode:       themeSoftDark,
		multiDisplay:    true,
	})
	if !refs.exportSub.IsEnabled() || !refs.favorite.IsEnabled() || !refs.openInEditor.IsEnabled() || !refs.moveNextDisplay.IsEnabled() {
		t.Errorf("context-dependent items should be enabled when active")
	}
	if refs.sidebarToggle.Label != "Hide Sidebar" {
		t.Errorf("sidebarToggle = %q, want Hide Sidebar", refs.sidebarToggle.Label)
	}
	if refs.dockToggle.Label != "Hide Workspace Panel" {
		t.Errorf("dockToggle = %q, want Hide Workspace Panel", refs.dockToggle.Label)
	}
	if refs.dockFill.Label != "Restore Workspace Panel" {
		t.Errorf("dockFill = %q, want Restore Workspace Panel", refs.dockFill.Label)
	}
	if !refs.dockTerminal.IsChecked() || refs.dockChanges.IsChecked() {
		t.Errorf("expected terminal checked and changes unchecked")
	}
	if refs.favorite.Label != "Remove from Favorites" || refs.favorite.Symbol != "star.fill" {
		t.Errorf("favorite = (%q, %q), want Remove from Favorites / star.fill", refs.favorite.Label, refs.favorite.Symbol)
	}
	if refs.archiveConv.Label != "Unarchive Conversation" {
		t.Errorf("archiveConv = %q, want Unarchive Conversation", refs.archiveConv.Label)
	}
	if !refs.themeSoftDark.IsChecked() || refs.themeDark.IsChecked() {
		t.Errorf("expected softDark checked and dark unchecked")
	}

	// Chinese localization check.
	i18n.SetLanguage("zh")
	mZh, _ := a.menusAppMenuBuild()
	if got := mZh.ItemByID("menu.file").Label; got != "文件" {
		t.Errorf("zh File menu = %q, want 文件", got)
	}
	if got := mZh.ItemByID("menu.chat").Label; got != "对话" {
		t.Errorf("zh Chat menu = %q, want 对话", got)
	}
	if got := mZh.ItemByID("menu.workspace").Label; got != "工作区" {
		t.Errorf("zh Workspace menu = %q, want 工作区", got)
	}
	if got := mZh.ItemByID("app.settings").Label; got != "设置…" {
		t.Errorf("zh Settings = %q, want 设置…", got)
	}
	editZh := mZh.ItemByID("menu.edit")
	if editZh == nil || len(editZh.Submenu) == 0 || editZh.Submenu[len(editZh.Submenu)-1].Label != "语音" {
		t.Errorf("zh Edit > Speech submenu missing or untranslated")
	}
}
