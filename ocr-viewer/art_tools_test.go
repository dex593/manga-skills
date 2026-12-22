package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/oov/psd"
)

func TestBubbleAndWand(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 110, 97))
	draw.Draw(img, img.Rect, image.White, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(10, 10, 97, 85), image.Black, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(12, 12, 95, 83), image.White, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(34, 22, 47, 64), image.Black, image.Point{}, draw.Src)
	img.SetNRGBA(17, 16, color.NRGBA{R: 251, G: 255, B: 255, A: 255})
	bg, err := wandMask(img, image.Pt(20, 20), 4)
	if err != nil || bg.Rect != image.Rect(12, 12, 95, 83) || bg.AlphaAt(17, 16).A != 255 || bg.AlphaAt(38, 32).A != 0 {
		t.Fatal("wand", err)
	}
	ink, core, err := bubbleInk(bg, img.Rect)
	if err != nil || ink.AlphaAt(38, 32).A == 0 || ink.AlphaAt(10, 12).A != 0 || ink.AlphaAt(17, 16).A != 0 {
		t.Fatal("bubble", err)
	}
	if core.AlphaAt(17, 16).A != 255 || core.AlphaAt(12, 42).A != 0 || core.AlphaAt(38, 32).A != 0 {
		t.Fatal("background mask overlaps ink or outline")
	}
	open, err := wandMask(img, image.Pt(0, 0), 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = bubbleInk(open, img.Rect); err == nil {
		t.Fatal("painted open background")
	}
}

func TestQuickCleanPaper(t *testing.T) {
	white := color.NRGBA{255, 255, 255, 255}
	for _, bg := range []color.NRGBA{white, {0, 0, 0, 255}, {244, 226, 236, 255}} {
		src := image.NewNRGBA(image.Rect(0, 0, 96, 82))
		r := image.Rect(8, 7, 85, 76)
		draw.Draw(src, r, image.NewUniform(bg), image.Point{}, draw.Src)
		// One halo touches the outline. The others sit on either side of the old text.
		speck := bg
		speck.R ^= 24
		for _, pt := range []image.Point{{8, 35}, {37, 24}, {54, 30}} {
			src.SetNRGBA(pt.X, pt.Y, speck)
		}
		seed := image.Pt(37, 24)
		flood, err := wandMask(src, seed, 24)
		if err != nil {
			t.Fatal(err)
		}
		_, core, err := bubbleInk(flood, src.Rect)
		if err != nil {
			t.Fatal(err)
		}
		paint := image.NewNRGBA(r)
		fill, flat := cleanPaper(src, paint, core)
		if !flat || fill != bg || paint.NRGBAAt(37, 24) != bg || paint.NRGBAAt(54, 30) != bg || paint.NRGBAAt(8, 35).A != 0 {
			t.Fatal("wrong paper color or damaged edge", bg, fill)
		}
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				c := byte(200 + (x-r.Min.X)/4)
				src.SetNRGBA(x, y, color.NRGBA{c, c, c, 255})
			}
		}
		if _, flat = cleanPaper(src, image.NewNRGBA(r), core); flat {
			t.Fatal("flattened gradient")
		}
	}
}

