package app

import "testing"

func TestMenusDeepLinkSchemes(t *testing.T) {
	for _, link := range []string{"suzuka://new", "SUZUKA://thread/123", "alma://open?path=/tmp"} {
		if got := menusDeepLink([]string{"--flag", "https://example.org", link}); got != link {
			t.Fatalf("got %q, want %q", got, link)
		}
	}
	if menusDeepLink([]string{"xsuzuka://new", "https://example.org/suzuka://new"}) != "" {
		t.Fatal("matched unrelated URL")
	}
}

func TestMenusReactivateDuringSettingsOpen(t *testing.T) {
	a := &App{}
	a.gd1.startMin = startMinHide
	a.sw.opening = true
	a.menusReactivate("reopen")
	if a.gd1.startMin == "" {
		t.Fatal("main activation ran during settings open")
	}
	a.sw.opening = false
	a.menusReactivate("second-instance")
	if a.gd1.startMin != "" {
		t.Fatal("normal activation skipped")
	}
}

func TestMenusSuzukaLinkPayload(t *testing.T) {
	a := New()
	a.menusDeliverLink("SUZUKA://new?prompt=suzuka://thread/123")
	if a.draft[""] != "suzuka://thread/123" {
		t.Fatal("nested URL changed or missing")
	}
}
