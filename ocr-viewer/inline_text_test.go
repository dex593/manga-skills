package main

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestBubbleTextRect(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 250, 170))
	draw.Draw(src, src.Rect, image.Black, image.Point{}, draw.Src)
	for y := 20; y < 150; y++ {
		for x := 20; x < 190; x++ {
			if squared(float64(x-105)/85)+squared(float64(y-85)/65) < 1 {
				src.Set(x, y, image.White)
			}
		}
	}
	draw.Draw(src, image.Rect(165, 79, 230, 88), image.White, image.Point{}, draw.Src)
	draw.Draw(src, image.Rect(95, 62, 116, 109), image.Black, image.Point{}, draw.Src)
	bg, err := wandMask(src, image.Pt(60, 60), 24)
	if err != nil {
		t.Fatal(err)
	}
	ink, core, err := bubbleInk(bg, src.Rect)
	if err != nil {
		t.Fatal(err)
	}
	r := bubbleTextRect(ink, core, image.Pt(60, 60))
	if !image.Rect(65, 59, 145, 111).In(r) || r.Max.X >= 190 || r.Dx()*r.Dy() < 8000 {
		t.Fatal("tail or lettering distorted the text frame", r)
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if bg.AlphaAt(x, y).A == 0 && ink.AlphaAt(x, y).A == 0 {
				t.Fatal("frame crossed the outline", r, x, y)
			}
		}
	}
}

func TestJoinedBubbleFrames(t *testing.T) {
	core := image.NewAlpha(image.Rect(10, 20, 250, 150))
	ink := image.NewAlpha(core.Rect)
	left, right := image.Rect(10, 25, 115, 140), image.Rect(132, 20, 250, 150)
	for _, r := range []image.Rectangle{left, right, image.Rect(110, 50, 135, 112)} {
		draw.Draw(core, r, image.Opaque, image.Point{}, draw.Src)
	}
	for _, chamber := range []image.Rectangle{left, right} {
		seed := chamber.Min.Add(chamber.Size().Div(2))
		if got := bubbleTextRect(ink, core, seed); !seed.In(got) || !got.In(chamber) {
			t.Fatal("wrong chamber", seed, got)
		}
	}
}

func TestTextBubbleProbesAndGaps(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 820, 4000))
	draw.Draw(src, src.Rect, image.White, image.Point{}, draw.Src)
	body := image.Rect(320, 2430, 520, 2570)
	draw.Draw(src, body.Inset(-3), image.Black, image.Point{}, draw.Src)
	draw.Draw(src, body, image.White, image.Point{}, draw.Src)
	draw.Draw(src, image.Rect(413, 2477, 424, 2522), image.Black, image.Point{}, draw.Src)
	want := body.Inset(7)
	for _, pt := range []image.Point{{350, 2500}, {420, 2499}, {510, 2560}} {
		if r := textBubble(src, pt, 24); r != want {
			t.Fatal("frame moved with seed", pt, r, want)
		}
	}
	draw.Draw(src, image.Rect(411, 2427, 419, 2430), image.White, image.Point{}, draw.Src)
	if r := textBubble(src, image.Pt(389, 2500), 24); r != want {
		t.Fatal("small gap in balloon on a tall page", r)
	}
	if r := textBubble(src, image.Pt(30, 2400), 24); !r.Empty() {
		t.Fatal("outside page background became a frame", r)
	}
}

