//go:build windows

package main

// The screenshot picker: opened from the finish window ("Choose…"). Every screenshot of the
// recording as a thumbnail with a tick; click one to leave it out (or back in). Done moves
// the left-out ones to shots/not-sent/ (see shotpick.go).

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/image/draw"
)

var (
	pEnableWindow  = user32.NewProc("EnableWindow")
	pSetScrollInfo = user32.NewProc("SetScrollInfo")
	pFrameRect     = user32.NewProc("FrameRect")
)

const (
	idChooseShots, idShotsLabel = 19, 20
	idPickAll, idPickNone       = 31, 32
	pickCols                    = 3
	wmVScroll, wmMouseWheel     = 0x115, 0x20A
	wsClipChildren              = 0x02000000
)

type pickShot struct {
	shotEntry
	was      bool    // sent when the picker opened
	bmp, dim uintptr // thumbnail, and a darkened copy for left-out ones
	w, h     int32
}

type shotPicker struct {
	hwnd   uintptr
	dir    string
	shots  []pickShot
	scroll int32
}

type scrollinfo struct {
	size, mask    uint32
	min, max      int32
	page          uint32
	pos, trackPos int32
}

// layout, in pixels at this DPI
func (g *gui) pickGeom() (cellW, cellH, thumbW, thumbH, pad, head, foot int32) {
	return g.px(200), g.px(146), g.px(200), g.px(112), g.px(12), g.px(44), g.px(56)
}

func (g *gui) openPicker() {
	if g.pick.hwnd != 0 {
		bringToFront(g.pick.hwnd)
		return
	}
	dir := filepath.Join(g.sess.dir, "shots")
	list := listShots(dir)
	if len(list) == 0 {
		return
	}
	cellW, cellH, thumbW, thumbH, pad, head, foot := g.pickGeom()
	g.pick = shotPicker{dir: dir}
	for _, s := range list {
		p := pickShot{shotEntry: s, was: s.Sent}
		p.bmp, p.dim, p.w, p.h = thumbBitmaps(filepath.Join(dir, map[bool]string{true: "", false: notSent}[s.Sent], s.Base+".jpg"), thumbW, thumbH)
		g.pick.shots = append(g.pick.shots, p)
	}
	rows := int32((len(list) + pickCols - 1) / pickCols)
	cw := pad + pickCols*(cellW+pad)
	ch := head + min(rows, 3)*cellH + foot
	work := g.workAreaHere()
	hw, _, _ := pCreateWindowExW.Call(wsExTopmost|wsExDlgmodalframe,
		uintptr(unsafe.Pointer(u16("meetrecShots"+instance))), uintptr(unsafe.Pointer(u16("meetrec – screenshots to send"))),
		wsCaption|wsSysmenu|wsVscroll|wsClipChildren, 0, 0, uintptr(cw), uintptr(ch), g.fin.hwnd, 0, 0, 0)
	g.pick.hwnd = hw
	if !g.fin.light {
		darkTitleBar(hw)
	}
	// size the window so its inside is cw x ch, then centre it where the finish window is
	var wr, cr rect32
	pGetWindowRect.Call(hw, uintptr(unsafe.Pointer(&wr)))
	pGetClientRect.Call(hw, uintptr(unsafe.Pointer(&cr)))
	W, H := cw+(wr.Right-wr.Left)-cr.Right, ch+(wr.Bottom-wr.Top)-cr.Bottom
	at := centreIn(work, int(W), int(H))
	pSetWindowPos.Call(hw, 0, uintptr(at.X), uintptr(at.Y), uintptr(W), uintptr(H), 0x4|0x10) // no z-order change, no activate

	style := uintptr(0)
	if !g.fin.light {
		style = bsOwnerDraw
	}
	button := func(text string, x, w int32, id int) {
		b, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))), uintptr(unsafe.Pointer(u16(text))),
			wsChild|wsVisible|wsTabstop|style, uintptr(x), uintptr(ch-foot+g.px(12)), uintptr(w), uintptr(g.px(30)), hw, uintptr(id), 0, 0)
		pSendMessageW.Call(b, wmSetFont, g.font, 1)
	}
	button("All", pad, g.px(80), idPickAll)
	button("None", pad+g.px(88), g.px(80), idPickNone)
	button("Done", cw-pad-g.px(96), g.px(96), idOK)
	g.pickScroll(0)
	pEnableWindow.Call(g.fin.hwnd, 0) // one window at a time
	pShowWindow.Call(hw, swShow)
	bringToFront(hw)
}

