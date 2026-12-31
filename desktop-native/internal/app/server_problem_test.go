package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/yetone/alma/desktop-native/internal/i18n"
	"github.com/yetone/alma/desktop-native/internal/sidecar"
)

func TestServerProblemToast(t *testing.T) {
	prev := i18n.Language()
	i18n.SetLanguage("en")
	defer i18n.SetLanguage(prev)
	for _, tc := range []struct {
		p           sidecar.Problem
		title, desc string
	}{
		{p: sidecar.Problem{}},
		{sidecar.Problem{Stale: "0.4.3062"}, "The update didn't finish", "Alma's server is still 0.4.3062. Quit Alma and install the latest version over it."},
		{sidecar.Problem{Missing: true}, "Alma's server is missing", "An antivirus may have removed it. Quit Alma and install the latest version over it."},
	} {
		a, _ := liveApp()
		tt := ui.NewTester(a.View, 1200, 800)
		a.ServerProblem(tc.p)
		for i := 0; i < 3; i++ {
			tt.Frame()
		}
		if tc.title == "" {
			if len(a.toasts) != 0 {
				t.Fatalf("a whole install was called broken: %+v", a.toasts[0])
			}
			continue
		}
		if !tt.HasText(tc.title) || !tt.HasText(tc.desc) || !tt.HasText("Download") {
			t.Fatalf("%+v shows %q", tc.p, tt.Texts())
		}
		tt.Advance(time.Second)
		tt.Frame()
		artThumbShot(t, tt, "server-problem-"+map[bool]string{true: "missing", false: "stale"}[tc.p.Missing])
	}
}
