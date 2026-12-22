package main

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestFolderProjectAndRecovery(t *testing.T) {
	_, dir := fixture(t)
	for _, pair := range [][2]string{{"001.png", "Trang 1.png"}, {"002.png", "Trang 10.PNG"}, {"003.png", "Trang 2.png"}} {
		if err := os.Rename(filepath.Join(dir, pair[0]), filepath.Join(dir, pair[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := writePSD(filepath.Join(dir, "Trang 2.psd"), image.NewNRGBA(image.Rect(0, 0, 44, 50))); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "nested.png"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"skip.json", "bad.png"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("broken"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	a := newApp()
	a.recoveryRoot = t.TempDir()
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	defer func() { a.doc.Peek().discardWorkspace() }()
	if !tt.HasText("Mở thư mục ảnh") || !tt.DropFiles(ui.Point{X: 480, Y: 300}, dir) {
		t.Fatal("missing folder input")
	}
	waitText(t, tt, "1 / 4")
	c := a.doc.Peek()
	if !c.folder || c.externalOCR() || !strings.Contains(a.problem.Peek(), "bad.png") {
		t.Fatal(a.problem.Peek(), tt.Texts())
	}
	want := []string{"Trang 1.png", "Trang 2.png", "Trang 2.psd", "Trang 10.PNG"}
	for i, p := range c.Pages {
		if p.index != i || p.Image != want[i] {
			t.Fatal("natural order", i, p.Image)
		}
	}
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "2 / 4")
	v := a.current.Peek()
	v.applyChanges([]patch{maskedPatchForTest("Brush 1", image.Rect(3, 3, 12, 12))})
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	waitText(t, tt, "1 / 4")
	if err := tt.Click("Đóng ảnh · Ctrl+W"); err != nil {
		t.Fatal(err)
	}
	waitText(t, tt, "1 / 3")
	tt.Advance(time.Second)
	c = a.doc.Peek()
	if c.Pages[0].Image != want[1] || len(c.Pages[0].edits) != 1 || !c.Pages[0].unsaved || c.Pages[2].index != 2 {
		t.Fatal("closing one image changed the others")
	}
	if _, err := os.Stat(filepath.Join(dir, want[0])); err != nil {
		t.Fatal(err)
	}
	restored, err := readJournal(c.workDir)
	if err != nil || !restored.folder || len(restored.Pages) != 3 || restored.Pages[0].Image != want[1] || len(restored.Pages[0].edits) != 1 {
		t.Fatal("recovered wrong open set", err, tt.Texts())
	}
	out := t.TempDir()
	path := filepath.Join(out, "folder.afang")
	if err = c.writeProject(t.Context(), path, a.current.Peek().snapshot(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	doc, err := readProject(path, t.TempDir())
	if err != nil || len(doc.Pages) != 3 || doc.Pages[1].Image != "Trang 2.psd" || len(doc.Pages[0].edits) != 1 {
		t.Fatal("folder project", err)
	}
	for _, kind := range []outputKind{outputPSD, outputPNG} {
		saved := make([]bool, len(c.Pages))
		if err = c.exportPages(t.Context(), out, kind, saved, func(int) {}); err != nil || slices.Contains(saved, false) {
			t.Fatal("batch", kind, err)
		}
	}
	files, err := os.ReadDir(out)
	if err != nil || len(files) != 7 {
		t.Fatal("output collision", files, err)
	}
}

func TestCloseAndReloadFolder(t *testing.T) {
	file, dir := fixture(t)
	a := newApp()
	a.recoveryRoot = t.TempDir()
	tt := ui.NewTester(a.view, 1000, 640)
	defer tt.Close()
	defer func() { a.doc.Peek().discardWorkspace() }()
	a.drop([]string{file, dir})
	waitText(t, tt, "1 / 3")
	if !a.doc.Peek().externalOCR() {
		t.Fatal("JSON with images should keep OCR")
	}
	tt.Key(ui.Cmd, ui.KeyW)
	waitText(t, tt, "Mở thư mục ảnh")
	if a.doc.Peek() != nil || a.current.Peek() != nil || a.list != nil {
		t.Fatal("closed OCR still mounted")
	}
	a.drop([]string{dir})
	waitText(t, tt, "1 / 3")
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "2 / 3")
	tt.Key(ui.Cmd, ui.KeyW)
	waitText(t, tt, "2 / 2")
	if a.current.Peek().Image != "003.png" {
		t.Fatal("expected next page")
	}
	tt.Key(0, ui.KeyF5)
	waitText(t, tt, "3 / 3")
	if a.current.Peek().Image != "003.png" {
		t.Fatal("lost focus after rescan")
	}
	tt.Key(ui.Cmd, ui.KeyW)
	waitText(t, tt, "2 / 2")
	if a.current.Peek().Image != "002.png" {
		t.Fatal("closing last should go back")
	}
	work := a.doc.Peek().workDir
	tt.Key(ui.Cmd|ui.Shift, ui.KeyW)
	waitText(t, tt, "Mở thư mục ảnh")
	if _, err := os.Stat(work); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("recovery session still open", err)
	}
	a.loadImage(filepath.Join(dir, "001.png"))
	waitText(t, tt, "1 / 1")
	a.drop([]string{t.TempDir()})
	waitText(t, tt, "thư mục không có ảnh PNG, JPEG, WebP, BMP, TIFF hoặc PSD")
	if a.current.Peek() == nil || a.current.Peek().Image != "001.png" {
		t.Fatal("empty folder replaced open document")
	}
	tt.Key(ui.Cmd, ui.KeyW)
	waitText(t, tt, "Mở thư mục ảnh")
	if a.doc.Peek() != nil || a.problem.Peek() != "" {
		t.Fatal("image not closed")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if result := scanFolder(ctx, &folderRequest{dir: dir}); !errors.Is(result.err, context.Canceled) || result.doc != nil {
		t.Fatal("canceled scan was applied", result.err)
	}
}
