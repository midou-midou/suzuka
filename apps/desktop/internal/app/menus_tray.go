package app

import (
	_ "embed"
	"log"
	"runtime"

	"github.com/egoist/mygo"

	"suzuka/apps/desktop/internal/i18n"
)

// The tray (menu bar) icon: createTray in electron/main.ts.

var (
	//go:embed menus_assets/almaTrayTemplate@2x.png
	menusTrayTemplate []byte
	//go:embed menus_assets/almaTrayTemplateDark@2x.png
	menusTrayTemplateDark []byte
	//go:embed menus_assets/almaTray@2x.png
	menusTrayColor []byte
	//go:embed menus_assets/alma.png
	menusIconAlma []byte
	//go:embed menus_assets/alma-alt1.png
	menusIconAlt1 []byte
	//go:embed menus_assets/alma-dark.png
	menusIconDark []byte
)

const (
	trayIconStyleOriginal   = "original"
	trayIconStyleMonochrome = "monochrome"
)

// menusTrayIcon chooses the tray PNG and whether the OS tints it as a
// template. macOS always uses the template; Linux always uses the two-tone
// portrait; Windows defaults to the two-tone portrait (almaTray@2x.png,
// readable on both dark and light taskbars without inverting the face into a
// white silhouette, Discord: Smb) and switches to the monochrome template when
// general.trayIconStyle is "monochrome".
//
// A template's ink is white on a dark bar, so the drawing for a light one
// would show there as a negative: a black face in white hair (X: @hyou_yhb).
// dark, mygo's Tray.Dark, picks the one drawn for it (scripts/tray_glyph.py).
func menusTrayIcon(goos, style string, dark bool) ([]byte, bool) {
	if goos == "darwin" || goos == "windows" && style == trayIconStyleMonochrome {
		if dark {
			return menusTrayTemplateDark, true
		}
		return menusTrayTemplate, true
	}
	return menusTrayColor, false
}

func normalizeTrayIconStyle(style string) string {
	if style == trayIconStyleMonochrome {
		return trayIconStyleMonochrome
	}
	return trayIconStyleOriginal
}

func (a *App) menusTrayStyle() string {
	v, _ := a.settingAt("general.trayIconStyle").(string)
	return normalizeTrayIconStyle(v)
}

// menusTray shows (createTray) or removes (destroyTray) the icon.
func (a *App) menusTray(show bool) {
	s := &a.menus.sys
	if !show {
		if s.tray != nil {
			s.tray.Destroy()
			s.tray = nil
			s.trayStyle, s.trayDark = "", false
		}
		return
	}
	if s.tray != nil || !a.menusLive() {
		return
	}
	style := a.menusTrayStyle()
	icon, template := menusTrayIcon(runtime.GOOS, style, false)
	t, err := mygo.NewTray(mygo.TrayOptions{ID: "alma", Icon: icon, IconIsTemplate: template, ToolTip: "Suzuka"})
	if err != nil {
		log.Printf("[Tray] %v", err)
		return
	}
	s.tray, s.trayMenu, s.trayStyle, s.trayDark = t, "", style, false
	// macOS says how dark the bar is a moment after the icon is in it, and
	// again as the system's appearance or the wallpaper turns.
	t.OnAppearanceChange(func() {
		a.update(func() {
			if s.tray == t {
				a.menusApplyTrayIcon(s.trayStyle)
			}
		})
	})
	a.menusApplyTrayIcon(style)
	// The double click (and Linux's activation) shows the window.
	t.OnClick(func() { a.update(a.menusShowWindow) })
	a.menusTrayMenu()
}

// menusApplyTrayIcon updates the live tray icon when general.trayIconStyle
// or the bar's appearance changes.
func (a *App) menusApplyTrayIcon(style string) {
	s := &a.menus.sys
	if s.tray == nil || !a.menusLive() {
		return
	}
	style = normalizeTrayIconStyle(style)
	dark := s.tray.Dark()
	if style == s.trayStyle && dark == s.trayDark {
		return
	}
	icon, template := menusTrayIcon(runtime.GOOS, style, dark)
	if err := s.tray.SetIcon(icon, template); err != nil {
		log.Printf("[Tray] SetIcon: %v", err)
		return
	}
	s.trayStyle, s.trayDark = style, dark
}

// menusTrayMenu rebuilds the menu when the recorder's state changed, so
// the labels ("Start recording" / "Stop recording") stay accurate.
func (a *App) menusTrayMenu() {
	s := &a.menus.sys
	if s.tray == nil {
		return
	}
	key := i18n.Language()
	if key == s.trayMenu {
		return
	}
	s.trayMenu = key
	s.tray.SetToolTip("Suzuka")
	s.tray.SetMenu(mygo.NewMenu(a.menusTrayItems()))
}

// menusTrayItems is the tray's menu, in the current language.
func (a *App) menusTrayItems() []*mygo.MenuItem {
	click := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { a.update(fn) }
	}
	return []*mygo.MenuItem{
		{Label: i18n.T("tray.showApp", "Show Suzuka"), Symbol: "macwindow", Click: click(a.menusShowWindow)},
		{Label: i18n.T("tray.newChat", "New Chat"), Symbol: "square.and.pencil", Click: click(func() {
			a.menusShowWindow()
			if !a.hdncNewChat() {
				a.newChat()
			}
		})},
		{Label: i18n.T("tray.quickChat", "Quick Chat"), Symbol: "bolt", Click: click(a.qwQcShow)}, // qw_a3.go
		mygo.Separator(),
		{Label: i18n.T("tray.settings", "Settings"), Symbol: "gearshape", Click: click(func() { a.showSettings("", "") })},
		mygo.Separator(),
		{Label: i18n.T("tray.quit", "Quit Suzuka"), Symbol: "power", Click: func(*mygo.MenuItem, *mygo.Window) {
			a.menus.sys.quitting = true // isIntentionalQuit
			lcNoteQuit("tray-menu", nil)
			mygo.App.Quit()
		}},
	}
}
