package main

import (
	"image"
	"image/color"
	"image/draw"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPolygonControls(t *testing.T) {
	_, dir := fixture(t)
	a := newApp()
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.drop([]string{filepath.Join(dir, "001.png")})
	waitText(t, tt, "1 / 1")
	v := a.current.Peek()
	tt.Key(0, ui.Key1)
	tt.Key(0, ui.KeyL)
	pt := func(x, y int) ui.Point {
		r := v.stage.Bounds()
		k := v.cam.Peek().project(v.page, r.W, r.H, 1)
		return ui.Point{X: r.X + k.left + (float32(x)+.5)*k.k, Y: r.Y + k.top + (float32(y)+.5)*k.k}
	}
	tt.ClickAt(pt(20, 20))
	tt.HoldModifiers(ui.Shift)
	tt.ClickAt(pt(95, 25))
	tt.HoldModifiers(0)
	if pts := v.polygon.Peek(); len(pts) != 2 || pts[1].Y != 20 {
		t.Fatal("snap", pts)
	}
	tt.ClickAt(pt(100, 90))
	tt.MoveTo(pt(85, 105))
	tt.Key(0, ui.KeyDelete)
	if len(v.polygon.Peek()) != 2 {
		t.Fatal("delete last point")
	}
	tt.ClickAt(pt(95, 90))
	tt.ClickAt(pt(21, 22))
	old := v.mask.Peek()
	if old == nil || old.AlphaAt(72, 40).A == 0 || v.polygonOpen() {
		t.Fatal("close at start", tt.Texts())
	}
	tt.ClickAt(pt(120, 40))
	tt.Key(0, ui.KeyEscape)
	if v.mask.Peek() != old || v.polygonOpen() {
		t.Fatal("cancel replaced previous selection")
	}
	tt.HoldModifiers(ui.Shift)
	tt.ClickAt(pt(120, 40))
	tt.HoldModifiers(0)
	tt.ClickAt(pt(185, 40))
	tt.ClickAt(pt(120, 90))
	tt.Key(0, ui.KeyEnter)
	if v.mask.Peek().AlphaAt(132, 56).A == 0 || v.mask.Peek().AlphaAt(72, 40).A == 0 {
		t.Fatal("union")
	}
	tt.HoldModifiers(ui.Shift | ui.Alt)
	tt.ClickAt(pt(112, 20))
	tt.HoldModifiers(0)
	tt.ClickAt(pt(195, 20))
	tt.ClickAt(pt(195, 110))
	tt.ClickAt(pt(112, 110))
	tt.Key(0, ui.KeyEnter)
	if v.mask.Peek() == nil || v.mask.Peek().AlphaAt(132, 56).A == 0 || v.mask.Peek().AlphaAt(72, 40).A != 0 {
		t.Fatal("intersection")
	}
	if err := tt.Click("Bỏ chọn · Ctrl+D"); err != nil || v.mask.Peek() != nil {
		t.Fatal("deselect", err)
	}
	tt.ClickAt(pt(20, 20))
	tt.ClickAt(pt(90, 20))
	tt.ClickAt(pt(90, 90))
	tt.PressButton(pt(90, 90), 0, 2)
	tt.ReleaseButton(pt(90, 90), 0)
	if v.polygonOpen() || v.mask.Peek() == nil {
		t.Fatal("double click")
	}
	tt.Key(ui.Cmd, ui.KeyD)
	tt.ClickAt(pt(20, 20))
	tt.ClickAt(pt(90, 20))
	tt.HoldModifiers(ui.Cmd)
	tt.ClickAt(pt(90, 90))
	tt.HoldModifiers(0)
	if v.polygonOpen() || v.mask.Peek() == nil {
		t.Fatal("ctrl click")
	}
	tt.PressButton(pt(70, 40), 1, 1)
	tt.ReleaseButton(pt(70, 40), 1)
	if err := tt.Click("Bỏ chọn"); err != nil || v.mask.Peek() != nil {
		t.Fatal("canvas menu", err, tt.Texts())
	}
	tt.ClickAt(pt(20, 30))
	tt.PressButton(pt(25, 32), 1, 1)
	tt.ReleaseButton(pt(25, 32), 1)
	if err := tt.Click("Lùi một điểm"); err != nil || v.polygonOpen() {
		t.Fatal("polygon menu", err, tt.Texts())
	}
	tt.ClickAt(pt(20, 30))
	tt.Key(0, ui.KeyV)
	if v.polygonOpen() || v.tool.Peek() != moveTool {
		t.Fatal("left unfinished polygon")
	}
}

func TestDeleteAndLocateLayer(t *testing.T) {
	c, _ := editableChapter(t, testLibrary(t))
	p := c.Pages[0]
	p.addLayers([]patch{maskedPatchForTest("Clean 1", p.boxes[0].rect), maskedPatchForTest("Clean 2.1", p.boxes[1].rect)})
	p.edits[1].name = "Clean " + p.boxes[1].id
	p.addLayers([]patch{maskedPatchForTest("Brush 3", image.Rect(9, 15, 24, 28))})
	p.order = []int{3, 1, -2, 2, -1}
	a := newApp()
	a.recoveryRoot = t.TempDir()
	a.doc.Set(c)
	tt := ui.NewTester(a.view, 1200, 800)
	defer tt.Close()
	waitText(t, tt, "1 / 3")
	defer c.discardWorkspace()
	v := a.current.Peek()
	checkClick := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
	checkClick("Layer")
	if err := tt.Hover("Chọn Clean 1"); err != nil || v.hoverLayer != 1 || v.layerPreview == nil {
		t.Fatal("preview", err, v.hoverLayer)
	}
	before := v.cam.Peek()
	checkClick("Chọn Clean 1")
	if v.activeLayer.Peek() != 1 || v.selected.Peek() != 0 || v.cam.Peek() != before {
		t.Fatal("selecting a layer moved the view or lost its region")
	}
	r := v.stage.Bounds()
	k := before.project(p, r.W, r.H, 1)
	pt := ui.Point{X: r.X + k.left + 15*k.k, Y: r.Y + k.top + 20*k.k}
	tt.MoveTo(pt)
	if v.canvasHit.Peek().id != 3 || v.activeLayer.Peek() != 1 || v.cam.Peek() != before {
		t.Fatal("brush hover changed selection or camera", v.canvasHit.Peek())
	}
	checkClick("Nhóm Cọ")
	if _, ok := tt.Find("Chọn Brush 3"); ok || v.canvasHit.Peek().id != 0 {
		t.Fatal("fold or pointer exit")
	}
	tt.MoveTo(pt)
	if !slices.Contains(tt.Texts(), "Cọ 3") {
		t.Fatal("collapsed group lost hit", tt.Texts())
	}
	checkClick("Thứ tự")
	if _, ok := tt.Find("Chọn Brush 3"); !ok {
		t.Fatal("flat stack must ignore collapsed folders")
	}
	checkClick("Theo loại")
	checkClick("Nhóm Cọ")
	checkClick("Chọn Clean 1")
	tt.Key(0, ui.KeyDelete)
	if len(p.edits) != 2 || !slices.Equal(p.undoSteps, []int{0, 1}) || p.edits[1].name != "Brush 2" || !slices.Equal(p.order, []int{2, -2, 1, -1}) {
		t.Fatal("delete", p.order, p.undoSteps)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if len(p.edits) != 3 || !slices.Equal(p.undoSteps, []int{0, 2}) || p.edits[2].name != "Brush 3" {
		t.Fatal("restore")
	}
	rect, ok := tt.Find("Chọn Brush 3")
	if !ok {
		t.Fatal("brush row")
	}
	tt.PressButton(rect.Center(), 1, 1)
	tt.ReleaseButton(rect.Center(), 1)
	checkClick("Ẩn layer")
	if !p.edits[2].hidden {
		t.Fatal("context menu target")
	}
	tt.MoveTo(pt)
	if v.canvasHit.Peek().id != 0 {
		t.Fatal("hidden brush still hit", v.canvasHit.Peek())
	}
	checkClick("Chọn " + p.letters[0].name)
	checkClick("Xóa layer")
	if !p.letters[0].removed || p.showsCaption(0) || slices.Contains(p.layerIDs(), -1) || len(p.psdLayers()) != 4 {
		t.Fatal("deleted caption in stack")
	}
	project := filepath.Join(t.TempDir(), "delete.afang")
	if err := c.writeProject(t.Context(), project, v.snapshot(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	doc, err := readProject(project, t.TempDir())
	if err != nil || doc.Pages[0].hasLayer(-1) {
		t.Fatal("project lost deletion", err)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if !p.hasLayer(-1) || len(p.psdLayers()) != 5 {
		t.Fatal("restore caption")
	}
}

func maskedPatchForTest(name string, r image.Rectangle) patch {
	p := image.NewNRGBA(r)
	draw.Draw(p, r, image.White, image.Point{}, draw.Src)
	return patch{name: name, pixels: p}
}

func TestQuickCleanLassoFence(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 140, 140))
	for y := range 140 {
		for x := range 140 {
			c := byte((x + y) % 2 * 255)
			src.SetNRGBA(x, y, color.NRGBA{c, c, c, 255})
		}
	}
	area, err := regionMask([]image.Point{{70, 5}, {131, 70}, {70, 129}, {5, 70}}, true)
	if err != nil {
		t.Fatal(err)
	}
	draw.DrawMask(src, area.Rect, image.White, image.Point{}, area, area.Rect.Min, draw.Src)
	draw.Draw(src, image.Rect(54, 42, 65, 92), image.Black, image.Point{}, draw.Src)
	draw.Draw(src, image.Rect(74, 50, 83, 82), image.Black, image.Point{}, draw.Src)
	draw.Draw(src, image.Rect(0, 68, 35, 70), image.Black, image.Point{}, draw.Src)
	paint := selectionPaint(src, area)
	if paint == nil || paint.NRGBAAt(60, 70).R != 255 || paint.NRGBAAt(79, 61).R != 255 || paint.NRGBAAt(30, 69).A != 0 {
		t.Fatal("text or outline")
	}
	for y := range 140 {
		for x := range 140 {
			if area.AlphaAt(x, y).A == 0 && paint.NRGBAAt(x, y).A != 0 {
				t.Fatal("crossed lasso")
			}
		}
	}
}
