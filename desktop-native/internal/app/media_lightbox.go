package app

import (
	"bytes"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/yetone/alma/desktop-native/internal/i18n"
	"github.com/yetone/alma/desktop-native/internal/theme"
)

// Shared image cache entry and in-window lightbox used by message media,
// Prompt Apps image menus, markdown images, and boards.

var mediaImageExts = []string{"png", "jpg", "jpeg", "gif", "webp", "bmp", "heic", "heif", "avif", "tiff", "tif", "svg"}

var (
	mediaLbCheck        = lucide(`<path d="M20 6 9 17l-5-5"></path>`)
	mediaLbChevronRight = lucide(`<path d="m9 18 6-6-6-6"></path>`)
	mediaLbDownload     = lucide(`<path d="M12 15V3"></path><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><path d="m7 10 5 5 5-5"></path>`)
	mediaLbX            = lucide(`<path d="M18 6 6 18"></path><path d="m6 6 12 12"></path>`)
)

// mediaPic is a fetched and decoded image cached by URL or path.
type mediaPic struct {
	src            ui.ImageSource
	data           []byte
	failed         bool
	loading        bool
	pixelsReleased bool
	used           uint64
	frame          uint64
	doneFrame      uint64
}

type mediaLbImg struct {
	url, mediaType, filename string
}

type mediaLightbox struct {
	open        bool
	imgs        []mediaLbImg
	idx         int
	counter     string
	scale, x, y float32
	panning     bool
	copied      bool
	copyGen     int
	mxEnter     bool // the open's fade/zoom starts this frame (mx_lightbox.go)
}

type mediaLightboxState struct {
	pics map[string]*mediaPic
	lb   mediaLightbox
	svc  ui.Services
}

func (a *App) mediaLightboxGo(st *mediaLightboxState, idx int) {
	lb := &st.lb
	n := len(lb.imgs)
	lb.idx = ((idx % n) + n) % n
	lb.scale, lb.x, lb.y = 1, 0, 0
	lb.counter = strconv.Itoa(lb.idx+1) + " / " + strconv.Itoa(n)
}

// mediaLightboxOverlay is the in-window image viewer: bg-black/95, header
// (i / N; copy, download, close) and image with prev / next. Drag pans;
// double click zooms 2× and back.
func (a *App) mediaLightboxOverlay(c *ui.Context, p *theme.Palette, st *mediaLightboxState) {
	lb := &st.lb
	if !lb.open || len(lb.imgs) == 0 {
		return
	}
	ww, wh := c.Size()
	cur := &lb.imgs[lb.idx]
	pic := st.pics[cur.url]
	if pic == nil {
		pic = a.msgPic(cur.url)
		if st.pics == nil {
			st.pics = map[string]*mediaPic{}
		}
		st.pics[cur.url] = pic
	}
	white := ui.RGB(255, 255, 255)
	ui.Overlay(c, func() {
		root := ui.Column(c.Key("tm-lightbox")).Absolute().Left(0).Top(0).Width(ww).Height(wh).Modal().
			Background(ui.RGBA(0, 0, 0, 0.95))
		if root.OverlayShortcut(0, ui.KeyEscape) {
			lb.open = false
		}
		if len(lb.imgs) > 1 {
			if root.OverlayShortcut(0, ui.KeyLeft) {
				a.mediaLightboxGo(st, lb.idx-1)
			}
			if root.OverlayShortcut(0, ui.KeyRight) {
				a.mediaLightboxGo(st, lb.idx+1)
			}
		}
		root.Children(func() {
			ui.Row(c.Key("lb-head")).Padding(9.75, 13).Background(ui.RGBA(0, 0, 0, 0.5)).AlignItems(ui.Center).Shrink(0).Children(func() {
				ui.Text(c, lb.counter).FontSize(textSm).LineHeight(lhSm).TextColor(white.Alpha(0.7))
				ui.Spacer(c)
				ui.Row(c).Gap(6.5).AlignItems(ui.Center).Children(func() {
					icon := luCopy
					if lb.copied {
						icon = mediaLbCheck
					}
					if mediaLbButton(c.Key("lb-copy"), "Copy", icon, 29.25, 13) && pic.data != nil {
						a.mediaLightboxCopy(st, pic.data)
					}
					if mediaLbButton(c.Key("lb-dl"), "Download", mediaLbDownload, 29.25, 13) && pic.data != nil {
						a.mediaLightboxDownload(&mediaLbImg{url: cur.url, filename: cur.filename}, pic.data)
					}
					if mediaLbButton(c.Key("lb-close"), i18n.T("chat.splitPane.close", ""), mediaLbX, 29.25, 13) {
						lb.open = false
					}
				})
			})
			area := ui.Box(c.Key("lb-area")).Grow(1).MinHeight(0).Padding(13).Justify(ui.Center).AlignItems(ui.Center).Clip()
			ab := area.LayoutBounds()
			mxLbEnter(c, root, area, lb, ab)
			dx, dy, pressed := area.Dragged()
			if pressed {
				lb.panning = true
				lb.x += dx
				lb.y += dy
			} else {
				lb.panning = false
			}
			if area.DoubleClicked() {
				if lb.scale > 1 {
					lb.scale, lb.x, lb.y = 1, 0, 0
				} else {
					lb.scale = 2
				}
			}
			area.Children(func() {
				switch {
				case pic.failed:
					ui.Text(c, "Failed to load image").FontSize(textSm).LineHeight(lhSm).TextColor(white.Alpha(0.6))
				case pic.src == nil:
					g5Spinner(c, 26, white)
				default:
					w, h := ui.ImageSize(pic.src)
					maxW, maxH := ab.W-26-97.5, ab.H-26
					if w > 0 && h > 0 && maxW > 0 && maxH > 0 {
						s := min(1, maxW/w, maxH/h)
						img := ui.Image(c, pic.src).Size(w*s, h*s).Fit(ui.Contain).Radius(8.125).TransformOrigin(0.5, 0.5)
						cur := ui.CursorGrab
						if lb.panning {
							cur = ui.CursorGrabbing
						}
						img.Cursor(cur)
						sc, x, y := lb.scale, lb.x, lb.y
						if sc == 1 && !lb.panning {
							sc = img.AnimateWith("sc", sc, 200*time.Millisecond, ui.CubicBezier(0, 0, .58, 1))
							x = img.AnimateWith("x", x, 200*time.Millisecond, ui.CubicBezier(0, 0, .58, 1))
							y = img.AnimateWith("y", y, 200*time.Millisecond, ui.CubicBezier(0, 0, .58, 1))
						} else {
							sc = img.AnimateWith("sc", sc, 0, ui.Linear)
							x = img.AnimateWith("x", x, 0, ui.Linear)
							y = img.AnimateWith("y", y, 0, ui.Linear)
						}
						if sc != 1 || x != 0 || y != 0 {
							img.Translate(x, y).Scale(sc, sc)
						}
					}
				}
				if len(lb.imgs) > 1 {
					ui.Box(c).Absolute().Left(13).Top(0).Bottom(0).Justify(ui.Center).Children(func() {
						if mediaLbButton(c.Key("lb-prev"), "Previous", luChevronLeft, 39, 26) {
							a.mediaLightboxGo(st, lb.idx-1)
						}
					})
					ui.Box(c).Absolute().Right(13).Top(0).Bottom(0).Justify(ui.Center).Children(func() {
						if mediaLbButton(c.Key("lb-next"), "Next", mediaLbChevronRight, 39, 26) {
							a.mediaLightboxGo(st, lb.idx+1)
						}
					})
				}
			})
		})
		a.mxLbToaster(c, p) // mx_lightbox.go: toasts show above the lightbox
	})
}

