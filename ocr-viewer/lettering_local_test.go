package main

import (
	"bytes"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestInstalledPresets(t *testing.T) {
	fixtures := os.Getenv("OCR_VIEWER_LOCAL_TEST")
	if fixtures == "" {
		t.Skip("requires the local chapter and licensed fonts")
	}
	if fixtures == "1" {
		fixtures = ".."
	}
	path := filepath.Join(fixtures, "koi", "pth.tpl")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Skip("local preset library not installed")
	}
	data, err := readLocal(path)
	if err != nil {
		t.Fatal(err)
	}
	presets, err := parsePresets(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(presets) != 37 || presets[0].ID != 33 || presets[0].Name != "0. Chính" || presets[0].ScaleX != 90 || presets[5].Bold || !presets[5].Italic {
		t.Fatal(len(presets), presets[0], presets[5])
	}
	start := time.Now()
	lib, err := listFonts(t.Context(), systemFontDirs())
	if err != nil {
		t.Fatal(err)
	}
	t.Log(len(lib.fonts), time.Since(start))
	for i := range presets {
		p := presets[i]
		if p.ID != 33+i || p.Vertical != (i >= 31) {
			t.Fatal("wrong preset order", i, p)
		}
		if _, ok := lib.lookup(p); !ok && !p.Vertical {
			t.Error("unavailable", p.ID, p.Font)
		}
	}
	root := filepath.Join(fixtures, "truyenmoi", "01")
	reg := filepath.Join(root, "OCR", "chuong_03_regions.json")
	if _, e := os.Stat(reg); e == nil {
		c, e := readChapter(reg)
		if e != nil {
			t.Fatal(e)
		}
		source := filepath.Join(root, "BAN_DICH", "chuong_03_typeset.json")
		b, e := readLocal(source)
		if e != nil {
			t.Fatal(e)
		}
		dst := filepath.Join(t.TempDir(), "chuong_03_typeset.json")
		if e = os.WriteFile(dst, b, 0o600); e != nil {
			t.Fatal(e)
		}
		layers, e := c.readTypeset(dst)
		if e != nil {
			t.Fatal(e)
		}
		c.typesetFile = dst
		for i, p := range c.Pages {
			p.letters = layers[i]
		}
		start = time.Now()
		n, failed := 0, 0
		for j, p := range c.Pages {
			for index := range p.letters {
				item := p.letters[index].info
				edits, fitErr := refit(t.Context(), lib, c.Pages, slot{j, index}, editRequest{text: item.Text, preset: item.Preset})
				if fitErr != nil {
					failed++
					t.Log("fit", item.ID, fitErr)
					continue
				}
				n++
				if n == 1 {
					if e = c.saveCaptions(edits); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
		t.Log("refit", n, "failed", failed, "time", time.Since(start))
		if n != 248 {
			t.Fail()
		}
		c.dir = filepath.Join(root, "chuong_3")
		a := newApp()
		tt := ui.NewTester(a.view, 1320, 850)
		defer tt.Close()
		a.doc.Set(c)
		waitText(t, tt, "1 / 30")
		a.drop([]string{path})
		tt.Frame()
		v := a.current.Peek()
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyF2)
		tt.Frame()
		waitText(t, tt, "Áp dụng")
		waitText(t, tt, "pth.tpl  ·  37")
		if e = tt.Click("Tìm font"); e != nil {
			t.Fatal(e)
		}
		tt.Type("#69")
		waitText(t, tt, "#69")
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		waitText(t, tt, "#33")
		if e = tt.Click("0. Chính · MTOAstroCity-Regular"); e != nil {
			t.Fatal(e)
		}
		if e = tt.Click("Lời dịch"); e != nil {
			t.Fatal(e)
		}
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type("Vậy là sắp đến hội trại rồi nhỉ?")
		waitForFit(t, tt)
		tt.Advance(time.Second)
		if shot := os.Getenv("OCR_VIEWER_SHOT"); shot != "" {
			f, createErr := os.Create(shot)
			if createErr != nil {
				t.Fatal(createErr)
			}
			if e = png.Encode(f, tt.Image()); e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
		}
		tt.Key(ui.Cmd, ui.KeyEnter)
		if v.editSlot.Peek() != 0 {
			t.Fatal("cannot apply", tt.Texts())
		}
		loaded, reloadErr := c.readTypeset(dst)
		if reloadErr != nil {
			t.Fatal(reloadErr)
		}
		value := loaded[0][2].info
		if value.Text != "Vậy là sắp đến hội trại rồi nhỉ?" || value.PresetID != 33 {
			t.Fatal("roundtrip", value)
		}
		t.Log(value.Lines, value.SizePT, value.Preset.Font)
		start = time.Now()
		target := slot{0, 0}
		group := captionGroups(c.Pages, target, nil)[chapterScope]
		edits, batchErr := refit(t.Context(), lib, c.Pages, target, editRequest{group: group, setSize: true, setWrap: true, wrap: "round", stroke: 1, strokeColor: "#FFFFFF", bold: 1, italic: 1, underline: 1})
		if batchErr != nil || len(edits) != 248 {
			t.Fatal("batch fit", len(edits), batchErr)
		}
		if e = c.saveCaptions(edits); e != nil {
			t.Fatal("batch save", e)
		}
		reopened, e := c.readTypeset(dst)
		if e != nil {
			t.Fatal(e)
		}
		pairs := map[string]float64{}
		for _, at := range group.slots {
			it := reopened[at.page][at.index].info
			bold, italic := it.Preset.emphasis()
			if it.Text != loaded[at.page][at.index].info.Text || it.Stroke != 1 || it.Wrap != "round" || !it.Underline || !bold || !italic {
				t.Fatal("batch changed words or lost style", it.ID)
			}
			if it.Double != "" {
				if size, ok := pairs[it.Double]; ok && math.Abs(it.SizePT-size) > 2 {
					t.Fatal("pair", it.Double)
				}
				pairs[it.Double] = it.SizePT
			}
		}
		current, e := os.ReadFile(source)
		if e != nil || !bytes.Equal(b, current) {
			t.Fatal("chapter original changed", e)
		}
		t.Log("batch save+reload", len(edits), "paired groups", len(pairs), "time", time.Since(start))
	}
	for _, i := range []int{0, 1, 2, len(data) / 2, len(data) - 12} {
		if _, err = parsePresets(data[:i]); err == nil {
			t.Fatal("truncated tpl")
		}
	}
}
