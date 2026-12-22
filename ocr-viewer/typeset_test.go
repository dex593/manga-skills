package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/oov/psd"
)

func TestPSDTypeDescriptor(t *testing.T) {
	y := 75
	item := typeItem{Text: "Đợi (\\) 😅", Lines: []string{"Đợi", "(\\) 😅"}, SizePX: 31.5, Leading: 36,
		Baseline: &y, Align: "center", LineBoxes: [][]int{{12, 50, 90, 78}, {5, 90, 96, 117}},
		ResolvedFont: "RealFont", Color: "#FE8070", StrokeColor: "#FFFFFF", Stroke: 2}
	item.Preset.ScaleX = 90
	r := image.Rect(3, 48, 98, 119)
	var block psTextBlock
	if block.encode() != "" {
		t.Fatal("unexpected text block in raster PSD")
	}
	data, err := block.typeToolData(&item, r)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64frombits(binary.BigEndian.Uint64(data[34:])) != 50.5 ||
		math.Float64frombits(binary.BigEndian.Uint64(data[42:])) != 75 {
		t.Fatal("wrong point text anchor")
	}
	for _, want := range []string{"TxLr", "EngineDatatdta", "/RunLengthArray [ 4 7 ]", "/RunLengthArray [ 11 ]",
		"/HorizontalScale 0.900000", "/StrokeFlag true", "/Justification 2", engineString("RealFont"),
		string(psUnicode("Đợi\r(\\) 😅")), "\x00\\(\x00\\\\\x00\\)"} {
		if !bytes.Contains(data, []byte(want)) {
			t.Fatalf("missing %q", want)
		}
	}
	for _, want := range []string{engineString("Đợi\r(\\) 😅\r"), engineString("RealFont"), "/1 11 >> ] >>", "/1 7 >>", "/1 4 >>", "/6 0.900000", "/57 true"} {
		if !strings.Contains(block.encode(), want) {
			t.Fatalf("missing in Txt2: %q", want)
		}
	}
	item.Color = "broken"
	if _, err = block.typeToolData(&item, r); err == nil {
		t.Fatal("accepted invalid text color")
	}
}

func sampleType(t *testing.T, c *chapter) typeDocument {
	t.Helper()
	testHash := strings.Repeat("1", 64)
	doc := typeDocument{Version: 1, Chapter: c.Chapter, Coordinates: c.Coordinates, RegionsSHA: fmt.Sprintf("%x", c.jsonHash), TranslationSHA: testHash, TplSHA: testHash, PlanSHA: testHash}
	for _, p := range c.Pages {
		for _, b := range p.boxes {
			x, y := b.rect.Min.X, b.rect.Min.Y
			img := image.NewNRGBA(image.Rect(0, 0, 42, 13))
			draw.Draw(img, img.Rect.Inset(2), image.Black, image.Point{}, draw.Src)
			a := typeItem{ID: fmt.Sprintf("%04d-%02d", b.unit+1, b.box+1), Page: p.Page, Text: "Đợi đã!", Lines: []string{"Đợi đã!"}, Shape: "rect", Align: "center",
				Source: []int{x, y, b.rect.Max.X, b.rect.Max.Y}, Safe: []int{x, y, x + 48, y + 18}, Box: []int{x + 3, y + 2, x + 45, y + 15},
				LineBoxes: [][]int{{x + 5, y + 4, x + 43, y + 13}}, PresetID: 33, SizePT: 22, SizePX: 22, PPI: 72, Leading: 26, Padding: 2, PNG: pngBytes(t, img)}
			a.Preset.ID, a.Preset.Font, a.Preset.Name = 33, "Example-Regular", "0. Chính"
			a.ResolvedFont = "Example Regular"
			doc.Items = append(doc.Items, a)
		}
	}
	return doc
}

