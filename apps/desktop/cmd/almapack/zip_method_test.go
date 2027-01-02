package main

import (
	"archive/zip"
	"testing"
)

// An already-compressed file is stored, not deflated again.
func TestZipMethodStoresCompressed(t *testing.T) {
	for path, want := range map[string]uint16{
		"Alma/alma-server/resources/bundle.tar.gz": zip.Store,
		"x/archive.ZIP": zip.Store,
		"Alma/alma":     zip.Deflate,
		"x/index.html":  zip.Deflate,
	} {
		if got := zipMethod(path); got != want {
			t.Errorf("zipMethod(%q) = %d, want %d", path, got, want)
		}
	}
}