func TestCanvasCursors(t *testing.T) {
	file, dir := fixture(t)
	a := newApp()
	tt := ui.NewTester(a.view, 1100, 760)
	defer tt.Close()
	a.loadDocument(file, dir, 0, "")
	waitText(t, tt, "1 / 3")
	v := a.current.Peek()
	tt.Key(0, ui.Key1)
	r := v.stage.Bounds()
	tr := v.cam.Peek().project(v.page, r.W, r.H, 1)
	point := func(x, y int) ui.Point {
		return ui.Point{X: r.X + tr.left + float32(x), Y: r.Y + tr.top + float32(y)}
	}
	check := func(want s.CursorShape) {
		t.Helper()
		if got := tt.Cursor(); got != want {
			t.Fatalf("%s at %v: cursor %v, want %v", artTools[v.tool.Peek()].name, v.hoverPoint, got, want)
		}
	}
	blank := point(120, 85)
	tt.MoveTo(blank)
	check(s.CursorGrab)
	tt.PressButton(blank, 0, 1)
	check(s.CursorGrabbing)
	tt.ReleaseButton(blank, 0)
	tt.MoveTo(point(230, 45))
	check(s.CursorMove)
	tt.MoveTo(point(200, 20))
	check(s.CursorResizeNWSE)
	tt.PressButton(point(200, 20), 0, 1)
	tt.MoveTo(blank)
	check(s.CursorResizeNWSE)
	tt.ReleaseButton(point(200, 20), 0)
	tt.MoveTo(blank)
	tt.Key(0, ui.KeyT)
	check(s.CursorText)
	tt.HoldModifiers(ui.Ctrl)
	check(s.CursorNone)
	tt.HoldModifiers(0)
	check(s.CursorText)

	// The native pointer is hidden only while a visible, distinct tool
	// takes its place, including when the pointer itself hasn't moved.
	seen := make(map[string]bool)
	for _, key := range []ui.Key{ui.KeyM, ui.KeyL, ui.KeyW, ui.KeyJ, ui.KeyB, ui.KeyE, ui.KeyS} {
		tt.Key(0, key)
		check(s.CursorNone)
		shot := tt.Image()
		var pixels []byte
		x, y := int(blank.X), int(blank.Y)
		for row := y - 10; row < y+40; row++ {
			for col := x - 10; col < x+40; col++ {
				pixels = append(pixels, shot.RGBAAt(col, row).R)
			}
		}
		if seen[string(pixels)] || bytes.Count(pixels, []byte{255}) == len(pixels) {
			t.Fatal("missing or duplicate tool cursor", key)
		}
		seen[string(pixels)] = true
	}
	tt.HoldModifiers(ui.Alt)
	tt.ClickAt(point(230, 45))
	tt.HoldModifiers(0)
	tt.PressButton(blank, 0, 1)
	tt.MoveTo(point(135, 88))
	if v.stroke == nil || v.hoverPoint.Add(v.stroke.offset) != image.Pt(245, 48) {
		t.Fatal("clone source did not follow the stroke", v.hoverPoint)
	}
	tt.ReleaseButton(point(135, 88), 0)
	tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + 2})
	check(s.CursorDefault)
}

func TestEraserSoftEdge(t *testing.T) {
	r := image.Rect(10, 15, 13, 16)
	dst := image.NewNRGBA(r)
	ink := color.NRGBA{R: 54, G: 128, B: 225, A: 180}
	draw.Draw(dst, r, image.NewUniform(ink), image.Point{}, draw.Src)
	b := brushStroke{erase: dst, pixels: image.NewNRGBA(r), dirty: r}
	b.pixels.SetNRGBA(11, 15, color.NRGBA{A: 128})
	b.pixels.SetNRGBA(12, 15, color.NRGBA{A: 255})
	b.apply(dst)
	half := ink
	half.A = 90
	if dst.NRGBAAt(10, 15) != ink || dst.NRGBAAt(11, 15) != half || dst.NRGBAAt(12, 15) != (color.NRGBA{}) {
		t.Fatal("eraser changed color or left a fringe", dst.Pix)
	}
}