func TestTextFrameResize(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 300, 200))
	draw.Draw(src, src.Rect, image.White, image.Point{}, draw.Src)
	draw.Draw(src, image.Rect(48, 28, 252, 172), image.Black, image.Point{}, draw.Src)
	draw.Draw(src, image.Rect(50, 30, 250, 170), image.White, image.Point{}, draw.Src)
	var data bytes.Buffer
	if err := png.Encode(&data, src); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bubble.png")
	if err := os.WriteFile(path, data.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	a := newApp()
	a.fonts.Set(testLibrary(t))
	tt := ui.NewTester(a.view, 1200, 760)
	defer tt.Close()
	a.loadImage(path)
	waitText(t, tt, "1 / 1")
	v := a.current.Peek()
	tt.Key(0, ui.Key1)
	tt.Key(0, ui.KeyT)
	stage := v.stage.Bounds()
	tr := v.cam.Peek().project(v.page, stage.W, stage.H, 1)
	point := func(x, y int) ui.Point {
		return ui.Point{X: stage.X + tr.left + float32(x), Y: stage.Y + tr.top + float32(y)}
	}
	tt.HoldModifiers(ui.Ctrl)
	tt.ClickAt(point(15, 15))
	if v.typing.Peek() || len(v.edits) != 0 {
		t.Fatal("open page background should not create text")
	}
	tt.ClickAt(point(85, 65))
	tt.HoldModifiers(0)
	if !tt.Focused("Gõ chữ trên ảnh") || v.textRect != image.Rect(57, 37, 243, 163) || len(v.edits) != 0 {
		t.Fatal("Ctrl+click did not fit the bubble", v.textRect, tt.Texts())
	}
	tt.Type("Hello world")
	waitForFit(t, tt)
	box, _ := tt.Find("Khung chữ tự do")
	tt.PressButton(ui.Point{X: box.X, Y: box.Y}, 0, 1)
	tt.MoveTo(point(68, 45))
	tt.MoveTo(point(77, 57))
	tt.ReleaseButton(point(77, 57), 0)
	after, _ := tt.Find("Khung chữ tự do")
	if after.W != box.W-20 || after.H != box.H-20 || !tt.Focused("Gõ chữ trên ảnh") {
		t.Fatal("corner resize lost focus or drifted", box, after, tt.Texts())
	}
	tt.Drag(point(243, 110), point(270, 120))
	tt.Key(ui.Cmd, ui.KeyEnter)
	waitText(t, tt, "Chọn Text 1")
	first := image.Rect(77, 57, 270, 163)
	if v.textFrame() != first || v.edits[0].text.Text != "Hello world" {
		t.Fatal("committed stale frame", v.textFrame(), v.edits[0].text)
	}
	tt.Drag(point(270, 163), point(198, 134))
	deadline := time.Now().Add(4 * time.Second)
	for v.busy.Peek() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	want := image.Rect(77, 57, 198, 134)
	if v.textFrame() != want || !v.edits[0].pixels.Rect.In(want) || v.edits[0].text.Text != "Hello world" || a.problem.Peek() != "" {
		t.Fatal("applied layer resize", v.textFrame(), a.problem.Peek())
	}
	project := filepath.Join(t.TempDir(), "frame.afang")
	if err := a.doc.Peek().writeProject(t.Context(), project, v.snapshot(), func(int) {}); err != nil {
		t.Fatal(err)
	}
	reopened, err := readProject(project, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if r, ok := reopened.Pages[0].edits[0].text.chamber(src.Rect); !ok || r != want {
		t.Fatal("saved frame", r)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.textFrame() != first || len(v.edits) != 1 {
		t.Fatal("undo resize", v.textFrame())
	}
	tt.Key(0, ui.KeyT)
	if err := tt.Click("Gõ trên ảnh"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyV)
	tt.HoldModifiers(ui.Ctrl)
	tt.ClickAt(point(100, 80))
	tt.HoldModifiers(0)
	waitText(t, tt, "Lời dịch")
	if v.typing.Peek() || v.textRect != image.Rect(57, 37, 243, 163) {
		t.Fatal("popup ignored bubble", v.textRect)
	}
}

func TestInlineEntry(t *testing.T) {
	_, dir := fixture(t)
	a := newApp()
	lib := testLibrary(t)
	a.fonts.Set(lib)
	preset := lib.fonts[1].preset()
	preset.Name = "Thoại chính"
	a.book.Set(&presetBook{presets: []fontPreset{preset}})
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.loadImage(filepath.Join(dir, "001.png"))
	waitText(t, tt, "1 / 1")
	v := a.current.Peek()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
	drag := func() {
		tt.Key(0, ui.KeyT)
		r := v.stage.Bounds()
		tr := v.cam.Peek().project(v.page, r.W, r.H, 1)
		frame := tr.box(image.Rect(30, 32, 247, 169))
		tt.Drag(ui.Point{X: r.X + frame.X, Y: r.Y + frame.Y}, ui.Point{X: r.X + frame.X + frame.W, Y: r.Y + frame.Y + frame.H})
	}
	drag()
	if !v.typing.Peek() || v.editSlot.Peek() != 0 || !tt.Focused("Gõ chữ trên ảnh") || tt.HasText("Lời dịch") {
		t.Fatal("did not focus inline field", tt.Texts())
	}
	tt.Type("No change")
	tt.Key(0, ui.KeyEscape)
	if v.typing.Peek() || len(v.edits) != 0 {
		t.Fatal("cancel committed a layer")
	}
	drag()
	box, ok := tt.Find("Khung chữ tự do")
	bar, found := tt.Find("Định dạng chữ")
	if !ok || !found || bar.Y+bar.H > box.Y || bar.X < 0 || bar.X+bar.W > 960 {
		t.Fatal("toolbar placement", box, bar)
	}
	tt.Resize(1160, 755)
	tt.Frame()
	tt.Frame()
	after, _ := tt.Find("Khung chữ tự do")
	if after == box || !tt.Focused("Gõ chữ trên ảnh") {
		t.Fatal("resize lost anchor or focus", box, after)
	}
	stage := v.stage.Bounds()
	tt.Scroll(ui.Point{X: stage.X + 15, Y: stage.Y + 15}, 0, 18)
	zoomed, _ := tt.Find("Khung chữ tự do")
	if zoomed == after || !v.typing.Peek() {
		t.Fatal("editor did not track zoom", zoomed, after)
	}
	tt.Type("Hello world")
	waitForFit(t, tt)
	click("Chọn font")
	click(lib.fonts[0].preset().Name + " · " + lib.fonts[0].name)
	click("Chọn preset")
	click(preset.Name + " · " + preset.Font)
	if !tt.Focused("Gõ chữ trên ảnh") {
		t.Fatal("preset took focus from text area")
	}
	click("Kiểu bo thoại")
	click("Quả trứng")
	click("Tuỳ chọn chữ")
	click("Gạch chân")
	tt.Key(0, ui.KeyEscape)
	waitForFit(t, tt)
	if err := tt.Focus("Gõ chữ trên ảnh"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyLeft)
	tt.Key(ui.Cmd, ui.KeyEnter)
	waitText(t, tt, "Chọn Text 1")
	if v.typing.Peek() || len(v.edits) != 1 {
		t.Fatal("commit", tt.Texts())
	}
	got := v.edits[0].text
	if got.Text != "Hello world" || !got.Fixed || !got.Underline || got.Wrap != "round" || got.Preset.Name != preset.Name {
		t.Fatal("inline style or shortcut", got)
	}
	tt.Key(0, ui.KeyF2)
	waitForFit(t, tt)
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyDown)
	waitForFit(t, tt)
	click("Áp dụng")
	if v.edits[0].text.SizePT != got.SizePT-1 {
		t.Fatal("dialog size shortcut", v.edits[0].text.SizePT, got.SizePT)
	}
	tt.Key(0, ui.KeyT)
	click("Gõ trên ảnh")
	drag()
	waitText(t, tt, "Lời dịch")
	if v.typing.Peek() || v.editSlot.Peek() == 0 {
		t.Fatal("popup option")
	}
	click("Hủy sửa thoại")
	click("Gõ trên ảnh")
	drag()
	tt.Type("Done")
	tt.ClickAt(ui.Point{X: stage.X + 15, Y: stage.Y + 15})
	waitText(t, tt, "Chọn Text 2")
	if len(v.edits) != 2 || v.edits[1].text.Text != "Done" {
		t.Fatal("outside click lost text")
	}
	if issues := tt.Untracked(); len(issues) > 0 {
		t.Fatal(issues)
	}
}

func TestInlineClickKeepsFittedLines(t *testing.T) {
	_, dir := fixture(t)
	a := newApp()
	lib := testLibrary(t)
	a.fonts.Set(lib)
	tt := ui.NewTester(a.view, 1180, 780)
	defer tt.Close()
	a.loadImage(filepath.Join(dir, "001.png"))
	waitText(t, tt, "1 / 1")
	v := a.current.Peek()
	v.cam.Set(camera{zoom: .72})
	tt.Frame()
	tt.Key(0, ui.KeyT)
	stage := v.stage.Bounds()
	tr := v.cam.Peek().project(v.page, stage.W, stage.H, 1)
	point := func(x, y int) ui.Point {
		return ui.Point{X: stage.X + tr.left + (float32(x)+.5)*tr.k, Y: stage.Y + tr.top + (float32(y)+.5)*tr.k}
	}
	tt.Drag(point(102, 20), point(196, 172))
	const raw = "Hôm nay tôi test khi click vào khung này"
	tt.Type(raw)
	waitForFit(t, tt)
	tt.Frame()
	draft := v.textDraft(0, v.textRect)
	changes, err := refit(t.Context(), lib, []*page{draft}, slot{}, editRequest{text: raw, frame: v.textRect, setSize: true})
	if err != nil {
		t.Fatal(err)
	}
	info := changes[slot{}].info
	if len(info.Lines) < 4 {
		t.Fatal("expected a narrow multiline frame", info.Lines)
	}
	middle := func(i int) ui.Point {
		b := info.LineBoxes[i]
		return point((b[0]+b[2])/2, (b[1]+b[3])/2)
	}
	before := tt.Image()
	tt.ClickAt(middle(1))
	tt.Advance(250 * time.Millisecond)
	after := tt.Image()
	start, end := point(103, 21), point(195, 171)
	changed := 0
	for y := int(start.Y); y < int(end.Y); y++ {
		for x := int(start.X); x < int(end.X); x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				changed++
			}
		}
	}
	if changed == 0 || changed > 80 || !tt.Focused("Gõ chữ trên ảnh") {
		t.Fatal("click should move only the caret", changed)
	}
	checkCopy := func(want string) {
		t.Helper()
		tt.Key(ui.Cmd, ui.KeyC)
		if tt.Clipboard() != want {
			t.Fatalf("copied %q, want %q", tt.Clipboard(), want)
		}
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyHome)
	tt.Key(ui.Shift, ui.KeyEnd)
	checkCopy(info.Lines[2])
	from, to := middle(0), middle(1)
	from.X, to.X = start.X+2, end.X-2
	tt.Drag(from, to)
	checkCopy(strings.Join(info.Lines[:2], " "))
	tt.ClickCount(middle(1), 3)
	checkCopy(info.Lines[1])
	tt.Type("TEST")
	waitForFit(t, tt)
	tt.Key(ui.Cmd, ui.KeyZ)
	waitForFit(t, tt)
	// The invisible padding around the top resize grip must not steal
	// clicks on the first line when the page is small on a high-DPI display.
	tt.SetScale(1.5)
	tt.Frame()
	tr = v.cam.Peek().project(v.page, stage.W, stage.H, 1.5)
	tt.ClickAt(middle(0))
	tt.Key(0, ui.KeyHome)
	tt.Key(ui.Shift, ui.KeyEnd)
	checkCopy(info.Lines[0])
	tt.ClickAt(middle(1))
	tt.Key(0, ui.KeyHome)
	tt.Type("X")
	tt.Key(ui.Cmd, ui.KeyEnter)
	waitText(t, tt, "Chọn Text 1")
	want := info.Lines[0] + " X" + strings.Join(info.Lines[1:], " ")
	if got := v.edits[0].text.Text; got != want {
		t.Fatalf("edit was applied on the wrong line: %q, want %q", got, want)
	}
}

