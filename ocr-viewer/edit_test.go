package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/oov/psd"
)

func TestAtomicSaveCleanup(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "Chương 1.json")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writeAtomic(target, []byte("test")); err == nil {
		t.Fatal("replaced a directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || !entries[0].IsDir() || entries[0].Name() != filepath.Base(target) {
		t.Fatal("failed save left temporary files or changed the destination", entries, err)
	}
}

func TestRegionDragOnCanvas(t *testing.T) {
	lib := testLibrary(t)
	c, path := editableChapter(t, lib)
	a := newApp()
	a.fonts.Set(lib)
	tt := ui.NewTester(a.view, 1220, 800)
	defer tt.Close()
	a.doc.Set(c)
	waitText(t, tt, "1 / 3")
	tt.Key(0, ui.Key1)
	v := a.current.Peek()
	stage, ok := tt.Find("Ảnh gốc")
	if !ok {
		t.Fatal("missing canvas")
	}
	cameraBefore := v.cam.Peek()
	center := func(rect image.Rectangle) ui.Point {
		b := cameraBefore.project(v.page, stage.W, stage.H, 1).box(rect)
		return ui.Point{X: stage.X + b.X + b.W/2, Y: stage.Y + b.Y + b.H/2}
	}
	start := v.letters[0]
	from := center(start.pixels.Rect)
	to := ui.Point{X: from.X - 60, Y: from.Y + 45}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	original = bytes.Replace(original, []byte(`"type_bbox":`), []byte(`"size":42,"faux_bold":false,"type_bbox":`), 1)
	if err = os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = c.readTypeset(path); err != nil {
		t.Fatal(err)
	}
	tt.PressButton(from, 0, 1)
	tt.MoveTo(to)
	want := start.pixels.Rect.Add(image.Pt(-60, 45))
	if !v.resizing || v.previewRect != want || v.dragType == nil || v.cam.Peek() != cameraBefore {
		t.Fatal("no live movement", v.previewRect, want)
	}
	beforeRelease, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(original, beforeRelease) {
		t.Fatal("saved before release")
	}
	tt.ReleaseButton(to, 0)
	if v.resizing || v.dragType != nil || v.letters[0].pixels.Rect != want {
		t.Fatal(v.problem.Peek(), v.letters[0].pixels.Rect)
	}
	layers, err := c.readTypeset(path)
	if err != nil {
		t.Fatal(err)
	}
	got := layers[0][0]
	if !slices.Equal(got.info.Offset, []int{-60, 45}) || !slices.Equal(got.info.Source, start.info.Source) || !slices.Equal(got.info.Safe, start.info.Safe) || !bytes.Equal(start.pixels.Pix, got.pixels.Pix) || got.pixels.Rect != want || !slices.Equal(got.info.LineBoxes[0], []int{145, 69, 183, 78}) {
		t.Fatal("move round trip", got.info)
	}
	edits, err := refit(t.Context(), lib, c.Pages, slot{0, 0}, editRequest{text: "Chào!", setSize: true, sizePT: 15})
	if err != nil || !slices.Equal(edits[slot{0, 0}].info.Offset, got.info.Offset) {
		t.Fatal("refit lost offset", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(after, []byte(`"size": 42`)) || !bytes.Contains(after, []byte(`"faux_bold": false`)) {
		t.Fatal("drag discarded style metadata")
	}
	tt.Drag(to, center(v.letters[1].pixels.Rect))
	rejected, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, rejected) || v.letters[0].pixels.Rect != want || v.problem.Peek() == "" {
		t.Fatal("failed to reject overlap", err)
	}
	if err = tt.Click("Đóng thông báo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Drag(to, from)
	if len(v.letters[0].info.Offset) != 0 || v.letters[0].pixels.Rect != start.pixels.Rect {
		t.Fatal("move back", v.letters[0].info)
	}
	if err = tt.Click("Gỡ bản dịch"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, found := tt.Find("Chọn cả trang"); found {
		t.Fatal("select all still present")
	}
	r := v.boxes[1].rect
	pt := center(r)
	tt.Drag(pt, ui.Point{X: pt.X + 14, Y: pt.Y - 20})
	saved, err := readChapter(c.file)
	if err != nil || saved.Pages[0].boxes[1].rect != r.Add(image.Pt(14, -20)) || v.cam.Peek() != cameraBefore {
		t.Fatal("OCR move", err, v.boxes[1].rect)
	}
	cameraBefore = camera{zoom: .2}
	v.cam.Set(cameraBefore)
	tt.Frame()
	r = v.boxes[1].rect
	pt = center(r)
	tt.Drag(pt, ui.Point{X: pt.X + 6, Y: pt.Y + 4})
	if v.boxes[1].rect != r.Add(image.Pt(30, 20)) {
		t.Fatal("tiny selected box resized instead of moving", v.boxes[1].rect)
	}
	if err = tt.Click("Sao chép tọa độ"); err != nil || tt.Clipboard() != "[74, 100, 134, 150]" {
		t.Fatal("missing new OCR position", err, tt.Clipboard())
	}
	oldPosition := start.pixels.Rect
	if !tt.DropFiles(ui.Point{X: 400, Y: 320}, path) {
		t.Fatal("typeset drop failed")
	}
	tt.Frame()
	if len(v.letters) != 2 || v.letters[0].pixels.Rect != oldPosition || v.letters[1].pixels.Rect.Min.X != 33 {
		t.Fatal("loading after OCR drag moved the lettering", a.problem.Peek())
	}
	if err = c.saveCaptions(captionChanges{{0, 1}: v.letters[1].moved(image.Pt(4, 0))}); err != nil {
		t.Fatal("editing a translation after dragging OCR", err)
	}
	a.refresh()
	waitText(t, tt, "1 / 3")
	tt.Frame()
	reopened := a.doc.Peek()
	if reopened == c || reopened.Pages[0].boxes[1].rect.Min.X != 74 || reopened.Pages[0].letters[1].pixels.Rect.Min.X != 37 {
		t.Fatal("reload lost independent OCR and text positions", a.problem.Peek())
	}
}

func TestNativeResizeAndReload(t *testing.T) {
	file, _ := fixture(t)
	a := newApp()
	tt := ui.NewTester(a.view, 1220, 800)
	defer tt.Close()
	tt.DropFiles(ui.Point{X: 390, Y: 310}, file)
	waitText(t, tt, "1 / 3")
	tt.Key(0, ui.Key1)
	canvas, ok := tt.Find("Ảnh gốc")
	if !ok {
		t.Fatal("no canvas")
	}
	corner := ui.Point{X: canvas.X + canvas.W/2 + 110, Y: canvas.Y + canvas.H/2 - 30}
	original, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	tt.ClickAt(corner)
	unchanged, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(original, unchanged) {
		t.Fatal("click changed bbox", err)
	}
	tt.Drag(corner, ui.Point{X: corner.X + 19, Y: corner.Y + 6})
	c, err := readChapter(file)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Pages[0].boxes[0].rect; got != image.Rect(200, 20, 279, 76) {
		t.Fatalf("drag wrote %v, UI %v", got, tt.Texts())
	}
	if err = tt.Click("Sao chép tọa độ"); err != nil || tt.Clipboard() != "[200, 20, 279, 76]" {
		t.Fatal("stale inspector", err, tt.Clipboard())
	}
	if err = tt.Click("Xóa đơn sắc"); err != nil {
		t.Fatal(err)
	}
	if len(a.doc.Peek().Pages[0].edits) != 1 {
		t.Fatal("missing edit", tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "2 / 3")
	tt.Key(0, ui.KeyLeft)
	waitText(t, tt, "1 / 3")
	if err = tt.Click("Hoàn tác"); err != nil || len(a.doc.Peek().Pages[0].edits) != 0 {
		t.Fatal("undo after changing pages", err)
	}
	// Simulate a background OCR job updating the file between two drags.
	other := append(bytes.Clone(unchanged), '\n')
	if err = os.WriteFile(file, other, 0o600); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.Key1)
	tt.Drag(ui.Point{X: corner.X + 19, Y: corner.Y + 6}, corner)
	after, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(after, other) || a.doc.Peek().Pages[0].boxes[0].rect.Max.X != 279 || a.doc.Peek().Units[0].Boxes[0].BBox[2] != 279 {
		t.Fatal("stale edit overwrote JSON or failed rollback", err)
	}
}

func TestCrossPageAndMetadata(t *testing.T) {
	file, _ := fixture(t)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	data = bytes.Replace(data, []byte(`"version":1`), []byte(`"version":1,"ocr_sha256":"unchanged","serial":9007199254740993`), 1)
	data = bytes.ReplaceAll(data, []byte(`"bbox":`), []byte(`"custom":"note","bbox":`))
	if err = os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := readChapter(file)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.updateRegion(c.Pages[0].boxes[0], c.Pages[0].boxes[1].rect); err == nil {
		t.Fatal("duplicate accepted")
	}
	target := image.Rect(29, 0, 93, 375)
	if err = c.updateRegion(c.Pages[1].boxes[0], target); err != nil {
		t.Fatal(err)
	}
	if err = saveChapter(c); err != nil {
		t.Fatal(err)
	}
	got, err := readChapter(file)
	if err != nil || got.Pages[1].boxes[0].rect != target || got.Pages[0].boxes[1].rect != image.Rect(30, 100, 90, 150) {
		t.Fatal("updated wrong page", err)
	}
	saved, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(saved, bytes.Replace(data, []byte("[30,0,90,20]"), []byte("[29,0,93,375]"), 1)) {
		t.Fatal("lost OCR metadata", err)
	}
}

func TestMaskAndPSD(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 80, 60))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(26, 20, 32, 38), image.Black, image.Point{}, draw.Src)
	tight, tightErr := classifyRegion(img, image.Rect(25, 19, 33, 39))
	if tightErr != nil || tight.Kind != regionSimple {
		t.Fatalf("bold lettering surrounded by a uniform border: %v, %+v", tightErr, tight)
	}
	img.SetNRGBA(18, 16, color.NRGBA{R: 245, G: 245, B: 245, A: 255})
	b := image.Rect(16, 14, 50, 48)
	class, err := classifyRegion(img, b)
	if err != nil || class.Kind != regionSimple {
		t.Fatal(class, err)
	}
	mask, err := letterMask(img, b, class)
	if err != nil {
		t.Fatal(err)
	}
	change := maskedPatch("Clean 25", image.White, image.Point{}, mask)
	path := filepath.Join(t.TempDir(), "test.psd")
	if err = writePSD(path, img, change); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, _, err := psd.Decode(bytes.NewReader(raw), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Layer) != 2 || f.Layer[0].Name != "Original" || f.Layer[1].Name != "Clean 25" || f.Layer[1].Rect != b {
		t.Fatalf("wrong layer stack: %v", f.Layer)
	}
	if f.Layer[1].Channel[-1].Data[0] != 0 || img.NRGBAAt(28, 22).R != 0 {
		t.Fatal("opaque patch or modified original")
	}
	doc, err := readStandaloneImage(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = saveChapter(doc); err == nil {
		t.Fatal("overwrote PSD with JSON")
	}
	merged, err := doc.Pages[0].decode(doc.dir)
	if err != nil {
		t.Fatal(err)
	}
	clean := imageNRGBA(merged)
	if clean.NRGBAAt(28, 22).R != 255 || clean.NRGBAAt(18, 16).R != 245 {
		t.Fatal("ink or protected art mismatch")
	}
}

func TestGeminiMaskedRoundTrip(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 340, 300))
	for y := range 300 {
		for x := range 340 {
			g := uint8(30 + ((x+y)%2)*140)
			img.SetNRGBA(x, y, color.NRGBA{R: g, G: g, B: g, A: 255})
		}
	}
	r := region{id: "33", rect: image.Rect(210, 190, 269, 260)}
	class, err := classifyRegion(img, r.rect)
	if err != nil || class.Kind != regionComplex {
		t.Fatal(class, err)
	}
	job, err := prepareCleanup(img, r, class)
	if err != nil {
		t.Fatal(err)
	}
	if job.crop == img.Bounds() || job.crop.Min.X == 0 || job.mask.AlphaAt(220, 210).A == 0 {
		t.Fatal("missing context or misaligned mask")
	}
	var buf bytes.Buffer
	answer := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	draw.Draw(answer, answer.Bounds(), image.White, image.Point{}, draw.Src)
	if err = png.Encode(&buf, answer); err != nil {
		t.Fatal(err)
	}
	change, err := job.result(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	before := img.NRGBAAt(209, 210)
	change.apply(img)
	if img.NRGBAAt(220, 210).R != 255 || img.NRGBAAt(209, 210) != before {
		t.Fatal("wrong patch location")
	}
	if _, err = job.result([]byte("bad png")); err == nil {
		t.Fatal("bad image accepted")
	}
}
