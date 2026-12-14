package main

// Layout helpers for the floating pill and the finish window, kept free of Windows calls
// so they can be tested anywhere.

import "image"

// stopButton: where the Stop button sits on a pill of w x h pixels at this DPI scale (its
// right end, vertically centred).
func stopButton(w, h int, scale float64) image.Rectangle {
	px := func(v float64) int { return int(v*scale + 0.5) }
	size := px(24)
	right := w - px(8)
	top := (h - size) / 2
	return image.Rect(right-size, top, right, top+size)
}

// centreIn centres a w x h window in a screen's work area, kept inside it when it's
// bigger. Work areas can start at negative coordinates (screens left of or above the main one).
func centreIn(work image.Rectangle, w, h int) image.Point {
	x := work.Min.X + (work.Dx()-w)/2
	y := work.Min.Y + (work.Dy()-h)/2
	return image.Pt(max(work.Min.X, x), max(work.Min.Y, y))
}
