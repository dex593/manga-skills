package main

import (
	"bytes"
	"context"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestWorkspaceTools(t *testing.T) {
	file, dir := fixture(t)
	a := newApp()
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.loadDocument(file, dir, 0, "")
	waitText(t, tt, "1 / 3")
	v := a.current.Peek()
	stage := func() ui.Rect {
		t.Helper()
		r, ok := tt.Find("Ảnh gốc")
		if !ok || r.W <= 0 || r.H <= 0 {
			t.Fatal("canvas missing", tt.Texts())
		}
		return r
	}
	full := stage()
	tt.Key(0, ui.KeyF6)
	tt.Key(0, ui.KeyF7)
	if stage().W <= full.W || a.list != nil {
		t.Fatal("panels still visible")
	}
	tt.Key(0, ui.KeyDown)
	if v.selected.Peek() != 1 {
		t.Fatal("hidden layer panel blocked navigation")
	}
	tt.Key(0, ui.KeyF6)
	tt.Key(0, ui.KeyF7)
	if stage() != full || a.current.Peek() != v || a.list == nil || !tt.HasText("Vùng 2.1") {
		t.Fatal("panels lost current page or selection", stage(), tt.Texts())
	}

	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.Key1)
	tt.Key(0, ui.KeyEqual)
	if v.cam.Peek().zoom != 1.25 {
		t.Fatal("zoom", v.cam.Peek())
	}
	tt.Key(0, ui.KeyMinus)
	if v.cam.Peek().zoom != 1 {
		t.Fatal("zoom out", v.cam.Peek())
	}
	if _, ok := tt.Find("Bàn tay · H"); ok {
		t.Fatal("retired hand tool still present")
	}
	tt.Key(0, ui.KeyV)
	if !tt.Focused("Ảnh gốc") {
		t.Fatal("move tool shortcut")
	}
	box := v.boxes[1].rect
	v.cam.Set(camera{zoom: 4, x: -50, y: -280})
	tt.Frame()
	start := ui.Point{X: full.X + 35, Y: full.Y + 35}
	tt.Drag(start, ui.Point{X: start.X + 32, Y: start.Y - 24})
	if v.cam.Peek().x != -18 || v.cam.Peek().y != -304 || v.boxes[1].rect != box {
		t.Fatal("panning edited a region", v.cam.Peek(), v.boxes[1].rect)
	}
	after, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("panning changed JSON", err)
	}
	if err = tt.Click("Hiển thị"); err != nil {
		t.Fatal(err)
	}
	if err = tt.Click("Khung vùng chữ"); err != nil || a.frames.Peek() {
		t.Fatal("view menu", err)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatal(u)
	}
}

func TestLayerPanelHiddenWhileEditing(t *testing.T) {
	lib := testLibrary(t)
	c, _ := editableChapter(t, lib)
	a := newApp()
	a.fonts.Set(lib)
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.doc.Set(c)
	waitText(t, tt, "1 / 3")
	tt.Key(0, ui.KeyF7)
	tt.Key(0, ui.KeyF2)
	waitText(t, tt, "Áp dụng")
	if err := tt.Click("Hủy sửa thoại"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "2 / 3")
	tt.Key(0, ui.KeyF7)
	if _, ok := tt.Find("Thứ tự đọc và layer"); !ok {
		t.Fatal("missing panel after changing pages")
	}
}