func TestSharedPaintAndEraser(t *testing.T) {
	_, dir := fixture(t)
	a := newApp()
	a.recoveryRoot = t.TempDir()
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.drop([]string{filepath.Join(dir, "001.png")})
	waitText(t, tt, "1 / 1")
	c, v := a.doc.Peek(), a.current.Peek()
	defer c.discardWorkspace()
	tt.Key(0, ui.Key1)
	pt := func(x, y int) ui.Point {
		r := v.stage.Bounds()
		tr := v.cam.Peek().project(v.page, r.W, r.H, 1)
		return ui.Point{X: r.X + tr.left + (float32(x)+.5)*tr.k, Y: r.Y + tr.top + (float32(y)+.5)*tr.k}
	}
	tt.Key(0, ui.KeyE)
	tt.ClickAt(pt(230, 45))
	if len(v.edits) != 0 || v.pic.img.NRGBAAt(230, 45).R != 0 {
		t.Fatal("eraser changed the original")
	}
	tt.Key(0, ui.KeyS)
	tt.HoldModifiers(ui.Alt)
	tt.ClickAt(pt(230, 45))
	tt.HoldModifiers(0)
	tt.ClickAt(pt(80, 60))
	if len(v.edits) != 1 || v.edits[0].name != "Paint 1" || v.pic.img.NRGBAAt(80, 60).R != 0 {
		t.Fatal("clone did not start paint layer")
	}
	first := v.edits[0].pixels
	frames := a.frames.Peek()
	tt.Key(0, ui.KeyB)
	if v.tool.Peek() != brushTool || a.frames.Peek() != frames {
		t.Fatal("B did not exclusively select Brush")
	}
	a.brushColor.Set(s.RGB(210, 50, 25))
	tt.Drag(pt(119, 60), pt(160, 60))
	tt.ClickAt(pt(80, 60))
	if len(v.edits) != 1 || len(v.layerHistory) != 2 || v.pic.img.NRGBAAt(80, 60).R != 210 {
		t.Fatal("brush strokes should share the clone layer")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.pic.img.NRGBAAt(80, 60).R != 0 || v.pic.img.NRGBAAt(150, 60).R != 210 {
		t.Fatal("undo did not restore just one stroke")
	}
	tt.Key(0, ui.KeyM)
	tt.Drag(pt(120, 40), pt(139, 80))
	tt.Key(0, ui.KeyE)
	tt.Key(0, ui.KeyBracketLeft)
	if v.diameter.Peek() != 22 {
		t.Fatal("eraser size shortcut")
	}
	tt.PressButton(pt(135, 60), 0, 1)
	if v.strokePreview == nil || v.pic.img.NRGBAAt(135, 60).R != 210 {
		t.Fatal("eraser must preview without committing")
	}
	tt.Key(0, ui.KeyEscape)
	tt.ReleaseButton(pt(135, 60), 0)
	if v.stroke != nil || len(v.layerHistory) != 1 || v.pic.img.NRGBAAt(135, 60).R != 210 {
		t.Fatal("escape should cancel eraser")
	}
	tt.Drag(pt(130, 60), pt(150, 60))
	if len(v.edits) != 1 || v.edits[0].pixels.NRGBAAt(135, 60).A != 0 || v.pic.img.NRGBAAt(135, 60).R != 255 || v.pic.img.NRGBAAt(140, 60).R != 210 {
		t.Fatal("eraser ignored selection or left opaque ink")
	}
	tt.ClickAt(pt(230, 45))
	if len(v.layerHistory) != 2 {
		t.Fatal("empty eraser stroke added history")
	}
	project := filepath.Join(t.TempDir(), "paint.afang")
	if err := c.writeProject(t.Context(), project, v.snapshot(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	saved, err := readProject(project, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	recovered, err := readJournal(c.workDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range []*chapter{saved, recovered} {
		p := doc.Pages[0]
		if len(p.edits) != 1 || p.paintLayer() != 1 || !bytes.Equal(p.edits[0].pixels.Pix, v.edits[0].pixels.Pix) || doc.resume.Tool != int(eraserTool) {
			t.Fatal("lost shared paint or eraser on reopen")
		}
	}
	if blobs, err := filepath.Glob(filepath.Join(c.workDir, "layer-*")); err != nil || len(blobs) != 1 {
		t.Fatal("old paint snapshots accumulated", blobs, err)
	}
	tt.Key(ui.Cmd, ui.KeyD)
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.pic.img.NRGBAAt(135, 60).R != 210 {
		t.Fatal("undo eraser")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.edits[0].pixels.Rect != first.Rect || !bytes.Equal(v.edits[0].pixels.Pix, first.Pix) {
		t.Fatal("undo expanded bounds")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if len(v.edits) != 0 || v.canUndo() {
		t.Fatal("undo first clone")
	}
	// An explicitly selected raster layer wins over Paint, even after reordering.
	r := image.Rect(40, 48, 110, 78)
	fill := image.NewNRGBA(r)
	draw.Draw(fill, r, image.Black, image.Point{}, draw.Src)
	v.addManual("Fill", fill, nil)
	tt.Frame()
	tt.Key(0, ui.KeyB)
	tt.ClickAt(pt(80, 60))
	v.moveLayer(2, -1)
	v.selectLayer(1)
	tt.Key(0, ui.KeyE)
	tt.ClickAt(pt(80, 60))
	if len(v.edits) != 2 || v.edits[0].pixels.NRGBAAt(80, 60).A != 0 || v.pic.img.NRGBAAt(80, 60).R != 210 || v.activeLayer.Peek() != 1 {
		t.Fatal("eraser did not reveal paint below selected fill")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.pic.img.NRGBAAt(80, 60).R != 0 {
		t.Fatal("undo eraser on reordered fill")
	}
	v.toggleLayer(0)
	v.toggleLayer(1)
	tt.Frame()
	tt.ClickAt(pt(80, 60))
	tt.Key(0, ui.KeyB)
	tt.ClickAt(pt(80, 60))
	if len(v.edits) != 2 || len(v.layerHistory) != 1 || v.edits[0].pixels.NRGBAAt(80, 60).A != 255 || !v.edits[1].hidden {
		t.Fatal("modified hidden layers")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatal(u)
	}
}

func TestManualWorkspace(t *testing.T) {
	_, dir := fixture(t)
	src := filepath.Join(dir, "001.png")
	before, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	a := newApp()
	a.recoveryRoot = t.TempDir()
	a.fonts.Set(testLibrary(t))
	tt := ui.NewTester(a.view, 1100, 760)
	defer tt.Close()
	a.drop([]string{src})
	waitText(t, tt, "1 / 1")
	c, v := a.doc.Peek(), a.current.Peek()
	defer c.discardWorkspace()
	pt := func(x, y int) ui.Point {
		r := v.stage.Bounds()
		k := v.cam.Peek().project(v.page, r.W, r.H, 1)
		return ui.Point{X: r.X + k.left + (float32(x)+.5)*k.k, Y: r.Y + k.top + (float32(y)+.5)*k.k}
	}
	click := func(label string) {
		t.Helper()
		if clickErr := tt.Click(label); clickErr != nil {
			t.Fatal(clickErr, tt.Texts())
		}
	}
	tt.Key(0, ui.Key1)
	tt.Key(0, ui.KeyL)
	tt.PressButton(pt(20, 20), 0, 1)
	tt.MoveTo(pt(120, 20))
	tt.MoveTo(pt(20, 90))
	tt.ReleaseButton(pt(20, 20), 0)
	mask := v.mask.Peek()
	if mask == nil || mask.AlphaAt(34, 42).A == 0 || mask.AlphaAt(100, 80).A != 0 {
		t.Fatal("lasso", a.problem.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyM)
	tt.HoldModifiers(ui.Shift)
	tt.PressButton(pt(95, 74), 0, 1)
	tt.ReleaseButton(pt(113, 87), 0)
	if v.mask.Peek().AlphaAt(100, 80).A != 255 {
		t.Fatal("add to selection")
	}
	tt.HoldModifiers(ui.Alt)
	tt.PressButton(pt(94, 73), 0, 1)
	tt.ReleaseButton(pt(116, 88), 0)
	tt.HoldModifiers(0)
	mask = v.mask.Peek()
	if mask == nil || mask.AlphaAt(100, 80).A != 0 || mask.AlphaAt(34, 42).A == 0 {
		t.Fatal("subtract from selection")
	}
	// Older projects may still contain saved selections.
	v.addManual("Selection", image.NewNRGBA(mask.Rect), mask)
	tt.Frame()
	a.brushColor.Set(s.RGB(200, 20, 30))
	tt.Key(0, ui.KeyB)
	tt.Drag(pt(15, 42), pt(145, 42))
	if len(v.edits) != 2 || v.pic.img.NRGBAAt(34, 42).R != 200 || v.pic.img.NRGBAAt(110, 42).R != 255 {
		t.Fatal("masked stroke", len(v.edits), tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyD)
	tt.Key(0, ui.KeyS)
	tt.HoldModifiers(ui.Alt)
	tt.ClickAt(pt(34, 42))
	tt.HoldModifiers(0)
	tt.Drag(pt(150, 120), pt(174, 120))
	if len(v.edits) != 2 || v.edits[1].name != "Paint 2" || v.pic.img.NRGBAAt(155, 120).R != 200 {
		t.Fatal("clone", len(v.edits), tt.Texts())
	}
	tt.Key(0, ui.KeyW)
	tt.ClickAt(pt(230, 45))
	if m := v.mask.Peek(); m == nil || m.Rect != image.Rect(202, 22, 258, 68) {
		t.Fatal("wand", a.problem.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyD)
	tt.Key(0, ui.KeyJ)
	tt.Drag(pt(200, 20), pt(259, 69))
	if len(v.edits) != 3 || v.pic.img.NRGBAAt(230, 45).R != 255 {
		t.Fatal("clean", len(v.edits), a.problem.Peek())
	}
	tt.Key(0, ui.KeyT)
	tt.Drag(pt(80, 40), pt(265, 155))
	waitText(t, tt, "Chữ tự do")
	tt.Type("Hello!")
	waitForFit(t, tt)
	click("Áp dụng")
	if len(v.edits) != 4 || v.edits[3].text == nil || v.edits[3].text.Text != "Hello!" || a.problem.Peek() != "" {
		t.Fatal("free text", tt.Texts())
	}
	tt.Key(0, ui.KeyE)
	for _, id := range []int{1, 4} {
		v.activeLayer.Set(id)
		if target, _ := v.eraserTarget(); target != 0 {
			t.Fatal("eraser accepted text or selection", id)
		}
	}
	tt.Key(0, ui.KeyV)
	tt.Key(0, ui.KeyF2)
	waitText(t, tt, "Chữ tự do")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("New words")
	waitForFit(t, tt)
	click("Áp dụng")
	if v.edits[3].text.Text != "New words" {
		t.Fatal("edit free text", tt.Texts())
	}
	old := v.edits[3].pixels.Rect
	from := old.Min.Add(old.Size().Div(2))
	tt.Drag(pt(from.X, from.Y), pt(from.X+8, from.Y+4))
	if v.edits[3].pixels.Rect != old.Add(image.Pt(8, 4)) {
		t.Fatal("move text", v.edits[3].pixels.Rect, old, tt.Texts())
	}
	click("Đưa xuống Text 4")
	if !slices.Equal(v.order, []int{1, 2, 4, 3}) {
		t.Fatal("stack", v.order)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if !slices.Equal(v.layerIDs(), []int{1, 2, 3, 4}) {
		t.Fatal("undo reorder", v.order)
	}
	click("Đưa xuống Text 4")
	beforeSearch := v.cam.Peek()
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("new words")
	waitText(t, tt, "1 kết quả")
	tt.Key(0, ui.KeyEnter)
	if v.activeLayer.Peek() != 4 || v.cam.Peek() != beforeSearch {
		t.Fatal("free text search changed the view", beforeSearch, v.cam.Peek())
	}
	project := filepath.Join(t.TempDir(), "draw.afang")
	if err = c.writeProject(t.Context(), project, v.snapshot(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	reopened, err := readProject(project, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	recovered, err := readJournal(c.workDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range []*chapter{reopened, recovered} {
		p := doc.Pages[0]
		if !slices.Equal(p.order, v.order) || !bytes.Equal(p.edits[0].remaining.Pix, mask.Pix) || p.edits[3].text.Text != "New words" || !bytes.Equal(p.edits[3].pixels.Pix, v.edits[3].pixels.Pix) {
			t.Fatal("lost manual changes")
		}
	}
	v.markExported(outputPSD)
	if !v.unsaved {
		t.Fatal("PSD export discarded mask warning")
	}
	raw, err := encodePSD(v.pic.original, v.psdLayers())
	if err != nil {
		t.Fatal(err)
	}
	doc, _, err := psd.Decode(bytes.NewReader(raw), nil)
	if err != nil || len(doc.Layer) != 4 || doc.Layer[1].Name != "Paint 2" || doc.Layer[2].Name != "Text 4" || !bytes.Contains(raw, []byte("TySh")) {
		t.Fatal("PSD order or type metadata", err)
	}
	v.activeLayer.Set(2)
	tt.Frame()
	tt.Key(0, ui.KeyDelete)
	if err = c.writeProject(t.Context(), project, v.snapshot(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	renumbered, readErr := readProject(project, t.TempDir())
	if readErr != nil || renumbered.Pages[0].edits[2].text.ID != "0003-01" {
		t.Fatal("text after deletion", readErr)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.edits[3].text.ID != "0004-01" || !slices.Equal(v.order, []int{1, 2, 4, 3}) {
		t.Fatal("restoring manual layers")
	}
	if after, e := os.ReadFile(src); e != nil || !bytes.Equal(before, after) {
		t.Fatal("original changed", e)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatal(u)
	}
}

func TestMixedLayerOrder(t *testing.T) {
	c, _ := editableChapter(t, testLibrary(t))
	p := c.Pages[0]
	r := p.letters[0].pixels.Rect
	fill := image.NewNRGBA(r)
	draw.Draw(fill, r, image.White, image.Point{}, draw.Src)
	p.addLayers([]patch{{name: "Fill 1", pixels: fill}})
	src, err := p.decode(c.dir)
	if err != nil {
		t.Fatal(err)
	}
	flat := image.NewNRGBA(src.Bounds())
	at := r.Min.Add(image.Pt(6, 6))
	p.render(flat, src, flat.Rect, 0, true)
	if flat.NRGBAAt(at.X, at.Y).R != 0 || p.composite(src).NRGBAAt(at.X, at.Y).R != 255 {
		t.Fatal("text included in cleanup source")
	}
	p.order = []int{-1, 1, -2}
	p.render(flat, src, flat.Rect, 0, true)
	layers := p.psdLayers()
	if flat.NRGBAAt(at.X, at.Y).R != 255 || layers[1].name != "Fill 1" || layers[0].text == nil {
		t.Fatal("stack ignored")
	}
	p.edits[0].hidden = true
	p.render(flat, src, flat.Rect, 0, true)
	if flat.NRGBAAt(at.X, at.Y).R != 0 {
		t.Fatal("hidden fill still covers text")
	}
	a := newApp()
	a.doc.Set(c)
	v := newSheet(a, p, &picture{})
	file := filepath.Join(t.TempDir(), "layers.afang")
	if err = c.writeProject(t.Context(), file, v.snapshot(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	doc, err := readProject(file, t.TempDir())
	if err != nil || !slices.Equal(doc.Pages[0].order, p.order) {
		t.Fatal("project order", err)
	}
	p.order = []int{-1, -1, 1}
	if err = c.writeProject(t.Context(), file, v.snapshot(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	if _, err = readProject(file, t.TempDir()); err == nil {
		t.Fatal("duplicated layer in project accepted")
	}
}

func TestCleanAfterTypingAndNudge(t *testing.T) {
	_, dir := fixture(t)
	a := newApp()
	a.recoveryRoot = t.TempDir()
	a.fonts.Set(testLibrary(t))
	tt := ui.NewTester(a.view, 1160, 760)
	defer tt.Close()
	a.loadImage(filepath.Join(dir, "001.png"))
	waitText(t, tt, "1 / 1")
	v := a.current.Peek()
	defer a.doc.Peek().discardWorkspace()
	tt.Key(0, ui.Key1)
	stage := v.stage.Bounds()
	tr := v.cam.Peek().project(v.page, stage.W, stage.H, 1)
	pt := func(x, y int) ui.Point {
		return ui.Point{X: stage.X + tr.left + float32(x) + .5, Y: stage.Y + tr.top + float32(y) + .5}
	}
	tt.Key(0, ui.KeyT)
	tt.Drag(pt(180, 10), pt(279, 79))
	tt.Type("Hi")
	tt.Key(ui.Cmd, ui.KeyEnter)
	waitText(t, tt, "Chọn Text 1")
	before := v.textFrame()
	tt.Key(0, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyDown)
	if v.textFrame() != before.Add(image.Pt(1, 10)) {
		t.Fatal("arrow keys did not move the frame", v.textFrame(), before)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.textFrame() != before.Add(image.Pt(1, 0)) {
		t.Fatal("undo nudge", v.textFrame())
	}
	tt.Key(0, ui.KeyJ)
	tt.Drag(pt(200, 20), pt(259, 69))
	if !slices.Equal(v.layerIDs(), []int{2, 1}) || v.pic.img.NRGBAAt(230, 45).R != 255 {
		t.Fatal("cleaning covered lettering or missed original ink", v.layerIDs(), a.problem.Peek())
	}
	r := v.edits[1].pixels.Rect
	flat, want := image.NewNRGBA(r), image.NewNRGBA(r)
	v.render(flat, v.pic.original, r, 0, true)
	draw.Draw(want, r, image.White, image.Point{}, draw.Src)
	draw.Draw(want, r, v.edits[0].pixels, r.Min, draw.Over)
	if !bytes.Equal(flat.Pix, want.Pix) || bytes.Equal(flat.Pix, v.edits[1].pixels.Pix) || v.psdLayers()[1].text == nil {
		t.Fatal("cleaning damaged editable text")
	}
	tt.Key(ui.Shift, ui.KeyLeft)
	if v.edits[1].pixels.Rect != r.Add(image.Pt(-10, 0)) || v.pic.img.NRGBAAt(255, 45).R != 0 {
		t.Fatal("moving an art layer left stale pixels", v.edits[1].pixels.Rect)
	}
	project := filepath.Join(t.TempDir(), "nudge.afang")
	if err := a.doc.Peek().writeProject(t.Context(), project, v.snapshot(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	doc, err := readProject(project, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := doc.Pages[0]
	if !slices.Equal(p.layerIDs(), []int{2, 1}) || !slices.Equal(p.edits[0].text.Offset, []int{1, 0}) || p.edits[1].pixels.Rect != v.edits[1].pixels.Rect {
		t.Fatal("moved layers changed on reopen")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.pic.img.NRGBAAt(255, 45).R != 255 || v.edits[1].pixels.Rect != r {
		t.Fatal("art nudge undo")
	}
	v.moveLayer(1, -1)
	v.addManual("Redraw", image.NewNRGBA(r), nil)
	if !slices.Equal(v.layerIDs(), []int{3, 1, 2}) {
		t.Fatal("lost explicit stacking order", v.layerIDs())
	}
}

func TestNudgeImportedCaption(t *testing.T) {
	c, file := editableChapter(t, testLibrary(t))
	a := newApp()
	a.doc.Set(c)
	tt := ui.NewTester(a.view, 1150, 760)
	defer tt.Close()
	waitText(t, tt, "1 / 3")
	v := a.current.Peek()
	v.selectLayer(-1)
	before := v.letters[0].pixels.Rect
	tt.Key(0, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyDown)
	want := before.Add(image.Pt(-1, 10))
	layers, err := c.readTypeset(file)
	if err != nil || v.letters[0].pixels.Rect != want || layers[0][0].pixels.Rect != want {
		t.Fatal("imported caption movement", err, v.letters[0].pixels.Rect, want, a.problem.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyDown)
	if v.activeLayer.Peek() != 0 || v.selected.Peek() != 1 {
		t.Fatal("region navigation after Esc")
	}
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "2 / 3")
}
