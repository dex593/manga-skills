package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

func testLibrary(t *testing.T) *fontLibrary {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string][]byte{"reg.ttf": goregular.TTF, "bold.ttf": gobold.TTF} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	lib, err := listFonts(t.Context(), []string{dir})
	if err != nil || len(lib.fonts) != 2 {
		t.Fatal(err, lib)
	}
	return lib
}

func demoTPL(face string) []byte {
	var block psDescriptor
	block.word(1)
	push := func(text string) { v := psUnicode(text); block.word(len(v) / 2); block = append(block, v...) }
	push("Nhấn mạnh")
	block.header("typeCreateOrEditTool", 1)
	block.key("textToolCharacterOptions")
	block = append(block, "Objc"...)
	block.word(0)
	block.key("TxtS")
	block.word(2)
	block.key("fontPostScriptName")
	block = append(block, "TEXT"...)
	push(face)
	block.key("syntheticBold")
	block = append(block, "bool\x01"...)
	file := psDescriptor("8BTP")
	file.word(2)
	file.word(1)
	file = append(file, "8BIMtptp"...)
	file.word(len(block))
	return append(file, block...)
}

func editableChapter(t *testing.T, lib *fontLibrary) (docChapter *chapter, layout string) {
	t.Helper()
	file, dir := fixture(t)
	c, err := readChapter(file)
	if err != nil {
		t.Fatal(err)
	}
	c.dir = dir
	doc := sampleType(t, c)
	for i := range doc.Items {
		item := &doc.Items[i]
		item.Preset = lib.fonts[1].preset()
		item.PresetID = item.Preset.ID
		item.Color = "#151515"
		item.Text = "Xin chào!"
		item.Lines = []string{item.Text}
		item.Kind = "dialogue" //nolint:misspell // Exact skill JSON value.
	}
	doc.Items[0].Safe = []int{160, 2, 297, 135}
	doc.Items[1].Safe = []int{4, 42, 143, 191}
	file = filepath.Join(t.TempDir(), "chuong_01_typeset.json")
	writeLayout(t, file, doc)
	c.typesetFile = file
	layers, err := c.readTypeset(file)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range c.Pages {
		p.letters = layers[i]
	}
	return c, file
}

