package main

import (
	"testing"

	"suzuka/apps/desktop/internal/nupdate"
)

// electron-updater's AppImageUpdater takes the first file that is not a deb,
// rpm or pacman, so the AppImage must lead latest-linux.yml.
func TestZ1FeedPathLeadsWithElectronsFile(t *testing.T) {
	p := &packer{goos: "linux", goarch: "amd64", version: "0.5.0"}
	feed := &nupdate.Feed{Files: []nupdate.File{
		{URL: "suzuka-0.5.0-linux-x64.zip", SHA512: "z"},
		{URL: "suzuka-0.5.0-linux-amd64.deb", SHA512: "d"},
		{URL: "suzuka-0.5.0-linux-x86_64.AppImage", SHA512: "a"},
	}}
	p.z1FeedPath(feed)
	if feed.Path != "suzuka-0.5.0-linux-x86_64.AppImage" || feed.SHA512 != "a" {
		t.Fatalf("path %q sha %q", feed.Path, feed.SHA512)
	}
	var got []string
	for _, f := range feed.Files {
		got = append(got, f.URL)
	}
	want := []string{"suzuka-0.5.0-linux-x86_64.AppImage", "suzuka-0.5.0-linux-x64.zip", "suzuka-0.5.0-linux-amd64.deb"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("files %v, want %v", got, want)
		}
	}
}