func TestPageSwitchKeepsWorkspacePainted(t *testing.T) {
	file, dir := fixture(t)
	a := newApp()
	a.recoveryRoot = t.TempDir()
	tt := ui.NewTester(a.view, 1100, 720)
	defer tt.Close()
	a.loadDocument(file, dir, 0, "")
	defer a.doc.Peek().discardWorkspace()
	waitText(t, tt, "1 / 3")
	first := a.current.Peek()
	list := a.list
	tt.Key(0, ui.Key1)
	tt.Frame()
	stage := first.stage.Bounds()
	before := tt.Image()

	// Hold the decoder to check the frames between a navigation request and the result.
	a.pageSlot <- struct{}{}
	tt.Key(0, ui.KeyRight)
	if a.index.Peek() != 1 || a.current.Peek() != first || tt.HasText("Đang mở") {
		t.Fatal("flashed a loading view", tt.Texts())
	}
	check := func() {
		t.Helper()
		during := tt.Image()
		if a.current.Peek() != first || a.list != list || first.stage.Bounds() != stage || !tt.HasText("Vùng 2.1") {
			t.Fatal("workspace moved while waiting", tt.Texts())
		}
		for _, r := range []image.Rectangle{
			image.Rect(0, 0, 1100, int(stage.Y)-33),
			image.Rect(0, int(stage.Y), 40, 720),
			image.Rect(int(stage.X), int(stage.Y), 1100, int(stage.Y+stage.H)),
		} {
			for y := r.Min.Y; y < r.Max.Y; y++ {
				i, j := before.PixOffset(r.Min.X, y), before.PixOffset(r.Max.X, y)
				if !bytes.Equal(before.Pix[i:j], during.Pix[i:j]) {
					t.Fatalf("workspace flashed in %v at row %d", r, y)
				}
			}
		}
	}
	check()
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("Đang mở ảnh 2 / 3") {
		t.Fatal("no slow-load feedback", tt.Texts())
	}
	check()
	tt.Click("Xóa đơn sắc cả trang")
	if len(first.edits) > 0 {
		t.Fatal("edited the outgoing page")
	}
	tt.Key(0, ui.KeyLeft)
	if a.activePage() != first || first.cam.Peek().zoom != 1 || tt.HasText("Đang mở ảnh") {
		t.Fatal("lost previous view on reversal")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyLeft)
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("Đang mở ảnh") {
		t.Fatal("stale progress after reversing")
	}
	if err := tt.Click("Ảnh sau · →"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Ảnh sau · →"); err != nil {
		t.Fatal(err)
	}
	if a.index.Peek() != 2 || a.current.Peek() != first {
		t.Fatal("repeated next did not advance the pending target")
	}
	<-a.pageSlot
	waitText(t, tt, "3 / 3")
	tt.Advance(350 * time.Millisecond)
	if active := a.activePage(); active == nil || active.page.index != 2 || tt.HasText("Đang mở") || a.list != list {
		t.Fatal("stale decode won", tt.Texts())
	}
	saved, readErr := readJournal(a.doc.Peek().workDir)
	if readErr != nil || saved.resume.Page != 2 {
		t.Fatal("journal did not follow the displayed page", readErr)
	}
	if err := tt.Click("002.png"); err != nil {
		t.Fatal(err)
	}
	waitText(t, tt, "2 / 3")
	if err := tt.Click("Vừa ảnh · 0"); err != nil || a.current.Peek().cam.Peek().zoom != 0 || first.cam.Peek().zoom != 1 {
		t.Fatal("toolbar acted on previous page", err)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatal(u)
	}
}

func TestPageSwitchFailureKeepsLastImage(t *testing.T) {
	file, dir := fixture(t)
	a := newApp()
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.loadDocument(file, dir, 0, "")
	waitText(t, tt, "1 / 3")
	v := a.current.Peek()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	v.cancel = cancel
	v.busy.Set(true)
	if err := os.Remove(filepath.Join(dir, "002.png")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if ctx.Err() == nil {
		t.Fatal("previous page's job kept running")
	}
	deadline := time.Now().Add(5 * time.Second)
	for a.index.Peek() != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	if a.activePage() != v || v.busy.Peek() || !tt.HasText("1 / 3") || !tt.HasText("Vùng 2.1") {
		t.Fatal("bad page displaced the usable one", tt.Texts())
	}
	if err := tt.Click("003.png"); err != nil {
		t.Fatal(err)
	}
	waitText(t, tt, "3 / 3")
}