func TestEditedCaption(t *testing.T) {
	lib := testLibrary(t)
	c, path := editableChapter(t, lib)
	p := c.Pages[0]
	p.letters[0].info.Shape = "ellipse"
	p.letters[0].info.Double = "a"
	p.letters[1].info.Double = "a"
	p.letters[0].info.Stroke = 1
	p.letters[0].info.StrokeColor = "#FFFFFF"
	p.letters[0].hidden = true
	target := slot{0, 0}
	b := p.letters[0].info.Preset
	for _, s := range []string{"", "\n  ", "💣", strings.Repeat("a", 500), strings.Repeat("a ", 301)} {
		if _, err := refit(t.Context(), lib, c.Pages, target, editRequest{text: s, preset: b}); err == nil {
			t.Errorf("invalid %q", s)
		}
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	edits, err := refit(t.Context(), lib, c.Pages, target, editRequest{text: "Xin  chào\nLan. Hôm nay chúng ta cùng nhau ra sân nhé! Xin chào Lan!", preset: b})
	if err != nil {
		t.Fatal(err)
	}
	if len(edits) != 2 || math.Abs(edits[target].info.SizePT-edits[slot{0, 1}].info.SizePT) > 2 || len(edits[target].info.Lines) < 3 {
		t.Fatal("double balloon sizes", len(edits), edits[target].info)
	}
	if err = c.saveCaptions(edits); err != nil {
		t.Fatal(err)
	}
	result, err := c.readTypeset(path)
	if err != nil {
		t.Fatal(err)
	}
	info := result[0][0].info
	if !p.letters[0].hidden || !strings.HasPrefix(info.Text, "Xin chào Lan.") || info.Baseline == nil || info.Stroke != 1 || info.Shape != "ellipse" {
		t.Fatal(info)
	}
	after, err := os.ReadFile(path)
	if err != nil || bytes.Equal(before, after) {
		t.Fatal("file not replaced", err)
	}
	if err = os.WriteFile(path, before, 0o600); err != nil {
		t.Fatal(err)
	}
	if err = c.saveCaptions(edits); err == nil {
		t.Fatal("overwrote an external change")
	}
	untouched, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(untouched, before) {
		t.Fatal("external change lost", err)
	}
}

func TestNativeCaptionDialog(t *testing.T) {
	lib := testLibrary(t)
	c, path := editableChapter(t, lib)
	a := newApp()
	a.fonts.Set(lib)
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.doc.Set(c)
	waitText(t, tt, "1 / 3")
	click := func(s string) {
		t.Helper()
		if e := tt.Click(s); e != nil {
			t.Fatal(e)
		}
		tt.Frame()
	}
	click("Sửa bản dịch vùng 1")
	waitText(t, tt, "Áp dụng")
	tpl := filepath.Join(t.TempDir(), "sample.tpl")
	data := demoTPL(lib.fonts[0].name)
	for i := 0; i < len(data); i++ {
		if _, err := parsePresets(data[:i]); err == nil {
			t.Fatal("accepted truncation", i)
		}
	}
	if err := os.WriteFile(tpl, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if !tt.DropFiles(ui.Point{X: 500, Y: 300}, tpl) {
		t.Fatal("drop tpl")
	}
	tt.Frame()
	waitText(t, tt, "Nhấn mạnh")
	click("Nhấn mạnh · " + lib.fonts[0].name)
	click("Lời dịch")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Xin chào Lan!")
	tt.Key(0, ui.KeyLeft)
	if a.index.Peek() != 0 || a.current.Peek().editSlot.Peek() != 1 {
		t.Fatal("modal shortcuts escaped")
	}
	waitText(t, tt, "Nhấn mạnh  ·  "+lib.fonts[0].name)
	waitForFit(t, tt)
	click("Áp dụng")
	if a.current.Peek().editSlot.Peek() != 0 {
		t.Fatal("editor open", tt.Texts())
	}
	if info := c.Pages[0].letters[0].info; info.Text != "Xin chào Lan!" || info.Preset.Font != lib.fonts[0].name || info.Preset.Bold {
		t.Fatal(info)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc typeDocument
	if err = json.Unmarshal(raw, &doc); err != nil || doc.Items[0].Text != "Xin chào Lan!" || doc.Items[1].Text != "Xin chào!" {
		t.Fatal(err)
	}
	source, err := c.Pages[0].decode(c.dir)
	if err != nil {
		t.Fatal(err)
	}
	psd := filepath.Join(t.TempDir(), "letter.psd")
	if err = writePSD(psd, source, c.Pages[0].psdLayers()...); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(psd)
	if err != nil || !bytes.Contains(saved, psUnicode(strings.Join(doc.Items[0].Lines, "\r"))) || !bytes.Contains(saved, psUnicode(lib.fonts[0].name)) {
		t.Fatal("PSD lost edited text or font", err)
	}
	tt.Key(0, ui.KeyF2)
	waitText(t, tt, "Áp dụng")
	click("Font máy")
	click("Hủy sửa thoại")
	if c.Pages[0].letters[0].info.Text != "Xin chào Lan!" {
		t.Fatal("cancel changed layer")
	}
	if untracked := tt.Untracked(); len(untracked) > 0 {
		t.Fatal(untracked)
	}
}

func waitForFit(t *testing.T, tt *ui.Tester) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		for _, s := range tt.Texts() {
			if strings.Contains(s, "Giãn dòng") && !tt.HasExactText("Đang căn chữ…") {
				return
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("no fitted caption", tt.Texts())
}

func TestBatchCaptionStyle(t *testing.T) {
	lib := testLibrary(t)
	c, path := editableChapter(t, lib)
	p := c.Pages[0]
	target := slot{0, 0}
	p.letters[1].info.Text = "Xin chào Lan!"
	p.letters[1].info.Preset = lib.fonts[0].preset()
	p.letters[1].info.PPI = 96
	p.letters[1].info.SizePT = 16.5
	groups := captionGroups(c.Pages, target, []bool{true, false})
	if len(groups[markedScope].slots) != 1 || len(groups[pageScope].slots) != 2 || len(groups[presetScope].slots) != 3 || len(groups[chapterScope].slots) != 4 {
		t.Fatal(groups)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	r := editRequest{group: groups[pageScope], color: "#15447A", stroke: 2, strokeColor: "#FFFFFF", setSize: true, sizePT: 13.5, setWrap: true, wrap: "round", rows: 2}
	for _, bad := range []editRequest{
		{group: groups[pageScope]},
		{group: groups[pageScope], setSize: true, sizePT: 500},
		{group: groups[pageScope], setWrap: true, rows: 9},
		{group: groups[pageScope], stroke: 1, strokeColor: "#151515"},
		{group: groups[pageScope], stroke: 33, strokeColor: "#FFFFFF"},
		{group: groups[chapterScope], setSize: true, sizePT: 21},
	} {
		if changes, e := refit(t.Context(), lib, c.Pages, target, bad); e == nil || changes != nil {
			t.Fatal("bad style accepted", bad)
		}
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("failed batch changed original")
	}
	changes, err := refit(t.Context(), lib, c.Pages, target, r)
	if err != nil || len(changes) != 2 {
		t.Fatal(err, len(changes))
	}
	if err = c.saveCaptions(changes); err != nil {
		t.Fatal(err)
	}
	loaded, err := c.readTypeset(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := range loaded[0] {
		item := loaded[0][i].info
		if item.Text != []string{"Xin chào!", "Xin chào Lan!"}[i] || item.SizePT != 13.5 || item.SizePX != []float64{13.5, 18}[i] || !item.Fixed || item.Stroke != 2 || item.StrokeColor != "#FFFFFF" || item.Color != "#15447A" || item.Wrap != "round" || item.Rows != 2 || len(item.Lines) != 2 || item.Preset.Font != lib.fonts[1-i].name {
			t.Fatalf("lost style %d: %+v", i, item)
		}
		if !bytes.Contains(loaded[0][i].pixels.Pix, []byte{255, 255, 255, 255}) {
			t.Fatal("missing white outline")
		}
	}
	if loaded[1][0].info.Color != "#151515" {
		t.Fatal("edited another page")
	}
	repaint, paintErr := refit(t.Context(), lib, c.Pages, target, editRequest{group: groups[chapterScope], color: "#AA3344"})
	if paintErr != nil || len(repaint) != 4 {
		t.Fatal(paintErr)
	}
	for at, layer := range repaint {
		old := &loaded[at.page][at.index]
		if layer.info.Color != "#AA3344" || layer.info.SizePT != old.info.SizePT || !slices.Equal(layer.info.Lines, old.info.Lines) || old.pixels.Rect != layer.pixels.Rect {
			t.Fatal("changed layout on recolor", at)
		}
		for j := 3; j < len(layer.pixels.Pix); j += 4 {
			if old.pixels.Pix[j] != layer.pixels.Pix[j] {
				t.Fatal("alpha changed on recolor", at)
			}
		}
	}
	changes, err = refit(t.Context(), lib, c.Pages, target, editRequest{group: groups[markedScope], setSize: true, setWrap: true, strokeColor: "#FFFFFF"})
	if err != nil || len(changes) != 1 {
		t.Fatal(err)
	}
	if err = c.saveCaptions(changes); err != nil {
		t.Fatal(err)
	}
	if it := p.letters[0].info; it.Fixed || it.Wrap != "" || it.Rows != 0 || it.Stroke != 0 || p.letters[1].info.Wrap != "round" {
		t.Fatal("reset lost or leaked", it)
	}
}

func TestWrapChoicesAndLinkedSize(t *testing.T) {
	lib := testLibrary(t)
	c, _ := editableChapter(t, lib)
	p := c.Pages[0]
	target := slot{0, 0}
	text := "Hôm nay chúng ta cùng ra sân nhé!"
	p.letters[0].info.Double = "link"
	p.letters[1].info.Double = "link"
	p.letters[1].info.SizePT = 8
	p.letters[1].info.SizePX = 8
	for _, mode := range wrapModes {
		r := editRequest{text: text, setWrap: true, wrap: mode, rows: 4, setSize: true, sizePT: 14}
		changes, err := refit(t.Context(), lib, c.Pages, target, r)
		if err != nil {
			t.Fatal(mode, err)
		}
		if len(changes) != 2 || changes[target].info.SizePT != 14 || changes[slot{0, 1}].info.SizePT != 12 || len(changes[target].info.Lines) != 4 || strings.Join(changes[target].info.Lines, " ") != text {
			t.Fatal(mode, changes)
		}
	}
	if lineProfile(0, 5, &typeItem{Wrap: "diamond"}) >= lineProfile(0, 5, &typeItem{Wrap: "ellipse"}) {
		t.Fatal("profiles collapsed")
	}
	p.letters[1].info.Fixed = true
	if _, err := refit(t.Context(), lib, c.Pages, target, editRequest{text: text, setSize: true, sizePT: 14}); err == nil {
		t.Fatal("ignored fixed partner")
	}
}

func TestNativeCaptionControls(t *testing.T) {
	lib := testLibrary(t)
	c, _ := editableChapter(t, lib)
	a := newApp()
	a.fonts.Set(lib)
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.doc.Set(c)
	waitText(t, tt, "1 / 3")
	v := a.current.Peek()
	for _, label := range []string{"Ảnh cắt chính xác", "Bản dịch 1", "Sao chép tọa độ"} {
		if _, ok := tt.Find(label); ok {
			t.Fatal("translated coordinate card remains", label)
		}
	}
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e, tt.Texts())
		}
		tt.Frame()
	}
	field := func(label, value string) {
		t.Helper()
		box, ok := tt.Find(label)
		if !ok {
			t.Fatal(label)
		}
		tt.ClickAt(ui.Point{X: box.X + 25, Y: box.Y + box.H/2})
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(value)
		tt.Frame()
	}
	stage, ok := tt.Find("Ảnh gốc")
	if !ok {
		t.Fatal("canvas")
	}
	cam := v.cam.Peek()
	b := cam.project(v.page, stage.W, stage.H, 1).box(v.displayRect(0))
	tt.ClickCount(ui.Point{X: stage.X + b.X + b.W/2, Y: stage.Y + b.Y + b.H/2}, 2)
	waitText(t, tt, "Áp dụng")
	if v.editSlot.Peek() != 1 || v.cam.Peek() != cam {
		t.Fatal("double-click zoomed")
	}
	waitForFit(t, tt)
	field("Lời dịch", "Hôm nay ra sân nhé!")
	waitForFit(t, tt)
	click("Bo 3 dòng")
	click("Kiểu bo thoại")
	click("Quả trứng")
	field("Cỡ chữ (pt)", "14.5")
	field("Độ dày viền (px)", "2")
	waitForFit(t, tt)
	click("Áp dụng")
	if it := v.letters[0].info; !it.Fixed || it.SizePT != 14.5 || it.Stroke != 2 || it.StrokeColor != "#FFFFFF" || it.Wrap != "round" || it.Rows != 3 {
		t.Fatal("wrong style", it, tt.Texts())
	}
	click("Chọn vùng 1")
	click("Chọn cả trang")
	if !v.marked[0].Peek() || !v.marked[1].Peek() {
		t.Fatal("select from partial")
	}
	click("Chọn cả trang")
	if v.marked[0].Peek() || v.marked[1].Peek() {
		t.Fatal("deselect")
	}
	click("Chọn cả trang")
	click("Sửa hàng loạt")
	waitText(t, tt, "2 vùng")
	waitText(t, tt, "Bản đang lưu")
	for _, id := range []string{"0001-01", "0002-01"} {
		if _, found := tt.Find("Xem vùng " + id); !found {
			t.Fatal("missing original preview", id, tt.Texts())
		}
	}
	click("Đậm")
	click("Nghiêng")
	click("Gạch chân")
	click("Gạch chân")
	waitText(t, tt, "Gạch chân · Tắt")
	click("Gạch chân")
	waitText(t, tt, "Gạch chân · Giữ")
	click("Gạch chân")
	click("Font máy")
	click(lib.fonts[0].preset().Name + " · " + lib.fonts[0].name)
	field("Độ dày viền (px)", "1")
	waitForFit(t, tt)
	click("Xem lớn")
	waitText(t, tt, "Xem trước · 2 vùng")
	click("Đóng xem trước")
	click("Trên ảnh")
	for _, id := range []string{"0001-01", "0002-01"} {
		if _, found := tt.Find("Xem vùng " + id); !found {
			t.Fatal("missing gallery", id, tt.Texts())
		}
	}
	click("Áp dụng")
	if v.editSlot.Peek() != 0 || v.marked[0].Peek() || v.marked[1].Peek() {
		t.Fatal("batch remained open", tt.Texts())
	}
	for i := range v.letters {
		it := v.letters[i].info
		if !it.Underline || !it.Preset.Italic || it.Preset.Bold {
			t.Fatal("wrong bold face, italic, underline", it)
		}
		if it.Preset.Font != lib.fonts[0].name || it.Stroke != 1 || !slices.Equal(strings.Fields(it.Text), strings.Fields([]string{"Hôm nay ra sân nhé!", "Xin chào!"}[i])) {
			t.Fatal(i, it)
		}
	}
	click("Sửa hàng loạt")
	click("Phạm vi")
	click("Cả chương")
	waitText(t, tt, "4 vùng")
	waitText(t, tt, "Bản đang lưu")
	click("Trên ảnh")
	click("Xem lớn")
	waitText(t, tt, "Xem trước · 4 vùng")
	waitText(t, tt, "002 · #3 · 22 pt")
	if _, ok := tt.Find("Xem vùng 0002-02"); !ok || a.index.Peek() != 0 {
		t.Fatal("missing second page in gallery", tt.Texts())
	}
	click("Đóng xem trước")
	click("Hủy sửa thoại")
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatal(u)
	}
}

func TestCaptionEmphasis(t *testing.T) {
	lib := testLibrary(t)
	c, path := editableChapter(t, lib)
	target := slot{0, 0}
	req := editRequest{text: "Xin chào Lan! Câu này có ba dòng.", bold: 1, italic: 1, underline: 1, stroke: 1, strokeColor: "#FFFFFF", setWrap: true, rows: 3}
	changes, err := refit(t.Context(), lib, c.Pages, target, req)
	if err != nil {
		t.Fatal(err)
	}
	layer := changes[target]
	if !layer.info.Preset.Italic || layer.info.Preset.Bold || layer.info.Preset.Font != lib.fonts[0].name || !layer.info.Underline {
		t.Fatal(layer.info)
	}
	if err = c.saveCaptions(changes); err != nil {
		t.Fatal(err)
	}
	reloaded, err := c.readTypeset(path)
	if err != nil {
		t.Fatal(err)
	}
	got := reloaded[0][0]
	if !got.info.Underline || !got.info.Preset.Italic || got.info.Preset.Bold {
		t.Fatal("lost formatting", got.info)
	}
	for _, line := range got.info.LineBoxes {
		for x := line[0] + 1; x < line[2]-1; x++ {
			if col := got.pixels.NRGBAAt(x, line[3]-2); col.A != 255 || col.R != 21 {
				t.Fatal("broken underline", x, col)
			}
		}
	}
	var block psTextBlock
	data, err := block.typeToolData(&got.info, got.pixels.Rect)
	if err != nil || !bytes.Contains(data, []byte("/FauxBold false /FauxItalic true /Underline true")) || !strings.Contains(block.encode(), "/16 1 /18 false") {
		t.Fatal("missing PSD style", err)
	}
	req.bold, req.italic, req.underline = -1, -1, -1
	changes, err = refit(t.Context(), lib, c.Pages, target, req)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.saveCaptions(changes); err != nil {
		t.Fatal(err)
	}
	if it := c.Pages[0].letters[0].info; it.Preset.Font != lib.fonts[1].name || it.Preset.Bold || it.Preset.Italic || it.Underline {
		t.Fatal("failed to clear formatting", it)
	}
	lib.fonts = lib.fonts[1:]
	lib.byName = map[string]int{lib.fonts[0].name: 0}
	req.bold = 1
	changes, err = refit(t.Context(), lib, c.Pages, target, req)
	if err != nil || !changes[target].info.Preset.Bold || bytes.Equal(changes[target].pixels.Pix, c.Pages[0].letters[0].pixels.Pix) {
		t.Fatal("no simulated weight", err)
	}
}
