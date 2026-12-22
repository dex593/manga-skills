package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func fixture(t *testing.T) (jsonFile, images string) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "Chương 1")
	ocr := filepath.Join(root, "OCR")
	for _, d := range []string{dir, ocr} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	var pages []string
	for i, h := range []int{200, 5200, 125} {
		img := image.NewRGBA(image.Rect(0, 0, 300, h))
		draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
		if i == 0 {
			draw.Draw(img, image.Rect(202, 22, 258, 68), image.Black, image.Point{}, draw.Src)
			draw.Draw(img, image.Rect(32, 102, 88, 148), image.Black, image.Point{}, draw.Src)
		}
		if i == 1 {
			draw.Draw(img, image.Rect(20, 4090, 120, 4102), image.Black, image.Point{}, draw.Src)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		name := fmt.Sprintf("%03d", i+1)
		if err := os.WriteFile(filepath.Join(dir, name+".png"), buf.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		pages = append(pages, fmt.Sprintf(`{"page":%q,"image":%q,"width":300,"height":%d,"sha256":"%x"}`, name, name+".png", h, sha256.Sum256(buf.Bytes())))
	}
	json := `{"version":1,"chapter":"chuong_01","coordinates":"original_px_xyxy_half_open","pages":[` + strings.Join(pages, ",") + `],
 "units":[{"page":"001","line":1,"text":"行こう！","boxes":[{"page":"001","bbox":[200,20,260,70]}]},
 {"page":"001","line":2,"text":"가자","boxes":[{"page":"001","bbox":[30,100,90,150]},{"page":"002","bbox":[30,0,90,20]}]},
 {"page":"002","line":1,"text":"出发","boxes":[{"page":"002","bbox":[18,4088,122,4104]}]}]}`
	path := filepath.Join(ocr, "chuong_01_regions.json")
	if err := os.WriteFile(path, []byte(json), 0o600); err != nil {
		t.Fatal(err)
	}
	return path, dir
}

func TestChapter(t *testing.T) {
	file, dir := fixture(t)
	c, err := readChapter(file)
	if err != nil {
		t.Fatal(err)
	}
	if c.locate() != dir || c.total != 4 || len(c.Pages[2].boxes) != 0 || c.Pages[0].boxes[1].id != "2.1" || c.Pages[1].boxes[0].id != "2.2" {
		t.Fatal("lost pages or reading order")
	}
	pic, err := loadPicture(t.Context(), c.Pages[1], dir)
	if err != nil || len(pic.tiles) != 2 {
		t.Fatalf("tiles: %v, %v", pic, err)
	}
	if err = os.WriteFile(filepath.Join(dir, "001.png"), []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Pages[0].decode(dir); err == nil {
		t.Fatal("accepted changed image")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][2]string{{"001.png", "../001.png"}, {"200,20,260,70", "0,0,301,99"}, {"200,20,260,70", "200,20,201"}, {"200,20,260,70", "200,20,200,70"}, {"200,20,260,70", "30,100,90,150"}, {`"line":2`, `"line":9`}, {"original_px_xyxy_half_open", "relative"}, {`"bbox":[200,20,260,70]`, `"bbox":null`}} {
		if err = os.WriteFile(file, []byte(strings.Replace(string(data), bad[0], bad[1], 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err = readChapter(file); err == nil {
			t.Errorf("accepted invalid input: %v", bad)
		}
	}
}

func TestCoordinateSaveAndPSD(t *testing.T) {
	file, dir := fixture(t)
	c, err := readChapter(file)
	if err != nil {
		t.Fatal(err)
	}
	updated := image.Rect(195, 15, 265, 75)
	if err = c.updateRegion(c.Pages[0].boxes[0], updated); err != nil {
		t.Fatal(err)
	}
	if err = saveChapter(c); err != nil {
		t.Fatal(err)
	}
	reloaded, err := readChapter(file)
	if err != nil || len(reloaded.Units[0].Boxes[0].BBox) != 4 || reloaded.Units[0].Boxes[0].BBox[0] != 195 {
		t.Fatalf("coordinate save: %v, %#v", err, reloaded.Units[0].Boxes[0].BBox)
	}
	img, err := c.Pages[0].decode(dir)
	if err != nil {
		t.Fatal(err)
	}
	psdPath := filepath.Join(t.TempDir(), "clean.psd")
	if err = writePSD(psdPath, img); err != nil {
		t.Fatal(err)
	}
	psdFile, err := os.Open(psdPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, err := image.DecodeConfig(psdFile)
	closeErr := psdFile.Close()
	if err != nil || closeErr != nil || cfg.Width != 300 || cfg.Height != 200 {
		t.Fatalf("PSD decode: %v, close=%v, config=%+v", err, closeErr, cfg)
	}
}

func TestRegionClassification(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 30, 30))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{R: 255, G: 255, B: 255, A: 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(10, 10, 20, 20), image.Black, image.Point{}, draw.Src)
	classified, err := classifyRegion(img, image.Rect(8, 8, 22, 22))
	if err != nil || classified.Kind != regionSimple {
		t.Fatalf("simple classification: %v, %+v", err, classified)
	}
	if classified.paint == nil || classified.paint.NRGBAAt(15, 15).R != 255 {
		t.Fatal("missing clean pixels")
	}
}

func TestPixelProjection(t *testing.T) {
	p := &page{Width: 1100, Height: 30000}
	for _, dpi := range []float32{1, 1.25, 2} {
		for _, zoom := range []float32{-1, 0, 1, 4} {
			m := camera{zoom, -88, -5000}
			tr := m.project(p, 630, 800, dpi)
			if zoom == 1 && tr.k*dpi != 1 {
				t.Fatal("1:1 scale")
			}
			for _, pt := range []image.Point{{X: 0, Y: 0}, {X: 1099, Y: 29999}, {X: 321, Y: 4567}} {
				box := tr.box(image.Rectangle{Min: pt, Max: pt.Add(image.Pt(1, 1))})
				if got := tr.pixel(box.X+box.W/2, box.Y+box.H/2); got != pt {
					t.Errorf("projection: %v -> %v", pt, got)
				}
			}
		}
	}
}

func waitText(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for !tt.HasExactText(text) {
		if time.Now().After(deadline) {
			t.Fatalf("missing %q: %q", text, tt.Texts())
		}
		time.Sleep(2 * time.Millisecond)
		tt.Frame()
	}
}

func TestNativeView(t *testing.T) {
	file, _ := fixture(t)
	a := newApp()
	tt := ui.NewTester(a.view, 1220, 800)
	defer tt.Close()
	if !tt.HasText("Mở JSON tọa độ") || !tt.DropFiles(ui.Point{X: 480, Y: 320}, file) {
		t.Fatal("welcome screen and file drop")
	}
	waitText(t, tt, "1 / 3")
	canvas, ok := tt.Find("Ảnh gốc")
	if !ok || tt.WebViewAt(ui.Point{X: canvas.X + 10, Y: canvas.Y + 10}) != nil {
		t.Fatal("expected a native drawing area")
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	tt.Key(0, ui.Key1)
	pt := ui.Point{X: canvas.X + canvas.W/2 - 90, Y: canvas.Y + canvas.H/2 + 25}
	tt.ClickAt(pt)
	click("Sao chép tọa độ")
	if tt.Clipboard() != "[30, 100, 90, 150]" {
		t.Fatalf("click mapped to %s", tt.Clipboard())
	}
	tt.Wheel(pt, 0, -1, false, 0)
	if tt.HasExactText("100%") {
		t.Fatal("wheel did not zoom")
	}
	tt.ClickCount(pt, 2)
	tt.Key(ui.Cmd, ui.KeyH)
	tt.Key(0, ui.KeyN)
	if a.frames.Peek() || a.numbers.Peek() {
		t.Fatal("overlay toggles")
	}
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "2 / 3")
	click("Vùng 3")
	if !tt.HasText("104 × 16 px") {
		t.Fatal("selection across texture boundary")
	}
	crop, found := tt.Find("Ảnh cắt chính xác")
	if !found {
		t.Fatal("missing crop")
	}
	img := tt.Image()
	for _, dy := range []int{-6, 6} {
		px := img.RGBAAt(int(crop.X+crop.W/2), int(crop.Y+crop.H/2)+dy)
		if px != (color.RGBA{A: 255}) {
			t.Errorf("tile seam in crop: %v", px)
		}
	}
	tt.Resize(960, 600)
	click("003.png")
	waitText(t, tt, "Trang này không có vùng chữ.")
	tt.Key(0, ui.KeyF5)
	waitText(t, tt, "3 / 3")
	click("Ảnh trước · ←")
	waitText(t, tt, "2 / 3")
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
