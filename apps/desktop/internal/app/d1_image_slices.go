package app

import (
	"fmt"
	"path/filepath"
	"strings"
)

// d1SliceName formats legacy sliced attachment names ("<base> (i of n).jpg" / ".png"),
// still recognized by w4_edit.go when editing older messages that were sent in slices.
func d1SliceName(name string, i, n int, mediaType string) string {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	if base == "" {
		base = "image"
	}
	ext := "jpg"
	if mediaType == "image/png" {
		ext = "png"
	}
	return fmt.Sprintf("%s (%d of %d).%s", base, i+1, n, ext)
}