// thumbBitmaps decodes a preview and makes two bitmaps that fit w x h: as is, and darkened.
func thumbBitmaps(path string, w, h int32) (bmp, dim uintptr, bw, bh int32) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, 0, 0
	}
	src, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return 0, 0, 0, 0
	}
	sb := src.Bounds()
	bw, bh = w, int32(int64(sb.Dy())*int64(w)/int64(max(sb.Dx(), 1)))
	if bh > h {
		bw, bh = int32(int64(sb.Dx())*int64(h)/int64(max(sb.Dy(), 1))), h
	}
	scaled := image.NewRGBA(image.Rect(0, 0, int(bw), int(bh)))
	draw.ApproxBiLinear.Scale(scaled, scaled.Bounds(), src, sb, draw.Src, nil)
	mk := func(f float64) uintptr {
		bi := bitmapinfoheader{Width: bw, Height: -bh, Planes: 1, BitCount: 32}
		bi.Size = uint32(unsafe.Sizeof(bi))
		var bits unsafe.Pointer
		b, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
		if b == 0 {
			return 0
		}
		px := unsafe.Slice((*uint32)(bits), int(bw*bh))
		for i := range px {
			p := scaled.Pix[4*i : 4*i+3]
			px[i] = uint32(float64(p[0])*f)<<16 | uint32(float64(p[1])*f)<<8 | uint32(float64(p[2])*f)
		}
		return b
	}
	return mk(1), mk(0.3), bw, bh
}

// pickScroll scrolls the thumbnails to pos (clamped) and updates the scroll bar.
func (g *gui) pickScroll(pos int32) {
	_, cellH, _, _, _, head, foot := g.pickGeom()
	var cr rect32
	pGetClientRect.Call(g.pick.hwnd, uintptr(unsafe.Pointer(&cr)))
	view := cr.Bottom - head - foot
	total := int32((len(g.pick.shots)+pickCols-1)/pickCols) * cellH
	g.pick.scroll = max(0, min(pos, total-view))
	si := scrollinfo{mask: 0x1 | 0x2 | 0x4, max: total - 1, page: uint32(max(view, 1)), pos: g.pick.scroll} // SIF_RANGE|SIF_PAGE|SIF_POS
	si.size = uint32(unsafe.Sizeof(si))
	pSetScrollInfo.Call(g.pick.hwnd, 1, uintptr(unsafe.Pointer(&si)), 1) // SB_VERT
	pInvalidateRect.Call(g.pick.hwnd, 0, 0)
}

// pickAt: the screenshot under a point in the window, or -1.
func (g *gui) pickAt(x, y int32) int {
	cellW, cellH, thumbW, thumbH, pad, head, foot := g.pickGeom()
	var cr rect32
	pGetClientRect.Call(g.pick.hwnd, uintptr(unsafe.Pointer(&cr)))
	if y < head || y >= cr.Bottom-foot || x < pad {
		return -1
	}
	col, cy := (x-pad)/(cellW+pad), y-head+g.pick.scroll
	row := cy / cellH
	if col >= pickCols || (x-pad)%(cellW+pad) >= thumbW || cy%cellH >= thumbH+g.px(24) {
		return -1
	}
	i := int(row)*pickCols + int(col)
	if i >= len(g.pick.shots) {
		return -1
	}
	return i
}

func (g *gui) paintPicker(hdc uintptr) {
	cellW, cellH, thumbW, thumbH, pad, head, foot := g.pickGeom()
	var cr rect32
	pGetClientRect.Call(g.pick.hwnd, uintptr(unsafe.Pointer(&cr)))
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(cr.Right), uintptr(cr.Bottom))
	old, _, _ := pSelectObject.Call(mem, bmp)
	defer func() {
		pSelectObject.Call(mem, old)
		pDeleteObject.Call(bmp)
		pDeleteDC.Call(mem)
	}()
	bg, field, text, muted := dark.panel, dark.field, dark.text, dark.muted
	if g.fin.light {
		bg, field, text, muted = rgb(255, 255, 255), rgb(235, 235, 235), rgb(0, 0, 0), rgb(90, 90, 90)
	}
	accent := accentWork
	if g.fin.personalOn {
		accent = accentPersonal
	}
	fill := func(r rect32, c uintptr) { pFillRect.Call(mem, uintptr(unsafe.Pointer(&r)), brush(c)) }
	write := func(s string, r rect32, c uintptr, font uintptr, flags uintptr) {
		pSetTextColor.Call(mem, c)
		of, _, _ := pSelectObject.Call(mem, font)
		t := u16(s)
		pDrawTextW.Call(mem, uintptr(unsafe.Pointer(t)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags)
		pSelectObject.Call(mem, of)
	}
	fill(cr, bg)
	pSetBkMode.Call(mem, 1)
	img, _, _ := pCreateCompatibleDC.Call(hdc)
	defer pDeleteDC.Call(img)
	for i, s := range g.pick.shots {
		x := pad + int32(i%pickCols)*(cellW+pad)
		y := head + int32(i/pickCols)*cellH - g.pick.scroll
		if y+cellH < head || y > cr.Bottom-foot {
			continue
		}
		fill(rect32{x, y, x + thumbW, y + thumbH}, field)
		if b := map[bool]uintptr{true: s.bmp, false: s.dim}[s.Sent]; b != 0 {
			ob, _, _ := pSelectObject.Call(img, b)
			pBitBlt.Call(mem, uintptr(x+(thumbW-s.w)/2), uintptr(y+(thumbH-s.h)/2), uintptr(s.w), uintptr(s.h), img, 0, 0, 0x00CC0020)
			pSelectObject.Call(img, ob)
		}
		box := rect32{x + g.px(6), y + g.px(6), x + g.px(28), y + g.px(28)}
		if s.Sent {
			fill(box, accent)
			write("✓", box, rgb(255, 255, 255), g.fontBold, 0x1|0x4|0x20)
		} else {
			fill(box, bg)
			pFrameRect.Call(mem, uintptr(unsafe.Pointer(&box)), brush(muted))
		}
		label := "at " + fmtDur(s.At)
		c := text
		if !s.Sent {
			label, c = label+" · not sent", muted
		}
		write(label, rect32{x, y + thumbH + g.px(4), x + cellW, y + thumbH + g.px(24)}, c, g.font, 0x20|0x4)
	}
	// header and footer over the scrolled thumbnails
	fill(rect32{0, 0, cr.Right, head}, bg)
	fill(rect32{0, cr.Bottom - foot, cr.Right, cr.Bottom}, bg)
	n := 0
	for _, s := range g.pick.shots {
		if s.Sent {
			n++
		}
	}
	write(fmt.Sprintf("Click a screenshot to leave it out. %d of %d will be sent; the rest stay on this PC.", n, len(g.pick.shots)),
		rect32{pad, 0, cr.Right - pad, head}, text, g.font, 0x20|0x4)
	pBitBlt.Call(hdc, 0, 0, uintptr(cr.Right), uintptr(cr.Bottom), mem, 0, 0, 0x00CC0020)
}

