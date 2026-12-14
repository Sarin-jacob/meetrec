package main

import (
	"image"
	"testing"
)

func TestStopButtonHitTest(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		w, h := int(220*scale+0.5), int(40*scale+0.5)
		b := stopButton(w, h, scale)
		if b.Max.X > w || b.Min.Y < 0 || b.Max.Y > h {
			t.Fatalf("scale %v: button %v outside the pill %dx%d", scale, b, w, h)
		}
		mid := image.Pt((b.Min.X+b.Max.X)/2, (b.Min.Y+b.Max.Y)/2)
		if !mid.In(b) {
			t.Errorf("scale %v: the middle of the button doesn't hit it", scale)
		}
		for _, p := range []image.Point{{5, h / 2}, {w / 2, h / 2}, {b.Min.X - 2, mid.Y}, {w - 1, mid.Y}} {
			if p.In(b) {
				t.Errorf("scale %v: %v hits the button %v", scale, p, b)
			}
		}
	}
}

func TestCentreInWorkArea(t *testing.T) {
	cases := []struct {
		work image.Rectangle
		w, h int
		want image.Point
	}{
		{image.Rect(0, 0, 1920, 1040), 420, 360, image.Pt(750, 340)},
		{image.Rect(-1280, 0, 0, 984), 420, 360, image.Pt(-850, 312)},  // a screen left of the main one
		{image.Rect(0, -1080, 1920, 0), 420, 360, image.Pt(750, -720)}, // above it
		{image.Rect(0, 0, 800, 600), 1000, 700, image.Pt(0, 0)},        // bigger than the screen: top-left
	}
	for _, c := range cases {
		if got := centreIn(c.work, c.w, c.h); got != c.want {
			t.Errorf("centreIn(%v, %d, %d) = %v, want %v", c.work, c.w, c.h, got, c.want)
		}
	}
}
