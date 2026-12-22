package main

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/oov/psd"
)

func TestListLayers(t *testing.T) {
	file, dir := fixture(t)
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	a := newApp()
	tt := ui.NewTester(a.view, 1220, 800)
	defer tt.Close()
	a.loadDocument(file, dir, 0, "")
	waitText(t, tt, "1 / 3")
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e, tt.Texts())
		}
	}
	click(batchLabel)
	waitText(t, tt, batchLabel)
	pages := a.doc.Peek().Pages
	for i, want := range []int{2, 1, 0} {
		p := pages[i]
		if len(p.edits) != want || len(p.undoSteps) != min(want, 1) || p.unsaved != (want > 0) {
			t.Fatalf("page %d got %d layers, %v", i+1, len(p.edits), tt.Texts())
		}
		if _, e := p.data(dir); e != nil {
			t.Fatal("source image changed", e)
		}
	}
	v := a.current.Peek()
	if v.pic.img.NRGBAAt(211, 40).R != 255 || !tt.HasText("2 vùng · 2 layer") {
		t.Fatal("missing updated preview", tt.Texts())
	}
	click("Thu gọn layer vùng 1")
	if _, ok := tt.Find("Ẩn layer 1 vùng 1"); ok {
		t.Fatal("layer still shown in collapsed tree")
	}
	click("Mở layer vùng 1")
	click("Ẩn layer 1 vùng 1")
	if !v.edits[0].hidden || v.pic.img.NRGBAAt(211, 40).R != 0 || v.pic.img.NRGBAAt(55, 130).R != 255 {
		t.Fatal("visibility changed wrong region")
	}
	click(batchLabel)
	waitText(t, tt, batchLabel)
	if len(v.edits) != 2 || len(v.undoSteps) != 1 || !v.edits[0].hidden || len(pages[1].edits) != 1 {
		t.Fatal("repeated batch duplicated a layer or changed visibility")
	}
	checkHiddenPSD(t, v, dir)
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "2 / 3")
	if a.current.Peek().pic.img.NRGBAAt(60, 4095).R != 255 {
		t.Fatal("second page not cleaned")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if len(pages[1].edits) != 0 || len(pages[0].edits) != 2 || a.current.Peek().pic.img.NRGBAAt(60, 4095).R != 0 {
		t.Fatal("undo must only affect the current page")
	}
	tt.Key(0, ui.KeyLeft)
	waitText(t, tt, "1 / 3")
	if a.current.Peek().pic.img.NRGBAAt(211, 40).R != 0 {
		t.Fatal("hidden layer reappeared after switching pages")
	}
	click("Hiện layer 1 vùng 1")
	click("Ẩn layer 1 vùng 2.1")
	if a.current.Peek().pic.img.NRGBAAt(211, 40).R != 255 || a.current.Peek().pic.img.NRGBAAt(55, 130).R != 0 {
		t.Fatal("split region did not toggle independently")
	}
	after, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("batch modified the coordinates", err)
	}
	if u := tt.Untracked(); len(u) != 0 {
		t.Fatal("untracked UI reads", u)
	}
}

func checkHiddenPSD(t *testing.T, v *sheet, dir string) {
	t.Helper()
	original, err := v.decode(dir)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "layers.psd")
	if err = writePSD(path, original, v.edits...); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	file, _, err := psd.Decode(bytes.NewReader(data), nil)
	if err != nil || len(file.Layer) != 3 || file.Layer[1].Visible() || !file.Layer[2].Visible() || !file.Layer[0].Visible() {
		t.Fatal("PSD lost layer visibility", err)
	}
	composite, _, err := image.Decode(bytes.NewReader(data))
	if err != nil || !bytes.Equal(imageNRGBA(composite).Pix, v.pic.img.Pix) {
		t.Fatal("PSD did not match preview", err)
	}
}

func TestListCancelAndBadImage(t *testing.T) {
	file, dir := fixture(t)
	a := newApp()
	tt := ui.NewTester(func() {
		ui.Button("Chạy rồi hủy").OnClick(func() {
			v := a.current.Peek()
			v.removeList(a.doc.Peek())
			a.goTo(1)
			v.endBatch()
		})
		a.view()
	}, 1220, 840)
	defer tt.Close()
	a.loadDocument(file, dir, 0, "")
	waitText(t, tt, "1 / 3")
	pages := a.doc.Peek().Pages
	if err := tt.Click("Chạy rồi hủy"); err != nil {
		t.Fatal(err)
	}
	if a.index.Peek() != 0 || a.batchPage.Peek() != 0 || a.current.Peek().busy.Peek() || len(pages[0].edits) != 0 {
		t.Fatal("cancel failed")
	}
	if err := os.WriteFile(filepath.Join(dir, "002.png"), []byte("bad image"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(batchLabel); err != nil {
		t.Fatal(err)
	}
	waitText(t, tt, batchLabel)
	if len(pages[0].edits) != 2 || len(pages[1].edits) != 0 || !strings.Contains(a.problem.Peek(), "002.png") {
		t.Fatal("invalid page was not isolated", tt.Texts())
	}
}

func TestLayerBranchesAndHover(t *testing.T) {
	file, dir := fixture(t)
	a := newApp()
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.loadDocument(file, dir, 0, "")
	waitText(t, tt, "1 / 3")
	for _, label := range []string{"Gửi vùng phức tạp cả trang", batchLabel, "Mở JSON / PSD"} {
		if err := tt.Hover(label); err != nil {
			t.Fatal(err)
		}
		for range 10 {
			tt.Frame()
		}
		r, ok := tt.Find(label)
		if !ok || r.X < 0 || r.X+r.W > 960 {
			t.Fatal("button out of bounds", label, r)
		}
		bg := tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2))
		if bg.R > 80 || bg.G > 120 || bg.B < 150 {
			t.Fatalf("lost dark blue hover on %s: %v", label, bg)
		}
	}
	tt.Resize(1320, 850)
	v := a.current.Peek()
	r := v.boxes[0].rect
	left, right := image.NewAlpha(r), image.NewAlpha(r)
	left.Set(211, 40, image.Opaque.At(0, 0))
	right.Set(235, 40, image.Opaque.At(0, 0))
	plain := maskedPatch("Clean 1", image.White, image.Point{}, left)
	plain.remaining = right
	v.applyChanges([]patch{plain})
	v.applyChanges([]patch{maskedPatch("Gemini 1", image.White, image.Point{}, right)})
	tt.Frame()
	if !tt.HasExactText("Layer 2 · Gemini") || !tt.HasExactText("Đã sạch hoặc không thấy nét chữ") {
		t.Fatal("missing child layer", tt.Texts())
	}
	if err := tt.Click("Ẩn layer 2 vùng 1"); err != nil {
		t.Fatal(err)
	}
	if v.pic.img.NRGBAAt(211, 40).R != 255 || v.pic.img.NRGBAAt(235, 40).R != 0 || !tt.HasText("Còn phần nền phức tạp") {
		t.Fatal("Gemini toggle affected plain layer or lost the residual mask", tt.Texts())
	}
}