func TestTextToolReopensLayer(t *testing.T) {
	lib := testLibrary(t)
	c, _ := editableChapter(t, lib)
	a := newApp()
	a.fonts.Set(lib)
	tt := ui.NewTester(a.view, 1180, 780)
	defer tt.Close()
	a.doc.Set(c)
	waitText(t, tt, "1 / 3")
	v := a.current.Peek()
	tt.Key(0, ui.Key1)
	stage := v.stage.Bounds()
	tr := v.cam.Peek().project(v.page, stage.W, stage.H, 1)
	point := func(x, y int) ui.Point {
		return ui.Point{X: stage.X + tr.left + float32(x), Y: stage.Y + tr.top + float32(y)}
	}
	tt.Key(0, ui.KeyT)
	tt.ClickAt(point(123, 16))
	if v.typing.Peek() || v.editSlot.Peek() != 0 || tt.HasText("Kéo khung chữ rộng") {
		t.Fatal("plain click on paper tried to create text")
	}
	tt.Drag(point(100, 20), point(192, 171))
	const raw = "Hôm nay tôi test khi click vào khung này"
	tt.Type(raw)
	waitForFit(t, tt)
	tt.Key(ui.Cmd, ui.KeyEnter)
	waitText(t, tt, "Chọn Text 1")
	tt.Key(0, ui.KeyRight)
	original := v.edits[0].text
	frame := v.textFrame()
	history := len(v.layerHistory)
	if len(original.Lines) < 2 || len(original.Offset) == 0 {
		t.Fatal("need a moved multiline layer", original.Lines, original.Offset)
	}
	line := original.LineBoxes[1]
	at := point((line[0]+line[2])/2, (line[1]+line[3])/2)
	tt.Key(0, ui.KeyT)
	tt.PressButton(at, 0, 1)
	tt.ReleaseButton(ui.Point{X: at.X + 1, Y: at.Y + 1}, 0)
	if !tt.Focused("Gõ chữ trên ảnh") || v.manualID != 1 || v.textRect != frame {
		t.Fatal("click treated as a new text box", v.textRect, frame, tt.Texts())
	}
	waitForFit(t, tt)
	tt.Key(0, ui.KeyHome)
	tt.Key(ui.Shift, ui.KeyEnd)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != original.Lines[1] {
		t.Fatal("caret on wrong line", tt.Clipboard(), original.Lines)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("OK")
	waitForFit(t, tt)
	tt.Key(0, ui.KeyEscape)
	if v.edits[0].text != original || len(v.layerHistory) != history {
		t.Fatal("cancel changed the layer")
	}
	tt.ClickAt(at)
	waitForFit(t, tt)
	tt.Key(ui.Cmd, ui.KeyEnter)
	if v.typing.Peek() || len(v.layerHistory) != history {
		t.Fatal("unchanged edit added undo history")
	}
	tt.ClickAt(at)
	waitForFit(t, tt)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("OK")
	waitForFit(t, tt)
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(v.edits) != 1 || v.edits[0].text.Text != "OK" || v.textFrame() != frame {
		t.Fatal("edit duplicated or moved the layer", len(v.edits), v.textFrame())
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.edits[0].text.Text != raw {
		t.Fatal("undo failed")
	}
	tt.Key(0, ui.KeyT)
	a.inlineText.Set(false)
	tt.ClickAt(at)
	waitText(t, tt, "Lời dịch")
	if v.editSlot.Peek() != len(v.letters)+1 || v.manualID != 1 {
		t.Fatal("wrong text dialog")
	}
	tt.Key(0, ui.KeyEscape)
	a.inlineText.Set(true)
	r := v.letters[0].pixels.Rect
	tt.ClickAt(point(r.Max.X-2, r.Min.Y+2))
	if v.editSlot.Peek() != 1 {
		t.Fatal("translated text did not open its editor", v.editSlot.Peek())
	}
	if issues := tt.Untracked(); len(issues) > 0 {
		t.Fatal(issues)
	}
}

func TestDraftOffsets(t *testing.T) {
	if got := draftOffsets("  Ho\u0302m  \nnay "); !slices.Equal(got, []int{2, 3, 5, 6, 9, 10, 11, 12}) {
		t.Fatal("caret lost the original Vietnamese rune offsets", got)
	}
}

func TestInlinePreviewAtDeviceScale(t *testing.T) {
	_, dir := fixture(t)
	a := newApp()
	a.fonts.Set(testLibrary(t))
	tt := ui.NewTester(a.view, 1320, 850)
	defer tt.Close()
	const dpi = 1.25
	tt.SetScale(dpi)
	a.loadImage(filepath.Join(dir, "001.png"))
	waitText(t, tt, "1 / 1")
	v := a.current.Peek()
	v.cam.Set(camera{zoom: 2})
	tt.Frame()
	tt.Key(0, ui.KeyT)
	stage := v.stage.Bounds()
	tr := v.cam.Peek().project(v.page, stage.W, stage.H, dpi)
	point := func(x, y int) ui.Point {
		return ui.Point{X: stage.X + tr.left + float32(x)*tr.k, Y: stage.Y + tr.top + float32(y)*tr.k}
	}
	tt.Drag(point(98, 58), point(191, 143))
	tt.Type("Hôm")
	waitForFit(t, tt)
	tt.Frame()
	// At 200%, a magnified page bitmap would quadruple the number of
	// partially covered pixels. Redrawing the curves only doubles it.
	edges := func(img *image.RGBA) int {
		start, end := point(104, 64), point(185, 137)
		count := 0
		for y := int(start.Y * dpi); y < int(end.Y*dpi); y++ {
			for x := int(start.X * dpi); x < int(end.X*dpi); x++ {
				c := img.RGBAAt(x, y)
				if c.R > 35 && c.R < 240 && c.B == c.R {
					count++
				}
			}
		}
		return count
	}
	before := edges(tt.Image())
	tt.Compose(" nay", 4)
	tt.Frame()
	if before == edges(tt.Image()) {
		t.Fatal("previous preview hid the input method's pending text")
	}
	tt.Type(" nay")
	waitForFit(t, tt)
	tt.Frame()
	large := edges(tt.Image())
	v.cam.Set(camera{zoom: 1})
	tt.Frame()
	tt.Frame()
	tr = v.cam.Peek().project(v.page, stage.W, stage.H, dpi)
	preview := tt.Image()
	if normal := edges(preview); normal == 0 || large <= normal || large >= normal*3 {
		t.Fatal("blurred glyphs at high zoom", large, normal)
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	waitText(t, tt, "Chọn Text 1")
	tt.Frame()
	applied := tt.Image()
	// At 100% the fitted glyphs should match the applied layer.
	start, end := point(104, 64), point(185, 137)
	ink := 0
	for y := int(start.Y * dpi); y < int(end.Y*dpi); y++ {
		for x := int(start.X * dpi); x < int(end.X*dpi); x++ {
			a, b := preview.RGBAAt(x, y), applied.RGBAAt(x, y)
			if int(a.B)-int(a.R) > 10 {
				continue
			}
			if b.R < 190 {
				ink++
			}
			if absInt(int(a.R)-int(b.R)) > 8 {
				t.Fatal("inline text resampled or overlapped", x, y, a, b)
			}
		}
	}
	if ink < 200 || v.edits[0].text.Text != "Hôm nay" {
		t.Fatal("empty or stale text", ink)
	}
}

func TestFreeTextShortcuts(t *testing.T) {
	lib := testLibrary(t)
	c, _ := editableChapter(t, lib)
	a := newApp()
	a.fonts.Set(lib)
	a.doc.Set(c)
	tt := ui.NewTester(a.view, 1150, 760)
	defer tt.Close()
	waitText(t, tt, "1 / 3")
	v := a.current.Peek()
	v.manualID = 0
	v.textRect = image.Rect(70, 25, 235, 167)
	draft := v.textDraft(0, v.textRect)
	changes, err := refit(t.Context(), lib, []*page{draft}, slot{}, editRequest{text: "Hi there", setSize: true, sizePT: 18})
	if err != nil {
		t.Fatal(err)
	}
	v.commitText(changes[slot{}])
	tt.Frame()
	start := v.letters[0].info.SizePT
	step := func(key ui.Key, repeats int, want float64) {
		t.Helper()
		for range repeats {
			tt.Key(ui.Ctrl|ui.Shift, key)
		}
		end := time.Now().Add(4 * time.Second)
		for v.busy.Peek() && time.Now().Before(end) {
			time.Sleep(time.Millisecond)
			tt.Frame()
		}
		if v.busy.Peek() || v.edits[0].text.SizePT != want || v.letters[0].info.SizePT != start || a.problem.Peek() != "" {
			t.Fatal("wrong target or size", want, v.edits[0].text.SizePT, v.letters[0].info.SizePT, a.problem.Peek())
		}
	}
	step(ui.KeyRight, 2, 20)
	step(ui.KeyDown, 1, 19)
	step(ui.KeyLeft, 1, 18)
	step(ui.KeyUp, 1, 19)
	tt.Key(ui.Cmd, ui.KeyZ)
	if v.activeLayer.Peek() != 1 || v.edits[0].text.SizePT != 18 {
		t.Fatal("undo size")
	}
}
