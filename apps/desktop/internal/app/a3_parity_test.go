package app

import "testing"

func a3Line(s string) *vtLine {
	l := &vtLine{}
	for _, r := range s {
		l.Cells = append(l.Cells, vtCell{R: r, W: 1})
	}
	return l
}

func TestA3TermURLAt(t *testing.T) {
	line := `see https://example.com/a?b=1). and "http://x.io" end`
	cases := []struct {
		col  int
		want string
	}{
		{0, ""},
		{6, "https://example.com/a?b=1"},
		{20, "https://example.com/a?b=1"},
		{29, ""}, // the trailing ")" is not part of the link
		{38, "http://x.io"},
		{50, ""},
	}
	for _, c := range cases {
		if got := artA3TermURLAt(a3Line(line), c.col); got != c.want {
			t.Errorf("col %d (%q): got %q, want %q", c.col, line[c.col:c.col+1], got, c.want)
		}
	}
	if got := artA3TermURLAt(a3Line("x https:// y"), 4); got != "" {
		t.Errorf("bare scheme: %q", got)
	}
	if got := artA3TermURLAt(nil, 0); got != "" {
		t.Errorf("nil line: %q", got)
	}
}

func TestA3PopupURLOK(t *testing.T) {
	for u, want := range map[string]bool{
		"https://a.b": true, "HTTP://a.b": true, "file:///tmp/x.html": true,
		"about:blank": false, "": false, "javascript:alert(1)": false, "mailto:x@y": false, "alma://team": false,
	} {
		if bpPopupURLOK(u) != want {
			t.Errorf("%q: want %v", u, want)
		}
	}
}

func TestA3TabTip(t *testing.T) {
	a := New()
	if got := a.bpTabTip(&bpTab{origin: "agent", url: "https://x.io"}, "X"); got != "Opened by agent · https://x.io" {
		t.Errorf("agent tab: %q", got)
	}
	if got := a.bpTabTip(&bpTab{}, "New tab"); got != "New tab" {
		t.Errorf("blank tab: %q", got)
	}
}

func TestA3SurfaceRoute(t *testing.T) {
	for in, want := range map[string]string{"/chat/t1": "t1", "/date/2026-01-01": "/date/2026-01-01", "/team": "/team"} {
		if got := artA3Route(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string][2]string{
		"/chat/t1":            {"t1", ""},
		"/chat/t1#msg-m2":     {"t1", "m2"},
		"/chat/t1?message=m3": {"t1", "m3"},
		"/chat/t%201#msg-m4":  {"t 1", "m4"},
	} {
		th, msg, ok := artA3ChatRoute(in)
		if !ok || th != want[0] || msg != want[1] {
			t.Errorf("%q: got %q %q %v, want %q %q", in, th, msg, ok, want[0], want[1])
		}
	}
	if _, _, ok := artA3ChatRoute("/team"); ok {
		t.Error("/team is not a chat route")
	}
	if artMentionSurfaceHook == nil {
		t.Fatal("artMentionSurfaceHook is not registered")
	}
}

func TestA3AnnotateRemoveNoRedo(t *testing.T) {
	an := &gwAnno{regions: []*gwRegion{{id: 1}, {id: 2}}}
	an.remove(1)
	if len(an.regions) != 1 || len(an.redo) != 0 {
		t.Fatalf("regions=%d redo=%d", len(an.regions), len(an.redo))
	}
	if got := gwAnnoT(&gwAnno{herdr: true}, "h", "herdr", "k", "thread"); got != "herdr" {
		t.Errorf("herdr wording: %q", got)
	}
	if got := gwAnnoT(&gwAnno{}, "h", "herdr", "k", "thread"); got != "thread" {
		t.Errorf("thread wording: %q", got)
	}
}

func TestA3QuickChatFocusOnce(t *testing.T) {
	a := New()
	a.qw.quick, a.qw.focus = true, true
	if !a.qwQcTakeFocus() || a.qwQcTakeFocus() {
		t.Fatal("the focus request is taken exactly once")
	}
	m := New()
	m.qw.focus = true
	if m.qwQcTakeFocus() {
		t.Fatal("the main window's composer never takes the Quick Chat focus")
	}
}