func writeLayout(t *testing.T, path string, doc typeDocument) {
	t.Helper()
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTranslationLayers(t *testing.T) {
	file, _ := fixture(t)
	a := newApp()
	tt := ui.NewTester(a.view, 1220, 820)
	defer tt.Close()
	a.loadDocument(file, "", 0, "")
	waitText(t, tt, "1 / 3")
	c := a.doc.Peek()
	doc := sampleType(t, c)
	layout := filepath.Join(t.TempDir(), "chuong_01_typeset.json")
	writeLayout(t, layout, doc)
	drop := func() {
		if !tt.DropFiles(ui.Point{X: 400, Y: 320}, layout) {
			t.Fatal("drop failed")
		}
		tt.Frame()
	}
	drop()
	v := a.current.Peek()
	if len(v.letters) != 2 || len(c.Pages[1].letters) != 2 || len(c.Pages[2].letters) != 0 || !tt.HasText("Đợi đã!") || v.displayRect(0) == v.boxes[0].rect {
		t.Fatal("missing translation or incorrect mapping", a.problem.Peek(), tt.Texts())
	}
	if err := tt.Click("Xóa đơn sắc cả trang"); err != nil {
		t.Fatal(err)
	}
	if len(v.edits) != 2 || v.pic.img.NRGBAAt(212, 28).R != 255 {
		t.Fatal("translation entered cleanup input")
	}
	if err := tt.Click("Ẩn bản dịch vùng 1"); err != nil {
		t.Fatal(err)
	}
	if !v.letters[0].hidden || v.letters[1].hidden || v.displayRect(0) != v.boxes[0].rect {
		t.Fatal("wrong visibility")
	}
	layers := v.psdLayers()
	if len(layers) != 4 || layers[3].name != "Type 2.1" || layers[0].name != "Clean 1" {
		t.Fatal("incorrect stack")
	}
	path := filepath.Join(t.TempDir(), "out.psd")
	src, err := v.decode(c.dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = writePSD(path, src, layers...); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	result, _, err := psd.Decode(bytes.NewReader(raw), nil)
	if err != nil || len(result.Layer) != 5 || result.Layer[3].Visible() || !result.Layer[4].Visible() {
		t.Fatal("PSD lost translated layers", err)
	}
	if bytes.Count(raw, []byte("8BIMTySh")) != 2 || bytes.Count(raw, []byte("EngineDatatdta")) != 2 ||
		!bytes.Contains(raw, psUnicode("Đợi đã!")) || !bytes.Contains(raw, psUnicode("Example-Regular")) {
		t.Fatal("PSD lost editable text or PostScript font")
	}
	tag := []byte("8BIMTxt2")
	if bytes.Count(raw, tag) != 1 || bytes.Contains(raw, psUnicode("Example Regular")) {
		t.Fatal("missing document text or non-Photoshop font name")
	}
	pos := bytes.Index(raw, tag) + len(tag)
	length := int(binary.BigEndian.Uint32(raw[pos:]))
	block := raw[pos+4 : pos+4+length]
	if bytes.Count(block, []byte(engineString("Example-Regular"))) != 1 ||
		bytes.Count(block, []byte(engineString("Đợi đã!\r"))) != 2 || bytes.Count(block, []byte("/6 [ -1.0 -1.0 ]")) != 2 {
		t.Fatal("incorrect shared font table, stories or point frames")
	}
	for i := range 2 {
		key := binary.BigEndian.AppendUint32([]byte("TextIndexlong"), uint32(i))
		if bytes.Count(raw, key) != 1 {
			t.Fatalf("expected text-only index %d after Clean layers", i)
		}
	}
	merged, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	pic := imageNRGBA(merged)
	if pic.NRGBAAt(212, 28).R != 255 || pic.NRGBAAt(42, 108).R != 0 {
		t.Fatal("PSD glyph placement mismatch")
	}
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "2 / 3")
	if a.current.Peek().letters[0].name != "Type 2.2" {
		t.Fatal("seam fragment mismatch")
	}
	tt.Key(0, ui.KeyLeft)
	waitText(t, tt, "1 / 3")
	if !c.Pages[0].letters[0].hidden {
		t.Fatal("lost visibility")
	}
	doc.Items[3].PNG = []byte("invalid")
	writeLayout(t, layout, doc)
	drop()
	if a.problem.Peek() == "" || !c.Pages[0].letters[0].hidden || len(c.Pages[1].letters) != 2 {
		t.Fatal("bad file applied partially")
	}
	if err = tt.Click("Đóng thông báo"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(5 * time.Second)
	tt.Frame()
	if err = tt.Click("Gỡ bản dịch"); err != nil {
		t.Fatal(err)
	}
	if c.typesetFile != "" || len(c.Pages[1].letters) != 0 || len(c.Pages[0].edits) != 2 || !tt.HasText("Thêm bản dịch") {
		t.Fatal("detach changed other layers")
	}
	if u := tt.Untracked(); len(u) != 0 {
		t.Fatal(u)
	}
}

func TestOpenRegionsWithTypeset(t *testing.T) {
	file, dir := fixture(t)
	c, err := readChapter(file)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "example_typeset.json")
	writeLayout(t, path, sampleType(t, c))
	a := newApp()
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.drop([]string{path, file, dir})
	waitText(t, tt, "1 / 3")
	if !tt.HasText("Đợi đã!") {
		t.Fatal("translation missing at startup")
	}
	a.refresh()
	waitText(t, tt, "1 / 3")
	if !tt.HasText("Đợi đã!") || a.doc.Peek().typesetFile != path {
		t.Fatal("reload lost layout", a.problem.Peek())
	}
}

func TestRegionsAfterLegacyViewerEdit(t *testing.T) {
	file, _ := fixture(t)
	c, err := readChapter(file)
	if err != nil {
		t.Fatal(err)
	}
	c.OCRSHA = strings.Repeat("e", 64)
	c.Units[0].Text = "A & B"
	var src bytes.Buffer
	enc := json.NewEncoder(&src)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err = enc.Encode(c); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "legacy_typeset.json")
	save := func(raw []byte) *chapter {
		t.Helper()
		if e := os.WriteFile(file, raw, 0o600); e != nil {
			t.Fatal(e)
		}
		doc, e := readChapter(file)
		if e != nil {
			t.Fatal(e)
		}
		return doc
	}
	for _, eol := range []string{"\n", "\r\n"} {
		raw := bytes.ReplaceAll(src.Bytes(), []byte("\n"), []byte(eol))
		base := save(raw)
		layout := sampleType(t, base)
		writeLayout(t, path, layout)
		// The old viewer replaced all formatting, even when only one box moved.
		base.Units[0].Boxes[0].BBox = []int{195, 18, 268, 73}
		base.Units[1].Boxes[1].BBox = []int{30, 45, 90, 65}
		data, e := json.Marshal(base)
		if e != nil {
			t.Fatal(e)
		}
		var fields map[string]any
		if e = json.Unmarshal(data, &fields); e != nil {
			t.Fatal(e)
		}
		legacy, e := json.MarshalIndent(fields, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		legacy = append(legacy, '\n')
		edited := save(legacy)
		layers, e := edited.readTypeset(path)
		if e != nil || layers[1][0].info.Source[1] != 0 || layers[1][0].pixels.Rect.Min.Y != 2 {
			t.Fatal("lost original position of split text", e)
		}
		for _, pair := range [][2]string{{"A ", "Z "}, {base.Pages[0].SHA256, strings.Repeat("f", 64)}, {base.OCRSHA, strings.Repeat("a", 64)}} {
			other := save(bytes.Replace(legacy, []byte(pair[0]), []byte(pair[1]), 1))
			if _, e = other.readTypeset(path); e == nil {
				t.Fatal("accepted changed OCR or image", pair)
			}
		}
		edited = save(legacy)
		layout.Items[0].Source[0]++
		writeLayout(t, path, layout)
		if _, e = edited.readTypeset(path); e == nil {
			t.Fatal("accepted unrelated typeset coordinates")
		}
	}
}

func TestInvalidTypeset(t *testing.T) {
	file, _ := fixture(t)
	c, err := readChapter(file)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "sample_typeset.json")
	for i, edit := range []func(*typeDocument){
		func(d *typeDocument) { d.RegionsSHA = "old" },
		func(d *typeDocument) { d.Items = d.Items[1:] },
		func(d *typeDocument) { d.Items[1].ID = d.Items[0].ID },
		func(d *typeDocument) { d.Items[0].Source[0]++ },
		func(d *typeDocument) { d.Items[0].Box[2]++ },
		func(d *typeDocument) { d.Items[0].Text = "changed" },
		func(d *typeDocument) { d.Items[0].LineBoxes[0][1]++ },
		func(d *typeDocument) { d.Items[0].Preset.Vertical = true },
		func(d *typeDocument) { d.Items[0].Safe[2] = 9999 },
		func(d *typeDocument) { d.Items[0].SizePX *= 2 },
	} {
		doc := sampleType(t, c)
		edit(&doc)
		writeLayout(t, path, doc)
		if _, e := c.readTypeset(path); e == nil {
			t.Errorf("invalid layout accepted, case %d", i)
		}
	}
	writeLayout(t, path, sampleType(t, c))
	if err = os.WriteFile(filepath.Join(dir, c.Chapter+"_trans.txt"), []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, e := c.readTypeset(path); e == nil {
		t.Fatal("stale translation accepted")
	}
	if err = os.Remove(filepath.Join(dir, c.Chapter+"_trans.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err = c.readTypeset(path); err != nil {
		t.Fatal(err)
	}
	plan := filepath.Join(filepath.Dir(file), c.Chapter+"_type_plan.json")
	if err = os.WriteFile(plan, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, e := c.readTypeset(path); e == nil {
		t.Fatal("changed type plan accepted")
	}
	if err = os.Remove(plan); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(file, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, e := c.readTypeset(path); e == nil {
		t.Fatal("externally changed regions accepted")
	}
}
