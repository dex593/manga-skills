package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestNativePageActions(t *testing.T) {
	file, _ := fixture(t)
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	a := newApp()
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.loadDocument(file, "", 0, "")
	waitText(t, tt, "1 / 3")
	p := a.doc.Peek().Pages[0]
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e, tt.Texts())
		}
	}
	click("Xóa đơn sắc cả trang")
	if len(p.edits) != 2 || len(p.undoSteps) != 1 || !p.unsaved {
		t.Fatal("batch was not a single undo step", tt.Texts())
	}
	click("Xóa đơn sắc cả trang")
	if len(p.edits) != 2 || len(p.undoSteps) != 1 {
		t.Fatal("reapplied clean patches")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if len(p.edits) != 0 || p.unsaved {
		t.Fatal("batch not undone")
	}
	if _, ok := tt.Find("Gửi vùng phức tạp cả trang"); !ok {
		t.Fatal("missing Gemini page action")
	}
	after, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatal("image edit modified JSON", err)
	}
}

func TestPlainBackgrounds(t *testing.T) {
	r := image.Rect(24, 20, 96, 78)
	ink := image.Rect(43, 34, 72, 62)
	for _, name := range []string{"white", "black", "gradient", "gradientBlock", "tone", "line", "art", "overlap"} {
		t.Run(name, func(t *testing.T) {
			img := image.NewNRGBA(image.Rect(0, 0, 120, 100))
			for y := range 100 {
				for x := range 120 {
					c := byte(255)
					switch name {
					case "black":
						c = 0
					case "gradient", "gradientBlock":
						c = byte(95 + x)
					case "tone":
						if x%5 == 0 && y%5 == 0 {
							c = 85
						}
					case "line":
						if y == 28 {
							c = 0
						}
					case "art":
						if (x+y)%11 < 4 {
							c = 25
						}
					}
					img.SetNRGBA(x, y, color.NRGBA{R: c, G: c, B: c, A: 255})
				}
			}
			glyph := image.Black
			if name == "black" {
				glyph = image.White
			}
			stroke := ink
			if name == "gradient" {
				stroke = image.Rect(51, 34, 59, 62)
			}
			draw.Draw(img, stroke, glyph, image.Point{}, draw.Src)
			var neighbors []region
			if name == "overlap" {
				neighbors = []region{{rect: image.Rect(66, 52, 108, 88)}}
			}
			class, err := classifyRegion(img, r, neighbors...)
			if err != nil {
				t.Fatal(err)
			}
			if name == "tone" || name == "art" || name == "gradientBlock" {
				if class.paint != nil {
					t.Fatal("nonplain art selected for local paint")
				}
				return
			}
			if class.paint == nil {
				t.Fatal("missed plain background", class.Kind)
			}
			result := imageNRGBA(img)
			patch{pixels: class.paint}.apply(result)
			want := 255
			if name == "black" {
				want = 0
			}
			if name == "gradient" {
				want = 150
			}
			if got := int(result.NRGBAAt(55, 46).R); absInt(got-want) > 2 {
				t.Fatalf("background %d want %d", got, want)
			}
			if name == "line" && result.NRGBAAt(54, 28).R != 0 {
				t.Fatal("erased a rule")
			}
			if name == "overlap" && result.NRGBAAt(69, 54) != img.NRGBAAt(69, 54) {
				t.Fatal("overwrote adjacent box")
			}
		})
	}
}

func TestMixedArea(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 160, 100))
	draw.Draw(img, img.Rect, image.White, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(28, 34, 48, 60), image.Black, image.Point{}, draw.Src)
	for x := 88; x < 132; x += 4 {
		for y := 18; y < 82; y += 4 {
			img.SetNRGBA(x, y, color.NRGBA{A: 255})
		}
	}
	r := image.Rect(16, 10, 145, 90)
	cl, err := classifyRegion(img, r)
	if err != nil || cl.Kind != regionMixed || cl.paint == nil || cl.art == nil {
		t.Fatalf("mixed: %+v %v", cl, err)
	}
	if cl.paint.NRGBAAt(32, 40).R != 255 || cl.art.AlphaAt(32, 40).A != 0 || cl.art.AlphaAt(96, 42).A == 0 {
		t.Fatal("plain or textured portion assigned to wrong action")
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if cl.art.AlphaAt(x, y).A != 0 && cl.paint.NRGBAAt(x, y).A != 0 {
				t.Fatal("overlapping masks")
			}
		}
	}
}
