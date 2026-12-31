package httpx

import (
	"errors"
	"io"
	"io/fs"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var imageFileTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
}

// Conditional reports a request header that makes send() answer something
// other than the plain 200 (validators and ranges).
func Conditional(r *http.Request) bool {
	for _, h := range []string{"If-None-Match", "If-Modified-Since", "If-Match", "If-Unmodified-Since", "Range", "If-Range"} {
		if r.Header.Get(h) != "" {
			return true
		}
	}
	return false
}

// SendFileCC is res.sendFile(file) with send()'s defaults behind
// Cache-Control cc, for an image file the caller already found. Anything
// send() would answer differently (another type, a file gone
// since the caller looked) is ErrDefer, before a write.
func SendFileCC(w http.ResponseWriter, r *http.Request, file string, common func(http.Header), cc string) error {
	if !filepath.IsAbs(file) || (Conditional(r) && ConditionalInNode()) {
		return ErrDefer
	}
	return sendRegularImage(w, r, file, common, cc, func() error { return ErrDefer })
}

// SendStatic is express.static(root, { maxAge }) serving rel (the decoded
// request path below the mount, "/"-separated) with Cache-Control cc: the
// image types SendFileCC knows, from a regular file. A dot segment (dotfiles
// 'ignore') or a missing file falls through in Express, so it is ErrDefer
// here, as is everything else send() would answer differently.
func SendStatic(w http.ResponseWriter, r *http.Request, root, rel string, common func(http.Header), cc string) error {
	if root == "" || !filepath.IsAbs(root) || rel == "" {
		return ErrDefer
	}
	for _, part := range strings.Split(rel, "/") {
		if part == "" || part[0] == '.' || strings.ContainsAny(part, "\\:\x00") {
			return ErrDefer
		}
	}
	return sendRegularImage(w, r, filepath.Join(root, filepath.FromSlash(rel)), common, cc, func() error { return ErrDefer })
}

func sendRegularImage(w http.ResponseWriter, r *http.Request, file string, common func(http.Header), cc string, missing func() error) error {
	typ, ok := imageFileTypes[strings.ToLower(filepath.Ext(file))]
	if !ok || filepath.Ext(file) != strings.ToLower(filepath.Ext(file)) {
		return ErrDefer
	}
	st, err := os.Stat(file)
	if errors.Is(err, fs.ErrNotExist) {
		return missing()
	}
	if err != nil || !st.Mode().IsRegular() {
		return ErrDefer
	}
	f, err := os.Open(file)
	if err != nil {
		return ErrDefer
	}
	defer f.Close()
	if st, err = f.Stat(); err != nil || !st.Mode().IsRegular() {
		return ErrDefer
	}
	ms := statMs(st.ModTime())
	lastModified := time.UnixMilli(ms).UTC().Format(http.TimeFormat)
	etag := `W/"` + strconv.FormatInt(st.Size(), 16) + "-" + strconv.FormatInt(ms, 16) + `"`
	fresh, ok := FileFresh(r, etag, lastModified)
	if !ok || (Conditional(r) && ConditionalInNode()) {
		return ErrDefer
	}
	h := w.Header()
	common(h)
	h.Set("Cache-Control", cc)
	h.Set("Accept-Ranges", "bytes")
	h.Set("Last-Modified", lastModified)
	h.Set("ETag", etag)
	if fresh {
		NotModified(w)
		return nil
	}
	h.Set("Content-Type", typ)
	h.Set("Content-Length", strconv.FormatInt(st.Size(), 10))
	w.WriteHeader(http.StatusOK)
	_, _ = io.CopyN(w, f, st.Size())
	return nil
}

func statMs(t time.Time) int64 {
	ms := float64(t.Unix())*1e3 + float64(t.Nanosecond())/1e6
	return int64(math.Floor(ms + 0.5))
}
