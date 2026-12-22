package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/oov/psd"
)

func TestProjectPortable(t *testing.T) {
	c, layout := editableChapter(t, testLibrary(t))
	a := newApp()
	a.doc.Set(c)
	p := c.Pages[0]
	r := p.boxes[0].rect
	mask := image.NewAlpha(r)
	mask.Pix[0] = 255
	clean := maskedPatch("Clean 1", image.White, image.Point{}, mask)
	clean.remaining = mask
	p.addLayers([]patch{clean})
	p.addLayers([]patch{maskedPatch("Gemini 1", image.White, image.Point{}, mask)})
	p.edits[1].hidden = true
	p.letters[0].hidden = true
	p.typeDirty = true
	v := newSheet(a, c.Pages[1], &picture{})
	v.cam.Set(camera{2, -26, -330})
	v.selected.Set(1)
	v.marked[1].Set(true)
	v.showPages.Set(false)
	path := filepath.Join(t.TempDir(), "Dự án.afang")
	legacy := v.snapshot()
	legacy.Tool = 1
	if err := c.writeProject(t.Context(), path, legacy, func(int) {}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err = c.writeProject(ctx, path, v.snapshot(), func(int) { cancel() }); !errors.Is(err, context.Canceled) {
		t.Fatal("cancel", err)
	}
	if after, e := os.ReadFile(path); e != nil || !bytes.Equal(before, after) {
		t.Fatal("failed save replaced good archive", e)
	}
	for _, file := range []string{c.file, layout, filepath.Join(c.dir, p.Image)} {
		if err = os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
	b := newApp()
	b.recoveryRoot = t.TempDir()
	tt := ui.NewTester(b.view, 1100, 700)
	defer tt.Close()
	b.drop([]string{path})
	doc := b.doc.Peek()
	if doc == nil {
		t.Fatal(b.problem.Peek())
	}
	defer doc.discardWorkspace()
	waitText(t, tt, "2 / 3")
	current := b.current.Peek()
	if current.cam.Peek() != v.cam.Peek() || current.selected.Peek() != 1 || !current.marked[1].Peek() || current.snapshot().Tool != 0 || b.showPages.Peek() || doc.documentPath() != path {
		t.Fatal("view not restored", current.snapshot())
	}
	page1 := doc.Pages[0]
	if len(page1.edits) != 2 || !page1.edits[1].hidden || !page1.letters[0].hidden || page1.letters[0].info.Text != "Xin chào!" || page1.unsaved || page1.typeDirty ||
		!slices.Equal(page1.undoSteps, []int{0, 1}) || !bytes.Equal(page1.edits[0].remaining.Pix, mask.Pix) || !bytes.Equal(page1.edits[0].pixels.Pix, clean.pixels.Pix) {
		t.Fatal("lost layers, mask or edit history")
	}
	tt.Key(0, ui.KeyLeft)
	waitText(t, tt, "1 / 3")
	tt.Key(ui.Cmd, ui.KeyZ)
	if len(page1.edits) != 1 || !doc.projectDirty {
		t.Fatal("undo after reopening did not flag project changes")
	}
	if after, e := os.ReadFile(path); e != nil || !bytes.Equal(before, after) {
		t.Fatal("temporary edits changed the archive", e)
	}
	if u := tt.Untracked(); len(u) != 0 {
		t.Fatal(u)
	}
}

func TestCrashRecovery(t *testing.T) {
	file, dir := fixture(t)
	root := t.TempDir()
	a := newApp()
	a.recoveryRoot = root
	tt := ui.NewTester(a.view, 1100, 700)
	a.loadDocument(file, dir, 0, "")
	waitText(t, tt, "1 / 3")
	if err := tt.Click(batchLabel); err != nil {
		t.Fatal(err)
	}
	waitText(t, tt, batchLabel)
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "2 / 3")
	v := a.current.Peek()
	v.toggleLayer(0)
	tt.Frame()
	blob := v.edits[0].blob
	if blob == "" || a.problem.Peek() != "" {
		t.Fatal("layer missing from journal", a.problem.Peek())
	}
	v.selected.Set(1)
	v.cam.Set(camera{1.5, -31, -500})
	tt.Key(0, ui.KeyF7)
	tt.Advance(time.Second)
	if v.edits[0].blob != blob {
		t.Fatal("camera changes rewrote immutable pixels")
	}
	b := newApp()
	b.recoveryRoot = root
	b.recoverLast()
	if b.doc.Peek() != nil {
		t.Fatal("opened another window's live session")
	}
	tt.Close()
	c := a.doc.Peek()
	releaseSession(c.lock)
	c.lock = nil
	reopened := ui.NewTester(b.view, 1100, 700)
	defer reopened.Close()
	b.recoverLast()
	doc := b.doc.Peek()
	if doc == nil {
		t.Fatal("could not restore session", b.problem.Peek())
	}
	defer doc.discardWorkspace()
	waitText(t, reopened, "2 / 3")
	got := b.current.Peek()
	if got.cam.Peek() != v.cam.Peek() || got.selected.Peek() != 1 || b.showLayers.Peek() ||
		len(doc.Pages[0].edits) != 2 || !doc.Pages[0].unsaved || len(got.edits) != 1 || got.edits[0].blob != blob || !got.edits[0].hidden {
		t.Fatal("incorrect recovered state", got.snapshot(), b.problem.Peek())
	}
	if err := os.WriteFile(file, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readJournal(doc.workDir); err == nil {
		t.Fatal("replayed a journal over changed source")
	}
	if u := reopened.Untracked(); len(u) > 0 {
		t.Fatal(u)
	}
}

func TestProjectRejectsInvalidLayers(t *testing.T) {
	file, dir := fixture(t)
	c, err := readChapter(file)
	if err != nil {
		t.Fatal(err)
	}
	a := newApp()
	a.doc.Set(c)
	v := newSheet(a, c.Pages[0], &picture{})
	v.addLayers([]patch{{name: "Clean 1", pixels: image.NewNRGBA(v.boxes[0].rect)}})
	for _, bad := range []func(*projectState){
		func(s *projectState) { s.Page = 3 },
		func(s *projectState) { s.Tool = 3 },
		func(s *projectState) { s.Pages[0].Layers[0].Blob = "../001.png" },
		func(s *projectState) { s.Pages[0].Layers[0].Rect.Max.X = 301 },
		func(s *projectState) { s.Pages[0].Undo = []int{1} },
		func(s *projectState) { s.Pages[0].HiddenText = []int{0} },
		func(s *projectState) { s.Pages[0].Layers[0].Blob = "layer-missing" },
	} {
		state := v.snapshot()
		bad(&state)
		if err = state.restore(c, os.DirFS(dir)); err == nil {
			t.Fatal("accepted invalid state", state)
		}
	}
}

func TestExportPSDs(t *testing.T) {
	c, _ := editableChapter(t, testLibrary(t))
	c.Pages[0].letters[0].hidden = true
	dir := t.TempDir()
	file := filepath.Join(dir, "chuong_01_001_typeset.psd")
	if err := os.WriteFile(file, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	saved := make([]bool, 3)
	if err := c.exportPages(t.Context(), dir, outputPSD, saved, func(int) {}); err != nil || !slices.Equal(saved, []bool{true, true, true}) {
		t.Fatal(err, saved)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "existing" {
		t.Fatal("overwrote existing PSD", err)
	}
	for i, name := range []string{"001_typeset (2)", "002_typeset", "003_clean"} {
		raw, err := os.ReadFile(filepath.Join(dir, "chuong_01_"+name+".psd"))
		if err != nil {
			t.Fatal(err)
		}
		doc, _, err := psd.Decode(bytes.NewReader(raw), nil)
		if err != nil || len(doc.Layer) != 1+len(c.Pages[i].letters) {
			t.Fatal(name, err)
		}
		if i == 0 && (doc.Layer[1].Visible() || !bytes.Contains(raw, []byte("TySh"))) {
			t.Fatal("hidden type layer lost")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	clear(saved)
	if err := c.exportPages(ctx, t.TempDir(), outputPSD, saved, func(i int) {
		if i == 2 {
			cancel()
		}
	}); !errors.Is(err, context.Canceled) || !slices.Equal(saved, []bool{true, false, false}) {
		t.Fatal("partial export after cancel", saved, err)
	}
	if err := os.Remove(filepath.Join(c.dir, c.Pages[1].Image)); err != nil {
		t.Fatal(err)
	}
	if err := c.exportPages(t.Context(), t.TempDir(), outputPSD, saved, func(int) {}); err == nil || !strings.Contains(err.Error(), "002.png") || !slices.Equal(saved, []bool{true, false, true}) {
		t.Fatal("did not isolate a missing image", saved, err)
	}
}

func TestExportPNGs(t *testing.T) {
	c, _ := editableChapter(t, testLibrary(t))
	first := c.Pages[0]
	for _, b := range first.boxes {
		clean := image.NewNRGBA(b.rect)
		draw.Draw(clean, b.rect, image.White, image.Point{}, draw.Src)
		first.edits = append(first.edits, patch{pixels: clean})
	}
	first.letters[0].hidden = true
	first.edits = append(first.edits, patch{pixels: image.NewNRGBA(image.Rect(0, 0, 10, 10)), hidden: true})
	draw.Draw(first.edits[2].pixels, first.edits[2].pixels.Rect, image.Black, image.Point{}, draw.Src)
	c.Pages[1].hideTranslations = true
	dir := t.TempDir()
	path := filepath.Join(dir, "chuong_01_001_typeset.png")
	if err := os.WriteFile(path, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	saved := make([]bool, 3)
	if err := c.exportPages(t.Context(), dir, outputPNG, saved, func(int) {}); err != nil || !slices.Equal(saved, []bool{true, true, true}) {
		t.Fatal("export PNG", err, saved)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "existing" {
		t.Fatal("overwrote PNG", err)
	}
	for i, name := range []string{"001_typeset (2)", "002_typeset", "003_clean"} {
		data, err := os.ReadFile(filepath.Join(dir, "chuong_01_"+name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		want, err := c.Pages[i].decode(c.dir)
		if err != nil {
			t.Fatal(err)
		}
		expected := imageNRGBA(want)
		if i == 0 {
			draw.Draw(expected, expected.Rect, image.White, image.Point{}, draw.Src)
			first.letters[1].apply(expected)
		}
		if img.Bounds() != expected.Rect || !bytes.Equal(imageNRGBA(img).Pix, expected.Pix) {
			t.Fatal("unexpected flattened pixels", name)
		}
	}
}

func TestOutputLifecycle(t *testing.T) {
	file, dir := fixture(t)
	out := t.TempDir()
	a := newApp()
	a.recoveryRoot = t.TempDir()
	tt := ui.NewTester(func() {
		ui.Button("Ghi dự án").OnClick(func() { a.current.Peek().startOutput(filepath.Join(out, "test.afang"), outputProject) })
		ui.Button("Tạo bản sao").OnClick(func() { a.current.Peek().startOutput(filepath.Join(out, "copy.afang"), outputProject) })
		ui.Button("Xuất cả chương").OnClick(func() { a.current.Peek().startOutput(out, outputPSD) })
		ui.Button("Xuất ảnh PNG").OnClick(func() { a.current.Peek().startOutput(out, outputPNG) })
		a.view()
	}, 1100, 800)
	defer tt.Close()
	a.loadDocument(file, dir, 0, "")
	defer func() { a.doc.Peek().discardWorkspace() }()
	waitText(t, tt, "1 / 3")
	for _, label := range []string{batchLabel, "Xuất ảnh PNG", "Ghi dự án", "Xuất cả chương"} {
		if label == "Ghi dự án" {
			v := a.current.Peek()
			v.moveLayer(1, 1)
			tt.Frame()
		}
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		waitText(t, tt, batchLabel)
		waitText(t, tt, "1 / 3")
		if a.problem.Peek() != "" || a.batchPage.Peek() != 0 || a.current.Peek().busy.Peek() {
			t.Fatal(label, tt.Texts())
		}
		if label == "Xuất ảnh PNG" && !a.current.Peek().unsaved {
			t.Fatal("PNG export marked editable layers saved")
		}
		if label == "Ghi dự án" && len(a.current.Peek().layerHistory) != 1 {
			t.Fatal("first project save lost in-session layer undo")
		}
		if label != batchLabel && label != "Xuất ảnh PNG" && a.current.Peek().unsaved {
			t.Fatal("successful save still dirty")
		}
	}
	files, err := os.ReadDir(out)
	if err != nil || len(files) != 7 {
		t.Fatal("expected one .afang, three PNG and three PSD files", files, err)
	}
	if a.doc.Peek().project != filepath.Join(out, "test.afang") || a.doc.Peek().file == file {
		t.Fatal("first save did not switch to private project")
	}
	if err = tt.Click("Tạo bản sao"); err != nil {
		t.Fatal(err)
	}
	waitText(t, tt, batchLabel)
	waitText(t, tt, "copy.afang")
	if a.doc.Peek().project != filepath.Join(out, "copy.afang") {
		t.Fatal("Save As did not update the active file")
	}
	a.current.Peek().toggleLayer(0)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyS)
	waitText(t, tt, batchLabel)
	if a.doc.Peek().projectDirty || a.problem.Peek() != "" {
		t.Fatal("Ctrl+S failed", tt.Texts())
	}
	for _, name := range []string{"test.afang", "copy.afang"} {
		saved, readErr := readProject(filepath.Join(out, name), t.TempDir())
		if readErr != nil || saved.Pages[0].edits[0].hidden != (name == "copy.afang") {
			t.Fatal("wrong Ctrl+S target", name, readErr)
		}
	}
	changed := time.Now().Add(-time.Hour)
	if err = os.Chtimes(a.doc.Peek().project, changed, changed); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if !strings.Contains(a.problem.Peek(), "đã thay đổi bên ngoài") {
		t.Fatal("silent external overwrite", tt.Texts())
	}
	path := filepath.Join(out, "test_003_clean.psd")
	a.loadImage(path)
	waitText(t, tt, "1 / 1")
	project := filepath.Join(out, "standalone.afang")
	if err = a.doc.Peek().writeProject(t.Context(), project, a.current.Peek().snapshot(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	c, err := readProject(project, t.TempDir())
	if err != nil || len(c.Pages) != 1 || !c.matches(c.dir) {
		t.Fatal("standalone PSD", err)
	}
}
