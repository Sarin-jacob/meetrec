package main

// Choosing which screenshots are sent: the ones left out move to shots/not-sent/ in the
// recording folder (kept on the PC). Uploads, here and in the web app, only take shots/*.jpg,
// so they're left out without either knowing about the choice.

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const notSent = "not-sent"

type shotEntry struct {
	Base string  // "shot-003-t0123.4" (preview: Base+".jpg", full quality: Base+".full.jpg")
	At   float64 // seconds into the recording
	Sent bool
}

// listShots: every screenshot of a recording folder, sent or not, in the order taken.
func listShots(shotsDir string) []shotEntry {
	var out []shotEntry
	for _, sub := range []struct {
		dir  string
		sent bool
	}{{shotsDir, true}, {filepath.Join(shotsDir, notSent), false}} {
		files, _ := filepath.Glob(filepath.Join(sub.dir, "shot-*.jpg"))
		for _, f := range files {
			name := filepath.Base(f)
			if strings.HasSuffix(name, ".full.jpg") {
				continue
			}
			m := shotName.FindStringSubmatch(name)
			if m == nil {
				continue
			}
			at, _ := strconv.ParseFloat(m[1], 64)
			out = append(out, shotEntry{Base: strings.TrimSuffix(name, ".jpg"), At: at, Sent: sub.sent})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Base < out[j].Base })
	return out
}

// setShotSent moves a screenshot (preview and full quality) in or out of not-sent/.
func setShotSent(shotsDir, base string, sent bool) error {
	from, to := filepath.Join(shotsDir, notSent), shotsDir
	if !sent {
		from, to = to, from
		if err := os.MkdirAll(to, 0o755); err != nil {
			return err
		}
	}
	for _, ext := range []string{".jpg", ".full.jpg"} {
		err := os.Rename(filepath.Join(from, base+ext), filepath.Join(to, base+ext))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// shotsLine: what the finish window says about them.
func shotsLine(shots []shotEntry) string {
	sent := 0
	for _, s := range shots {
		if s.Sent {
			sent++
		}
	}
	switch {
	case sent == len(shots):
		if sent == 1 {
			return "Screenshots: the 1 taken will be sent"
		}
		return "Screenshots: all " + strconv.Itoa(sent) + " will be sent"
	case sent == 0:
		return "Screenshots: none will be sent"
	}
	return "Screenshots: " + strconv.Itoa(sent) + " of " + strconv.Itoa(len(shots)) + " will be sent"
}
