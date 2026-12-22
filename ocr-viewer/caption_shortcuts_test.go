package main

import (
	"bytes"
	"image"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCaptionShortcuts(t *testing.T) {
	lib := testLibrary(t)
	c, path := editableChapter(t, lib)
	a := newApp()
	a.fonts.Set(lib)
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.doc.Set(c)
	waitText(t, tt, "1 / 3")
	v := a.current.Peek()
	stage, ok := tt.Find("Ảnh gốc")
	if !ok {
		t.Fatal("missing stage")
	}
	point := func(i int) ui.Point {
		r := v.cam.Peek().project(v.page, stage.W, stage.H, 1).box(v.displayRect(i))
		return ui.Point{X: stage.X + r.X + r.W/2, Y: stage.Y + r.Y + r.H/2}
	}
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatal(err)
		}
	}
	click("行こう！")
	if tt.Clipboard() != "行こう！" {
		t.Fatal("original click", tt.Clipboard())
	}
	tt.HoldModifiers(ui.Shift)
	click("가자")
	if tt.Clipboard() != "行こう！" || !v.marked[0].Peek() || !v.marked[1].Peek() {
		t.Fatal("shift copy or selection", tt.Clipboard())
	}
	tt.ClickAt(point(1))
	if !v.marked[0].Peek() || v.marked[1].Peek() {
		t.Fatal("toggle canvas selection")
	}
	tt.HoldModifiers(0)
	tt.ClickAt(point(1))
	tt.HoldModifiers(ui.Shift)
	tt.ClickAt(point(0))
	tt.HoldModifiers(0)
	if !v.marked[0].Peek() || !v.marked[1].Peek() {
		t.Fatal("canvas shift-click")
	}
	click("Chọn cả trang")
	p1, p2 := point(0), point(1)
	tt.HoldModifiers(ui.Shift)
	tt.PressButton(p1, 0, 1)
	tt.MoveTo(p2)
	tt.ReleaseButton(p2, 0)
	tt.HoldModifiers(0)
	if !v.marked[0].Peek() || !v.marked[1].Peek() || v.letters[0].pixels.Rect.Min.X != 203 {
		t.Fatal("marquee must select without moving letters")
	}
	// Each requested size starts from that layer's own points.
	v.letters[1].info.SizePT = 17.5
	v.letters[1].info.SizePX = 17.5
	wait := func(first, second float64) {
		t.Helper()
		end := time.Now().Add(6 * time.Second)
		for v.busy.Peek() && time.Now().Before(end) {
			time.Sleep(time.Millisecond)
			tt.Frame()
		}
		if v.busy.Peek() || a.problem.Peek() != "" || v.editSlot.Peek() != 0 || a.index.Peek() != 0 || v.letters[0].info.SizePT != first || v.letters[1].info.SizePT != second {
			t.Fatal("bad shortcut", first, second, v.letters[0].info.SizePT, v.letters[1].info.SizePT, a.problem.Peek(), tt.Texts())
		}
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyComma)
	wait(21, 16.5)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyRight)
	wait(22, 17.5)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyPeriod)
	wait(23, 18.5)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyLeft)
	wait(22, 17.5)
	tt.ClickAt(point(0))
	click("Giảm 1 pt · Ctrl+Shift+< hoặc ←")
	wait(21, 17.5)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyComma)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyComma)
	wait(19, 17.5)
	layers, err := c.readTypeset(path)
	if err != nil || layers[0][0].info.SizePT != 19 || layers[0][1].info.SizePT != 17.5 || layers[1][0].info.SizePT != 22 || layers[0][0].pixels.Rect.Min.X == 203 || !slices.Equal(layers[0][0].info.Lines, v.letters[0].info.Lines) {
		t.Fatal("original layout did not get refitted", err)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatal(u)
	}
}

func TestCaptionVisibility(t *testing.T) {
	c, path := editableChapter(t, testLibrary(t))
	a := newApp()
	tt := ui.NewTester(a.view, 1220, 800)
	defer tt.Close()
	a.doc.Set(c)
	waitText(t, tt, "1 / 3")
	v := a.current.Peek()
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
	}
	click("Ẩn bản dịch vùng 1")
	click("Ẩn toàn bộ bản dịch")
	if v.showsCaption(1) || v.displayRect(1) != v.boxes[1].rect || v.psdLayers()[1].hidden {
		t.Fatal("master switch leaked to PSD or canvas")
	}
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "2 / 3")
	if a.current.Peek().showsCaption(0) {
		t.Fatal("translation appeared on page change")
	}
	click("Hiện toàn bộ bản dịch")
	if !a.current.Peek().showsCaption(0) || v.showsCaption(0) || !v.showsCaption(1) {
		t.Fatal("lost per-layer visibility")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("master switch modified JSON", err)
	}
}

func TestOnlyPaintedCaptionsConflict(t *testing.T) {
	c, path := editableChapter(t, testLibrary(t))
	p := c.Pages[0]
	move := func(i, dx, dy int) error {
		return c.saveCaptions(captionChanges{{0, i}: p.letters[i].moved(image.Pt(dx, dy))})
	}
	if err := move(1, 40, 66); err != nil {
		t.Fatal(err)
	}
	if err := move(0, -170, 80); err != nil {
		t.Fatal("moved through old OCR box", err)
	}
	if !p.letters[0].pixels.Rect.Overlaps(p.boxes[1].rect) {
		t.Fatal("test missed old box")
	}
	if err := move(0, 0, 55); err != nil {
		t.Fatal("transparent edges may overlap", err)
	}
	if !p.letters[0].pixels.Rect.Overlaps(p.letters[1].pixels.Rect) {
		t.Fatal("test missed padding")
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = move(0, 10, 5); err == nil {
		t.Fatal("ink collision accepted")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("invalid move changed file", err)
	}
}

func TestStepTightCaption(t *testing.T) {
	lib := testLibrary(t)
	c, path := editableChapter(t, lib)
	at := slot{0, 0}
	initial, err := refit(t.Context(), lib, c.Pages, at, editRequest{text: "MMMM", setSize: true, sizePT: 17})
	if err != nil {
		t.Fatal(err)
	}
	first := initial[at]
	first.info.Safe = slices.Clone(first.info.Box)
	first.info.Padding = 2
	if err = c.saveCaptions(initial); err != nil {
		t.Fatal(err)
	}
	for _, delta := range []int{1, -1} {
		req := editRequest{group: &captionGroup{slots: []slot{at}}, setSize: true, stepPT: delta}
		next, e := refit(t.Context(), lib, c.Pages, at, req)
		if e != nil {
			t.Fatal(e)
		}
		if e = c.saveCaptions(next); e != nil {
			t.Fatal(e)
		}
		layers, e := c.readTypeset(path)
		if e != nil {
			t.Fatal(e)
		}
		it := layers[0][0].info
		if (it.Outset > 0) != (delta > 0) || !slices.Equal(it.Safe, first.info.Safe) || !slices.Equal(it.Source, first.info.Source) || it.SizePT != 17+float64(max(delta, 0)) {
			t.Fatal("tight caption lost anchor or sizing", it)
		}
	}
}
