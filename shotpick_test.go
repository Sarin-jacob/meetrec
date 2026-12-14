package main

import (
	"os"
	"path/filepath"
	"testing"
)

func makeShots(t *testing.T, names ...string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "shots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		for _, ext := range []string{".jpg", ".full.jpg"} {
			if err := os.WriteFile(filepath.Join(dir, n+ext), []byte("jpg"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir
}

// what upload.go sends: shots/shot-*.jpg previews (each with its .full.jpg)
func sentPreviews(dir string) []string {
	all, _ := filepath.Glob(filepath.Join(dir, "shot-*.jpg"))
	var out []string
	for _, f := range all {
		if filepath.Ext(f[:len(f)-4]) != ".full" {
			out = append(out, filepath.Base(f))
		}
	}
	return out
}

func TestLeaveOutShots(t *testing.T) {
	dir := makeShots(t, "shot-001-t0012.5", "shot-002-t0090.0", "shot-003-t0301.2")
	if err := setShotSent(dir, "shot-002-t0090.0", false); err != nil {
		t.Fatal(err)
	}
	if got := sentPreviews(dir); len(got) != 2 || got[0] != "shot-001-t0012.5.jpg" || got[1] != "shot-003-t0301.2.jpg" {
		t.Errorf("sent: %v", got)
	}
	for _, ext := range []string{".jpg", ".full.jpg"} {
		if _, err := os.Stat(filepath.Join(dir, notSent, "shot-002-t0090.0"+ext)); err != nil {
			t.Errorf("%s not kept in not-sent: %v", ext, err)
		}
	}
	shots := listShots(dir)
	if len(shots) != 3 || shots[1].Sent || !shots[0].Sent || shots[1].At != 90 {
		t.Errorf("listShots: %+v", shots)
	}
	if l := shotsLine(shots); l != "Screenshots: 2 of 3 will be sent" {
		t.Errorf("line: %q", l)
	}
}

func TestLeaveOutIsUndoable(t *testing.T) {
	dir := makeShots(t, "shot-001-t0012.5", "shot-002-t0090.0")
	_ = setShotSent(dir, "shot-001-t0012.5", false)
	_ = setShotSent(dir, "shot-002-t0090.0", false)
	if l := shotsLine(listShots(dir)); l != "Screenshots: none will be sent" {
		t.Errorf("line: %q", l)
	}
	if err := setShotSent(dir, "shot-001-t0012.5", true); err != nil {
		t.Fatal(err)
	}
	if got := sentPreviews(dir); len(got) != 1 || got[0] != "shot-001-t0012.5.jpg" {
		t.Errorf("sent after ticking again: %v", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "shot-001-t0012.5.full.jpg")); err != nil {
		t.Errorf("full quality not moved back: %v", err)
	}
}
