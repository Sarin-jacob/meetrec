package main

import (
	"image"
	"image/png"
	"os"
	"testing"
	"unsafe"
)

// renderPill draws the pill as the window would (g.draw) into a bitmap.
func renderPill(t *testing.T, gg *gui) *image.RGBA {
	t.Helper()
	w, h := gg.w, gg.h
	bi := bitmapinfoheader{Width: w, Height: -h, Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	screen, _, _ := pCreateCompatibleDC.Call(0)
	defer pDeleteDC.Call(screen)
	bmp, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	defer pDeleteObject.Call(bmp)
	old, _, _ := pSelectObject.Call(screen, bmp)
	defer pSelectObject.Call(screen, old)
	g = gg
	gg.draw(screen)
	px := unsafe.Slice((*uint32)(bits), int(w*h))
	img := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	for i, v := range px {
		img.Pix[4*i], img.Pix[4*i+1], img.Pix[4*i+2], img.Pix[4*i+3] = byte(v>>16), byte(v>>8), byte(v), 255
	}
	return img
}

func testPill(phase phase) *gui {
	gg := &gui{scale: 1.5, phase: phase, icons: map[uintptr]uintptr{}}
	gg.font, gg.fontBold = makeFont(10, 400), makeFont(10, 600)
	gg.w, gg.h = gg.px(220), gg.px(40)
	gg.sess = &session{mx: &mixer{}}
	return gg
}

// The Stop button shows (a red square on a key) only while recording, where the hit test says.
func TestPillDrawsStopButton(t *testing.T) {
	rec := renderPill(t, testPill(phRecording))
	b := stopButton(rec.Rect.Dx(), rec.Rect.Dy(), 1.5)
	mid := rec.RGBAAt((b.Min.X+b.Max.X)/2, (b.Min.Y+b.Max.Y)/2)
	if mid.R < 200 || mid.G > 90 {
		t.Errorf("middle of the Stop button is %v, want the red square", mid)
	}
	idle := renderPill(t, testPill(phIdle))
	if c := idle.RGBAAt((b.Min.X+b.Max.X)/2, (b.Min.Y+b.Max.Y)/2); c.R > 200 && c.G < 90 {
		t.Errorf("idle pill has a red square at the Stop button's place: %v", c)
	}
	if out := os.Getenv("MEETREC_PILL_PNG"); out != "" { // to look at it
		hover := testPill(phRecording)
		hover.stopHover = true
		for name, img := range map[string]*image.RGBA{"recording": rec, "idle": idle, "hover": renderPill(t, hover)} {
			f, _ := os.Create(out + "-" + name + ".png")
			_ = png.Encode(f, img)
			f.Close()
		}
	}
}
