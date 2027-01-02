package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestD1SliceName(t *testing.T) {
	if d1SliceName("shot.png", 1, 3, "image/jpeg") != "shot (2 of 3).jpg" ||
		d1SliceName(".png", 0, 2, "") != "image (1 of 2).jpg" ||
		d1SliceName("logo.png", 0, 2, "image/png") != "logo (1 of 2).png" {
		t.Fatal("slice names")
	}
}

func TestCmpThumbPreservesValidImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3000, 2000))
	for y := 0; y < 2000; y += 10 {
		for x := 0; x < 3000; x += 10 {
			img.Set(x, y, color.RGBA{200, 30, 30, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	thumb, err := cmpThumb(buf.Bytes())
	if err != nil || thumb == nil {
		t.Fatalf("cmpThumb failed: %v", err)
	}
	if b := thumb.Bounds(); b.Dx() != 80 || b.Dy() != 80 {
		t.Fatalf("thumb size %v, want 80x80", b)
	}
}
