package main

import (
	"image"
	"testing"
)

func TestScreenLabelsByPosition(t *testing.T) {
	// capture order needn't start with the main screen
	rects := []image.Rectangle{
		image.Rect(1920, 0, 1920+2560, 1440), // right of main
		image.Rect(0, 0, 1920, 1080),         // main
		image.Rect(-1280, 0, 0, 1024),        // left
		image.Rect(0, -1080, 1920, 0),        // above
	}
	got := screenLabels(rects)
	want := []string{
		"Screen on the right (2560×1440)",
		"Main screen (1920×1080)",
		"Screen on the left (1280×1024)",
		"Screen above (1920×1080)",
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("screen %d: got %q, want %q", i, got[i], want[i])
		}
	}
	if mainScreen(rects) != 1 {
		t.Errorf("main screen = %d, want 1", mainScreen(rects))
	}
}

func TestScreenLabelsOneAndAlike(t *testing.T) {
	if l := screenLabels([]image.Rectangle{image.Rect(0, 0, 1366, 768)}); l[0] != "Whole screen (1366×768)" {
		t.Errorf("one screen: %q", l[0])
	}
	two := screenLabels([]image.Rectangle{
		image.Rect(0, 0, 1920, 1080),
		image.Rect(1920, 0, 3840, 1080),
		image.Rect(3840, 0, 5760, 1080),
	})
	if two[1] == two[2] {
		t.Errorf("two screens on the right share a label: %q", two[1])
	}
}

func TestFindScreen(t *testing.T) {
	rects := []image.Rectangle{image.Rect(0, 0, 1920, 1080), image.Rect(1920, 0, 4480, 1440)}
	key := screenKey(rects[1])
	if key != "1920,0,2560,1440" {
		t.Fatalf("key = %q", key)
	}
	// plugged in in a different order: still found
	swapped := []image.Rectangle{rects[1], rects[0]}
	if i := findScreen(swapped, key); i != 0 {
		t.Errorf("after reordering: %d, want 0", i)
	}
	// same place, new resolution: still that screen
	if i := findScreen([]image.Rectangle{rects[0], image.Rect(1920, 0, 3840, 1080)}, key); i != 1 {
		t.Errorf("after a resolution change: %d, want 1", i)
	}
	// unplugged
	if i := findScreen(rects[:1], key); i != -1 {
		t.Errorf("unplugged: %d, want -1", i)
	}
	if i := findScreen(rects, ""); i != -1 {
		t.Errorf("no key: %d, want -1", i)
	}
}