func mediaLbButton(c *ui.Context, label string, icon *ui.SVG, size, iconPx float32) bool {
	b := ui.ButtonBase(c).Size(size, size).Radius(radiusMd).Justify(ui.Center).AlignItems(ui.Center).Label(label).Shrink(0)
	white := ui.RGB(255, 255, 255)
	fg := white.Alpha(0.7)
	if b.Hovered() {
		fg = white
		b.Background(white.Alpha(0.1))
	}
	b.Transition(colorFade(hoverDuration))
	fg = fadeColor(b, fgKey{}, fg, hoverDuration)
	b.Children(func() { ui.Icon(c, icon).Size(iconPx, iconPx).TextColor(fg) })
	return b.Clicked()
}

// mediaLightboxCopy copies the image as PNG to the clipboard, showing a check for 1.5s.
func (a *App) mediaLightboxCopy(st *mediaLightboxState, data []byte) {
	lb := &st.lb
	svc := st.svc
	go func() {
		b := data
		if !bytes.HasPrefix(b, []byte("\x89PNG")) {
			img, _, err := ui.DecodeUpright(data)
			if err != nil {
				a.update(func() { a.mxLbFailed(true) })
				return
			}
			var out bytes.Buffer
			if png.Encode(&out, img) != nil {
				a.update(func() { a.mxLbFailed(true) })
				return
			}
			b = out.Bytes()
		}
		a.update(func() {
			svc.WriteClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, b))))
			lb.copied = true
			lb.copyGen++
			gen := lb.copyGen
			time.AfterFunc(1500*time.Millisecond, func() {
				a.update(func() {
					if lb.copyGen == gen {
						lb.copied = false
					}
				})
			})
		})
	}()
}

// mediaLightboxDownload saves the image under its name, or image-<ms>.<ext>.
func (a *App) mediaLightboxDownload(img *mediaLbImg, data []byte) {
	name := img.filename
	if name == "" {
		ext := "png"
		if _, sub, ok := strings.Cut(http.DetectContentType(data), "/"); ok {
			ext, _, _ = strings.Cut(sub, "+")
		}
		name = "image-" + strconv.FormatInt(time.Now().UnixMilli(), 10) + "." + ext
	}
	win := a.win
	go func() {
		dir, _ := os.UserHomeDir()
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: win, DefaultPath: filepath.Join(dir, "Downloads", name)})
		if err != nil || path == "" {
			return
		}
		if os.WriteFile(path, data, 0o644) != nil {
			a.update(func() { a.mxLbFailed(false) })
		}
	}()
}
