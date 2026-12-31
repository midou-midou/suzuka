package app

// The WebRTC video of a remote screen or a simulator, where the build has
// a decoder (herdr.RTCVideoSupported): one bitmap per screen, updated in
// place with each new frame, as origin's <video> element plays the
// stream. Without video, the stills show (hdtStill).

import (
	"bytes"
	"image"
	"math"

	"github.com/egoist/mygo/ui"
)

type hdtVideo struct {
	bmp *ui.Bitmap
	seq uint64
}

// hdtVideoFrame shows the newest frame, when there is a new one, in
// place of the picture. The frame must reach Update once taken: the
// decoder writes the buffer the bitmap held before it.
func hdtVideoFrame(v *hdtVideo, img *ui.ImageSource, w, h *float32, frame *image.RGBA, seq uint64) {
	if frame == nil || seq == v.seq {
		return
	}
	v.seq = seq
	if v.bmp == nil {
		v.bmp = ui.NewBitmap(frame)
	} else {
		v.bmp.Update(frame)
	}
	*img = v.bmp
	*w, *h = ui.ImageSize(v.bmp)
}

func hdtStill(img *ui.ImageSource, seq *uint64, w, h *float32, still []byte, stillSeq uint64) {
	if stillSeq == *seq || len(still) == 0 {
		return
	}
	*seq = stillSeq
	dec, _, err := image.Decode(bytes.NewReader(still))
	if err != nil {
		if src, serr := ui.DecodeImage(still); serr == nil {
			*img = src
			*w, *h = ui.ImageSize(src)
		}
		return
	}
	if bmp, ok := (*img).(*ui.Bitmap); ok && bmp != nil {
		bmp.Update(dec)
		*w, *h = ui.ImageSize(bmp)
		return
	}
	bmp := ui.NewBitmap(dec)
	*img = bmp
	*w, *h = ui.ImageSize(bmp)
}

func hdtFit(bw, bh, w, h float32) (float32, float32) {
	if w <= 0 || h <= 0 || bw <= 0 || bh <= 0 {
		return 0, 0
	}
	bw, bh = float32(math.Round(float64(bw))), float32(math.Round(float64(bh)))
	sc := min(bw/w, bh/h)
	return float32(math.Floor(float64(w * sc))), float32(math.Floor(float64(h * sc)))
}

func hdtFrac(v float32) float64 {
	return math.Round(float64(hdtClamp(v, 0, 1))*10000) / 10000
}

func hdtClaimEscape(sf ui.Element, composing bool, send func(string), key string) {
	if sf.Shortcut(0, ui.KeyEscape) && !composing {
		send(key)
	}
}
