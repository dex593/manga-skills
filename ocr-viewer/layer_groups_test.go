package main

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLayerGroups(t *testing.T) {
	c, _ := editableChapter(t, testLibrary(t))
	p := c.Pages[0]
	p.addLayers([]patch{
		maskedPatchForTest("Clean 1", p.boxes[0].rect),
		maskedPatchForTest("Clean 2.1", p.boxes[1].rect),
		maskedPatchForTest("Brush 3", p.boxes[0].rect),
	})
	p.order = []int{3, 1, -2, 2, -1}
	before := slices.Clone(p.order)
	group := p.layerGroup(1)
	brush := p.layerGroup(3)
	want := []layerEntry{
		{0, 0, 2}, {-1, 0, 4}, {-2, 0, 2},
		{0, group, 2}, {2, group, 3}, {1, group, 1},
		{0, brush, 1}, {3, brush, 0},
	}
	if got := p.stackEntries(p.layerIDs(), false, 0); !slices.Equal(got, want) {
		t.Fatal("grouping changed stack ranks", got)
	}
	if got := p.stackEntries(p.layerIDs(), false, 1<<group); !slices.Equal(got, slices.Delete(want, 4, 6)) {
		t.Fatal("folded group", got)
	}
	for i, row := range p.stackEntries(p.layerIDs(), true, 1<<group) {
		if row.id != before[len(before)-1-i] {
			t.Fatal("flat order", row)
		}
	}
	for i, layer := range p.psdLayers() {
		if layer.name != p.layer(before[i]).name || !slices.Equal(before, p.order) {
			t.Fatal("grouping affected export")
		}
	}
	for i, spec := range layerGroups {
		for _, other := range layerGroups[:i] {
			if spec.tint == other.tint {
				t.Fatal("shared color", spec.kind, other.kind)
			}
		}
	}
	pos := image.Pt(230, 45)
	p.hideTranslations = true
	if got := p.hitLayer(pos, p.layerIDs()); got != (layerHit{1, "1"}) {
		t.Fatal("top paint", got)
	}
	p.edits[0].pixels.SetNRGBA(pos.X, pos.Y, color.NRGBA{})
	if got := p.hitLayer(pos, p.layerIDs()); got.id != 3 {
		t.Fatal("transparent patch hid paint", got)
	}
	p.edits[2].hidden = true
	if got := p.hitLayer(pos, p.layerIDs()); got.id != 1 {
		t.Fatal("OCR patch fallback", got)
	}
}

func TestLayerHoverRevealsOffscreenRow(t *testing.T) {
	c, _ := editableChapter(t, testLibrary(t))
	p := c.Pages[0]
	for i := range 45 {
		x := 12 + i*4
		p.addLayers([]patch{maskedPatchForTest(fmt.Sprintf("Brush %d", i+1), image.Rect(x, 6, x+4, 16))})
	}
	a := newApp()
	a.recoveryRoot = t.TempDir()
	a.doc.Set(c)
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	waitText(t, tt, "1 / 3")
	defer c.discardWorkspace()
	if err := tt.Click("Layer"); err != nil {
		t.Fatal(err)
	}
	v := a.current.Peek()
	r := v.stage.Bounds()
	k := v.cam.Peek().project(p, r.W, r.H, 1)
	pt := ui.Point{X: r.X + k.left + 14*k.k, Y: r.Y + k.top + 10*k.k}
	tt.MoveTo(pt)
	tt.Frame()
	row, ok := tt.Find("Chọn Brush 1")
	list, _ := tt.Find("Thứ tự layer")
	if !ok || row.Y < list.Y || row.Y+row.H > list.Y+list.H || v.activeLayer.Peek() != 0 {
		t.Fatal("hover did not reveal row independently", row, list, v.canvasHit.Peek())
	}
	for _, label := range []string{"Ẩn Brush 1", "Hiện Brush 1"} {
		if err := tt.Click(label); err != nil {
			t.Fatal("lost row on visibility change", err)
		}
	}
	tt.MoveTo(pt)
	tt.PressButton(pt, 1, 1)
	tt.ReleaseButton(pt, 1)
	if err := tt.Click("Phóng tới vùng · Cọ 1"); err != nil || v.cam.Peek().zoom <= 1 {
		t.Fatal("explicit zoom from canvas", err, tt.Texts())
	}
}
