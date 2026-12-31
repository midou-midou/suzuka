package app

import (
	"strings"
	"time"

	"github.com/yetone/alma/desktop-native/internal/i18n"
	"github.com/yetone/alma/desktop-native/internal/sidecar"
)

// ServerProblem tells the user that an update didn't replace Alma's server,
// or that it is gone from the install, and what to do about it: the app looks
// updated and works, but for what the older server doesn't know
// (postmortem 562).
func (a *App) ServerProblem(p sidecar.Problem) {
	if p == (sidecar.Problem{}) {
		return
	}
	T := i18n.T
	a.update(func() {
		title := T("serverProblem.staleTitle", "The update didn't finish")
		desc := T("serverProblem.stale", "Alma's server is still {{version}}. Quit Alma and install the latest version over it.", "version", p.Stale)
		if p.Missing {
			title = T("serverProblem.missingTitle", "Alma's server is missing")
			desc = T("serverProblem.missing", "An antivirus may have removed it. Quit Alma and install the latest version over it.")
		}
		it := a.pushToast(toastError, title, desc)
		it.action = T("serverProblem.download", "Download")
		it.onAction = func() { openExternal(almaHome()) }
		it.mxStacked = true
		it.left = 30 * time.Second // long enough to be read after the window opened
	})
}

// almaHome is the website, in the user's language.
func almaHome() string {
	if strings.HasPrefix(i18n.Language(), "zh") {
		return "https://alma.now/zh/"
	}
	return "https://alma.now/"
}