// closePicker applies the choice (moves files), frees the thumbnails and goes back to the
// finish window.
func (g *gui) closePicker() {
	p := g.pick
	if p.hwnd == 0 {
		return
	}
	g.pick = shotPicker{}
	var failed error
	for _, s := range p.shots {
		if s.Sent != s.was {
			if err := setShotSent(p.dir, s.Base, s.Sent); err != nil && failed == nil {
				failed = err
			}
		}
		for _, b := range []uintptr{s.bmp, s.dim} {
			if b != 0 {
				pDeleteObject.Call(b)
			}
		}
	}
	if g.fin.hwnd != 0 {
		pEnableWindow.Call(g.fin.hwnd, 1)
		pSetWindowTextW.Call(g.fin.shots, uintptr(unsafe.Pointer(u16(shotsLine(listShots(p.dir))))))
	}
	pDestroyWindow.Call(p.hwnd)
	if g.fin.hwnd != 0 {
		bringToFront(g.fin.hwnd)
	}
	if failed != nil {
		messageBox(g.fin.hwnd, "Couldn't move a screenshot: "+failed.Error(), mbIconWarning)
	}
}

func pickProc(hwnd, m, wp, lp uintptr) uintptr {
	if hwnd != g.pick.hwnd {
		r, _, _ := pDefWindowProcW.Call(hwnd, m, wp, lp)
		return r
	}
	switch m {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintstruct
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		g.paintPicker(hdc)
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmDrawItem:
		g.drawButton(*(**drawitem)(unsafe.Pointer(&lp)))
		return 1
	case wmLButtonDown:
		if i := g.pickAt(int32(loword(lp)), int32(hiword(lp))); i >= 0 {
			g.pick.shots[i].Sent = !g.pick.shots[i].Sent
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmMouseWheel:
		_, cellH, _, _, _, _, _ := g.pickGeom()
		g.pickScroll(g.pick.scroll - int32(hiword(wp))*cellH/2/120)
		return 0
	case wmVScroll:
		_, cellH, _, _, _, head, foot := g.pickGeom()
		var cr rect32
		pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
		page := cr.Bottom - head - foot
		switch pos := g.pick.scroll; loword(wp) {
		case 0:
			g.pickScroll(pos - cellH/2)
		case 1:
			g.pickScroll(pos + cellH/2)
		case 2:
			g.pickScroll(pos - page)
		case 3:
			g.pickScroll(pos + page)
		case 4, 5: // SB_THUMBPOSITION, SB_THUMBTRACK
			g.pickScroll(int32(uint16(wp >> 16)))
		}
		return 0
	case wmCommand:
		switch loword(wp) {
		case idPickAll, idPickNone:
			for i := range g.pick.shots {
				g.pick.shots[i].Sent = loword(wp) == idPickAll
			}
			pInvalidateRect.Call(hwnd, 0, 0)
		case idOK, idCancel:
			g.closePicker()
		}
		return 0
	case wmClose:
		g.closePicker()
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, m, wp, lp)
	return r
}
