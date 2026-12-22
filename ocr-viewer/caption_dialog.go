package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/unicode/norm"
)

type presetBook struct {
	path    string
	presets []fontPreset
}

func (a *app) restorePresets() {
	data, err := os.ReadFile(filepath.Join(webFolder(), "last-preset.txt"))
	if err != nil || len(data) > 32768 || !filepath.IsAbs(string(data)) {
		return
	}
	if err = a.attachPresets(string(data)); err != nil && !errors.Is(err, os.ErrNotExist) {
		a.problem.Set(err.Error())
	}
}

func (a *app) attachPresets(path string) error {
	if !strings.EqualFold(filepath.Ext(path), ".tpl") {
		return errors.New("chọn tệp preset .tpl")
	}
	data, err := readLocal(path)
	if err != nil {
		return err
	}
	presets, err := parsePresets(data)
	if err != nil {
		return fmt.Errorf("đọc %s: %w", filepath.Base(path), err)
	}
	a.book.Set(&presetBook{path, presets})
	a.problem.Set("")
	if a.win != nil {
		full, saveErr := filepath.Abs(path)
		if saveErr == nil {
			saveErr = os.MkdirAll(webFolder(), 0o700)
		}
		if saveErr == nil {
			saveErr = writeAtomic(filepath.Join(webFolder(), "last-preset.txt"), []byte(full))
		}
		if saveErr != nil {
			a.problem.Set("Đã nạp preset nhưng không thể nhớ đường dẫn. " + saveErr.Error())
		}
	}
	return nil
}

func (v *sheet) clearMarks() {
	v.anchor = 0
	for _, mark := range v.marked {
		mark.Set(false)
	}
}

func (v *sheet) openCaption(index int, batch bool) {
	if v.busy.Peek() || v.batchPage.Peek() != 0 || v.resizing || index < 0 || index >= len(v.letters) {
		return
	}
	if !v.hasLayer(-index - 1) {
		if !batch {
			return
		}
		index = slices.IndexFunc(v.letters, func(c caption) bool { return !c.removed })
		if index < 0 {
			return
		}
	}
	if batch {
		if !v.marked[index].Peek() {
			for j, mark := range v.marked {
				if mark.Peek() {
					index = j
					break
				}
			}
		}
		v.choose(index, true)
		v.editSlot.Set(-index - 1)
		return
	}
	v.editSlot.Set(index + 1)
}

func searchKey(s string) string {
	// Drop Latin accents while preserving voicing marks in Japanese OCR.
	latin := false
	folded := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			if latin {
				return -1
			}
			return r
		}
		latin = unicode.Is(unicode.Latin, r)
		if r == 'đ' || r == 'Đ' {
			return 'd'
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(s))
	return norm.NFC.String(folded)
}

func (v *sheet) fontPicker(selected *ui.Signal[fontPreset], enabled *ui.Signal[bool], problem *ui.Signal[string], fontsFirst bool, picked func()) {
	search := ui.NewSignal("")
	system := ui.NewSignal(false)
	ui.Watch(v.book.Get, func(_, _ *presetBook) { search.Set(""); system.Set(false) })
	presets := []fontPreset{}
	seen := map[fontPreset]bool{}
	for _, p := range v.doc.Peek().Pages {
		for _, id := range p.layerIDs() {
			if t := p.layer(id).text; t != nil && !seen[t.Preset] {
				presets = append(presets, t.Preset)
				seen[t.Preset] = true
			}
		}
	}
	if fontsFirst || (picked == nil && len(presets) == 0 && v.book.Peek() == nil) {
		system.Set(true)
	}
	slices.SortStableFunc(presets, func(a, b fontPreset) int { return cmp.Compare(a.ID, b.ID) })
	pick := func() {
		path := filepath.Dir(v.doc.Peek().typesetFile)
		if c := v.doc.Peek(); c.project != "" {
			path = filepath.Dir(c.project)
		}
		if b := v.book.Peek(); b != nil {
			path = b.path
		}
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: v.win, Title: "Chọn preset chữ Photoshop", DefaultPath: path, Filters: []mygo.FileFilter{{Name: "Photoshop Tool Presets", Extensions: []string{"tpl"}}}})
		if err == nil && len(files) > 0 {
			err = v.attachPresets(files[0])
		}
		if err != nil {
			problem.Set(err.Error())
			return
		}
		if len(files) > 0 {
			search.Set("")
			system.Set(false)
			problem.Set("")
		}
	}
	ui.Row().Style(s.Gap(5)).Children(func() {
		for i, name := range []string{"Preset", "Font máy"} {
			active := func() bool { return system.Get() == (i == 1) }
			ui.Button(name).Label(name).Style(control, s.Padding(6, 10), s.FontSize(13), s.When(active, s.Background(lightBlue), s.TextColor(blue), s.FontWeight(s.Semibold))).OnClick(func() { system.Set(i == 1); search.Set("") })
		}
		ui.Spacer()
		ui.Button("Nạp .tpl").Label("Nạp .tpl").Style(control, s.Background(paper), s.TextColor(blue), s.FontWeight(s.Semibold), s.Padding(6, 12)).OnClick(pick)
	})
	ui.TextInput(search).Placeholder("Tìm tên preset hoặc font…").Label("Tìm font").Style(s.Width(s.Fill), s.Height(30))
	options := ui.NewMemoFunc(func() []fontPreset {
		list := presets
		if system.Get() {
			list = nil
			if lib := v.fonts.Get(); lib != nil {
				for _, face := range lib.fonts {
					list = append(list, face.preset())
				}
			}
		} else if book := v.book.Get(); book != nil {
			list = book.presets
		}
		q := strings.TrimSpace(searchKey(search.Get()))
		if q == "" {
			return list
		}
		var result []fontPreset
		for i := range list {
			p := list[i]
			if strings.Contains(searchKey("#"+strconv.Itoa(p.ID)+" "+p.Name+" "+p.Font+" "+p.Family+" "+p.Style), q) {
				result = append(result, p)
			}
		}
		return result
	}, nil)
	ui.Text(func() string {
		source := "Đã dùng · Nạp .tpl để xem đủ"
		if system.Get() {
			source = "Font đã cài"
		} else if b := v.book.Get(); b != nil {
			source = filepath.Base(b.path)
		}
		return fmt.Sprintf("%s  ·  %d", source, len(options.Get()))
	}).Style(small, s.SingleLine(true))
	ui.Show(func() bool { return len(options.Get()) == 0 }, func() { ui.Text("Không có kết quả").Style(small) })
	list := ui.List(options, func(p fontPreset) fontPreset { return p }, func(p fontPreset, _ ui.ListRow) {
		current := func() bool { return samePreset(selected.Get(), p) }
		label := p.Name + " · " + p.Font
		desc := p.Font
		if p.Vertical {
			desc = "Dọc → lấy font · " + p.Font
			label = fmt.Sprintf("#%d · %s", p.ID, label)
		}
		ui.Button("").Label(label).Tooltip(desc+"\n"+p.Name).Style(control, s.Gap(6), s.Height(46), s.Margin(0, 4, 0, 0), s.Padding(4, 7), s.BorderColor(bar), s.BorderWidth(0, 0, 1, 0), s.When(current, s.Background(lightBlue), s.TextColor(blue))).
			OnClick(func() {
				selected.Set(p)
				enabled.Set(true)
				problem.Set("")
				if picked != nil {
					picked()
				}
			}).Children(func() {
			ui.Show(func() bool { return !system.Get() }, func() { ui.Textf("#%d", p.ID).Style(small, s.MinWidth(27)) })
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(p.Name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
				ui.Text(desc).Style(small, s.SingleLine(true))
			})
			ui.Text(func() string {
				if library := v.fonts.Get(); library != nil {
					if _, ok := library.lookup(p); !ok {
						return "Thiếu font"
					}
				}
				if current() {
					return "✓"
				}
				return ""
			}).Style(s.FontSize(12))
		})
	})
	list.RowHeight(46).Label("Font và preset").Style(s.Grow(1), s.MinHeight(0))
	ui.Watch(func() string { return search.Get() + strconv.FormatBool(system.Get()) }, func(_, _ string) { list.ScrollTo(0, s.Start) })
}

type captionPreview struct {
	editRequest
	changes      captionChanges
	alternatives []*caption
	issue        string
}

// Show only breaks which also fit the bubble and any linked chamber.
func (r *captionPreview) suggest(ctx context.Context, lib *fontLibrary, pages []*page, target slot) {
	current := r.changes[target]
	n := len(current.info.Lines)
	words := len(strings.Fields(current.info.Text))
	r.alternatives = []*caption{current}
	for _, delta := range []int{-1, 1, -2, 2} {
		if len(r.alternatives) >= 3 || ctx.Err() != nil {
			break
		}
		if n+delta < 1 || n+delta > min(words, 32) {
			continue
		}
		req := r.editRequest
		req.setWrap, req.rows = true, n+delta
		if variants, err := refit(ctx, lib, pages, target, req); err == nil {
			r.alternatives = append(r.alternatives, variants[target])
		}
	}
	slices.SortFunc(r.alternatives, func(a, b *caption) int { return cmp.Compare(len(a.info.Lines), len(b.info.Lines)) })
}

func breakSuggestions(result *captionPreview, target slot, rows *ui.Signal[string]) {
	if len(result.alternatives) < 2 {
		return
	}
	ui.Column().Style(s.Gap(4), s.Width(128), s.Justify(s.Center)).Children(func() {
		for _, variant := range result.alternatives {
			t := &variant.info
			n := len(t.Lines)
			label := fmt.Sprintf("Bo %d dòng", n)
			active := variant == result.changes[target]
			ui.Button("").Label(label).Tooltip(strings.Join(t.Lines, "\n")).Style(control, s.Gap(8), s.Height(43), s.Padding(3, 6), s.Background(paper), s.When(active, s.Background(lightBlue), s.TextColor(blue))).OnClick(func() {
				rows.Set(strconv.Itoa(n))
			}).Children(func() {
				ui.Box().Style(s.Width(42), s.Height(32)).Draw(func(p *ui.Painter, r ui.Rect) {
					k := min(r.W/float32(t.Box[2]-t.Box[0]), r.H/float32(t.Box[3]-t.Box[1]))
					for _, b := range t.LineBoxes {
						w := float32(b[2]-b[0]) * k
						y := r.Y + r.H/2 + float32(2*b[1]-t.Box[1]-t.Box[3])*k/2
						p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: y, W: w, H: max(.7, float32(b[3]-b[1])*k*.82)}, blue, 1)
					}
				})
				ui.Column().Style(s.Gap(1), s.Grow(1)).Children(func() {
					ui.Textf("%d dòng", n).Style(s.FontSize(12), s.FontWeight(s.Semibold))
					ui.Textf("%g pt", t.SizePT).Style(small)
				})
			})
		}
	})
}

func (v *sheet) captionEditor(id int, dialog ui.Element) {
	inline := v.typing.Peek()
	batch := id < 0
	if batch {
		id = -id
	}
	i := id - 1
	target := slot{v.page.index, i}
	c := v.doc.Peek()
	var pages []*page
	manual := !batch && i == len(v.letters)
	if manual {
		i, target = 0, slot{}
		pages = []*page{v.textDraft(v.manualID, v.textRect)}
	} else {
		pages = copyPages(c)
	}
	original := &pages[target.page].letters[i].info
	text := ui.NewSignal(original.Text)
	frame := ui.NewSignal(v.textRect)
	preset := ui.NewSignal(original.Preset)
	bold, italic, underline := ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal(0)
	if inline && original.Underline {
		underline.Set(1)
	}
	fontOn, sizeOn, fillOn, strokeOn, wrapOn := ui.NewSignal(!batch), ui.NewSignal(!batch), ui.NewSignal(!batch), ui.NewSignal(!batch), ui.NewSignal(!batch)
	size, auto := ui.NewSignal(original.SizePT), ui.NewSignal(!original.Fixed)
	thickness := ui.NewSignal(float64(original.Stroke))
	fillColor, err := s.ParseHex(original.Color)
	if err != nil {
		fillColor = s.RGB(0, 0, 0)
	}
	edgeColor, err := s.ParseHex(original.StrokeColor)
	if err != nil || original.Stroke == 0 {
		edgeColor = s.RGB(255, 255, 255)
		if int(fillColor.R)+int(fillColor.G)+int(fillColor.B) > 480 {
			edgeColor = s.RGB(0, 0, 0)
		}
	}
	fill, edge := ui.NewSignal(fillColor), ui.NewSignal(edgeColor)
	mode, rows := ui.NewSignal(original.Wrap), ui.NewSignal(strconv.Itoa(original.Rows))
	scopes := []string{pageScope, presetScope, chapterScope}
	var groups map[string]*captionGroup
	if batch {
		checks := make([]bool, len(v.marked))
		for j, mark := range v.marked {
			checks[j] = mark.Peek()
		}
		groups = captionGroups(pages, target, checks)
		if len(groups[markedScope].slots) > 0 {
			scopes = append([]string{markedScope}, scopes...)
		}
	}
	scope := ui.NewSignal(scopes[0])
	background := ui.NewSignal(true)
	problem := ui.NewSignal("")
	closeEditor := func() {
		v.typing.Set(false)
		v.editSlot.Set(0)
	}
	if !inline {
		dialog.Style(s.Width(904), s.MaxWidth(904), s.Height(552), s.Padding(16, 20), s.Gap(11), s.Background(panel), s.TextColor(ink))
	}
	dialog.OnFileDrop(func(paths []string) {
		if len(paths) == 1 {
			if err := v.attachPresets(paths[0]); err != nil {
				problem.Set(err.Error())
			} else {
				problem.Set("")
			}
		}
	})
	if v.fonts.Peek() == nil {
		fonts := ui.NewAsync[bool](nil, func(ctx context.Context, _ bool) (*fontLibrary, error) { return listFonts(ctx, systemFontDirs()) })
		ui.Watch(fonts.Get, func(lib, _ *fontLibrary) { v.fonts.Set(lib) })
	}
	if manual && original.Preset.Font == "" {
		ui.Watch(v.fonts.Get, func(lib, _ *fontLibrary) {
			if preset.Peek().Font == "" && lib != nil {
				preset.Set(defaultTextPreset(lib))
			}
		})
	}
	type input struct {
		editRequest
		lib *fontLibrary
	}
	hex := func(col s.Color) string {
		if col.A != 255 {
			return fmt.Sprintf("#%02X%02X%02X%02X", col.R, col.G, col.B, col.A)
		}
		return fmt.Sprintf("#%02X%02X%02X", col.R, col.G, col.B)
	}
	request := func() editRequest {
		r := editRequest{group: groups[scope.Get()], setSize: sizeOn.Get(), setWrap: wrapOn.Get(), bold: bold.Get(), italic: italic.Get(), underline: underline.Get()}
		if inline {
			r.frame = frame.Get()
		}
		if !batch {
			r.text = text.Get()
		}
		if fontOn.Get() {
			r.preset = preset.Get()
		}
		if r.setSize && !auto.Get() {
			r.sizePT = size.Get()
		}
		if fillOn.Get() {
			r.color = hex(fill.Get())
		}
		if strokeOn.Get() {
			r.stroke = int(thickness.Get())
			r.strokeColor = hex(edge.Get())
		}
		if r.setWrap {
			r.wrap = mode.Get()
			n, parseErr := strconv.Atoi(rows.Get())
			if parseErr != nil {
				n = -1
			}
			r.rows = n
		}
		return r
	}
	initial := ui.Untrack(request)
	preview := ui.NewAsync(func() input { return input{request(), v.fonts.Get()} }, func(ctx context.Context, q input) (*captionPreview, error) {
		result := &captionPreview{editRequest: q.editRequest}
		if q.emptyBatch() {
			return result, nil
		}
		if len(q.color) > 7 || len(q.strokeColor) > 7 {
			result.issue = "Bản dàn chữ dùng màu RGB. Hãy đặt độ đục của màu chữ và viền ở 100%."
			return result, nil
		}
		if q.lib == nil {
			result.issue = "Đang đọc font trên máy…"
			return result, nil
		}
		if !inline {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(130 * time.Millisecond):
			}
		}
		changes, err := refit(ctx, q.lib, pages, target, q.editRequest)
		if err != nil {
			result.issue = err.Error()
		} else {
			result.changes = changes
			if q.group == nil && !inline {
				result.suggest(ctx, q.lib, pages, target)
			}
		}
		return result, nil
	})
	ui.Watch(preview.Get, func(result, _ *captionPreview) {
		if result != nil && result.changes != nil && auto.Peek() && result.editRequest == request() {
			size.Set(result.changes[target].info.SizePT)
		}
	})
	apply := func() {
		result := preview.Peek()
		if result == nil || result.changes == nil || result.editRequest != request() {
			return
		}
		if v.current.Peek() != v || c != v.doc.Peek() || v.busy.Peek() {
			problem.Set("Trang đã thay đổi. Mở lại vùng cần sửa.")
			return
		}
		if manual {
			if inline && v.manualID > 0 && result.editRequest == initial {
				closeEditor()
				return
			}
			v.commitText(result.changes[target])
			closeEditor()
			return
		}
		if err := c.saveCaptions(result.changes); err != nil {
			problem.Set(err.Error())
			return
		}
		closeEditor()
		if batch {
			v.clearMarks()
		}
		v.problem.Set("")
		v.refreshPixels()
		if c.project != "" {
			ui.Current().Toast(fmt.Sprintf("Đã sửa %d vùng · Ctrl+S để lưu dự án", len(result.changes)))
		} else {
			ui.Current().Toast(fmt.Sprintf("Đã ghi đè %s · %d vùng", filepath.Base(c.typesetFile), len(result.changes)))
		}
	}
	step := func(delta int) {
		auto.Set(false)
		sizeOn.Set(true)
		size.Set(min(1024, max(.1, size.Peek()+float64(delta))))
	}
	sizeShortcuts(step)
	textKey := func(k ui.TextKey) bool {
		if delta := sizeKeys[k.Key]; delta != 0 && k.Mods == ui.Ctrl|ui.Shift {
			step(delta)
			return true
		}
		return false
	}
	ready := func() *captionPreview {
		r := preview.Get()
		if r != nil && r.editRequest != request() {
			return nil
		}
		return r
	}
	if inline {
		entry := inlineEntry{
			frame: frame, text: text, preset: preset, size: size, auto: auto, fill: fill, edge: edge, thickness: thickness,
			mode: mode, rows: rows, bold: bold, italic: italic, underline: underline, problem: problem,
			ppi: original.PPI, ready: ready, apply: apply, cancel: closeEditor, textKey: textKey,
		}
		v.typeOnImage(&entry)
		return
	}
	ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Padding(0, 0, 8, 0), s.BorderColor(line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		icon(typeIcon, 19)
		title := "Sửa thoại"
		if manual {
			title = "Chữ tự do"
		}
		if batch {
			title = "Sửa kiểu chữ hàng loạt"
		}
		ui.Text(title).Style(s.FontWeight(s.Semibold), s.FontSize(16))
		if !batch {
			ui.Text("Vùng "+pages[target.page].boxes[i].id+"  ·  "+v.Image).Style(small, s.MaxWidth(174), s.SingleLine(true))
		}
		ui.Spacer()
		emphasisButton("Đậm", bold, batch, func() bool { b, _ := preset.Get().emphasis(); return b })
		emphasisButton("Nghiêng", italic, batch, func() bool { _, it := preset.Get().emphasis(); return it })
		emphasisButton("Gạch chân", underline, batch, func() bool { return original.Underline })
		action(closeIcon, "Đóng trình sửa", closeEditor)
	})
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch), s.Gap(20)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(7)).Children(func() {
			if batch {
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Text("Áp dụng cho").Style(titleStyle)
					ui.Select(scope, scopes).Label("Phạm vi").Style(s.Width(244), s.Height(32))
					ui.Text(func() string { return fmt.Sprintf("%d vùng", len(groups[scope.Get()].slots)) }).Style(s.TextColor(blue), s.FontWeight(s.Semibold))
				})
				ui.Row().Style(s.Gap(13), s.Align(s.Center), s.FontSize(13), s.Height(25)).Children(func() {
					ui.Checkbox(fontOn, "Font")
					ui.Checkbox(sizeOn, "Cỡ")
					ui.Checkbox(fillOn, "Màu chữ")
					ui.Checkbox(strokeOn, "Viền")
					ui.Checkbox(wrapOn, "Bo thoại")
				})
			} else {
				ui.TextArea(text).OnSubmit(apply).OnTextKey(textKey).Label("Lời dịch").Style(s.Width(s.Fill), s.Height(62), s.MinHeight(0), s.FontSize(15), s.Padding(8, 10)).AutoFocus()
			}
			ui.Text(func() string { p := preset.Get(); return p.Name + "  ·  " + p.Font }).Style(small, s.SingleLine(true))
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.FontSize(13)).Children(func() {
				ui.Text("Cỡ (pt)").Style(s.MinWidth(55))
				ui.NumberInput(size, .1, 1024, .5).Label("Cỡ chữ (pt)").OnChange(func() { auto.Set(false); sizeOn.Set(true) })
				ui.Checkbox(auto, "Tự căn").OnChange(func() { sizeOn.Set(true) })
				ui.Spacer()
				ui.Text("Màu chữ")
				ui.ColorWell(fill).Label("Chọn màu chữ").OnChange(func() { fillOn.Set(true) })
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.FontSize(13)).Children(func() {
				ui.Text("Viền (px)").Style(s.MinWidth(55))
				ui.NumberInput(thickness, 0, 32, 1).Label("Độ dày viền (px)").OnChange(func() { strokeOn.Set(true) })
				ui.Text("0 = tắt").Style(small)
				ui.Spacer()
				ui.Text("Màu viền")
				ui.ColorWell(edge).Label("Chọn màu viền").OnChange(func() { strokeOn.Set(true) })
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.FontSize(13)).Children(func() {
				ui.Text("Kiểu bo").Style(s.MinWidth(55))
				ui.SelectNamed(mode, wrapModes, wrapLabel).Label("Kiểu bo thoại").Style(s.Width(168), s.Height(32)).OnChange(func() { wrapOn.Set(true) })
				ui.Spacer()
				ui.Text("Số dòng")
				lineCountPicker(rows, func() { wrapOn.Set(true) })
			})
			large := ui.NewSignal(false)
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text("Xem trước").Style(titleStyle)
				if batch {
					ui.Text(func() string {
						r := ready()
						if r == nil {
							return "Đang căn chữ…"
						}
						if r.changes == nil {
							return "Bản đang lưu"
						}
						if extra := len(r.changes) - len(r.group.slots); extra > 0 {
							return fmt.Sprintf("+ %d khoang đôi", extra)
						}
						return fmt.Sprintf("%d vùng", len(r.changes))
					}).Style(small)
				}
				ui.Spacer()
				if batch {
					ui.Button("Xem lớn").Label("Xem lớn").Style(control, s.FontSize(12), s.Height(27), s.Background(paper)).Disabled(func() bool { return ready() == nil }).OnClick(func() { large.Set(true) })
				}
				ui.Button("Trên ảnh").Label("Trên ảnh").Style(control, s.FontSize(12), s.Height(27), s.Background(paper), s.When(background, s.TextColor(blue), s.Background(lightBlue))).OnClick(func() { toggle(background) })
			})
			ui.DynamicOn(ready, func(result *captionPreview) {
				if batch && result != nil {
					ui.DynamicOn(background.Get, func(on bool) {
						v.batchGallery(pages, result, on, false)
						ui.Dialog(large, func(box ui.Element) {
							box.Style(s.Width(880), s.MaxWidth(880), s.Height(536), s.Padding(16), s.Gap(12), s.Background(panel))
							ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
								ui.Textf("Xem trước · %d vùng", max(len(result.group.slots), len(result.changes))).Style(titleStyle)
								if result.changes == nil {
									ui.Text("Bản đang lưu").Style(small)
								}
								ui.Spacer()
								action(closeIcon, "Đóng xem trước", func() { large.Set(false) })
							})
							v.batchGallery(pages, result, on, true)
						})
					})
					switch {
					case result.issue != "":
						ui.Text(result.issue).Style(small, s.MaxLines(2), s.TextColor(orange)).Tooltip(result.issue)
					case result.emptyBatch():
						ui.Text("Chọn kiểu chữ hoặc thuộc tính để xem thay đổi.").Style(small)
					default:
						ui.Text("Giãn dòng và cỡ chữ hiển thị theo từng vùng khi rê chuột.").Style(small)
					}
					return
				}
				if result == nil || result.issue != "" {
					issue := "Đang căn chữ…"
					if result != nil {
						issue = result.issue
					}
					ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Background(paper), s.Radius(2), s.Padding(14)).Children(func() {
						ui.Text(issue).Style(s.TextColor(muted), s.FontSize(14), s.MaxLines(5))
					})
					return
				}
				layer := result.changes[target]
				ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch), s.Gap(8)).Children(func() {
					ui.DynamicOn(background.Get, func(on bool) { captionProof(layer, v.pic.img, on, false) })
					breakSuggestions(result, target, rows)
				})
				detail := fmt.Sprintf("%g pt  ·  %d dòng  ·  Giãn dòng %d px", layer.info.SizePT, len(layer.info.Lines), layer.info.Leading)
				count := 1
				if result.group != nil {
					count = len(result.group.slots)
				}
				if extra := len(result.changes) - count; extra > 0 {
					detail += fmt.Sprintf("  ·  Cân thêm %d khoang đôi", extra)
				}
				ui.Text(detail).Style(small, s.SingleLine(true))
			})
		})
		ui.Column().Style(s.Width(345), s.Gap(8), s.Padding(0, 0, 0, 16), s.BorderWidth(0, 0, 0, 1), s.BorderColor(line)).Children(func() { v.fontPicker(preset, fontOn, problem, false, nil) })
	})
	ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Padding(11, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(line)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				if msg := problem.Get(); msg != "" {
					return msg
				}
				if manual || c.project != "" {
					return "Áp dụng vào dự án · Ctrl+S để lưu"
				}
				return "Ghi đè " + filepath.Base(c.typesetFile)
			}).Style(small, s.MaxLines(2), s.When(func() bool { return problem.Get() != "" }, s.TextColor(orange))).Tooltip(cmp.Or(c.project, c.typesetFile))
			ui.Text(func() string {
				if result := preview.Get(); result == nil || result.editRequest != request() {
					return "Đang căn chữ…"
				}
				if batch {
					return "Giữ lời từng vùng · Chỉ áp dụng thuộc tính đã tích"
				}
				return "Ctrl + Enter để áp dụng"
			}).Style(small)
		})
		ui.Button("Hủy").Label("Hủy sửa thoại").Style(control, s.Height(32), s.Width(80), s.Radius(16), s.Background(field)).OnClick(closeEditor)
		ui.Button("Áp dụng").Label("Áp dụng").Style(solid, s.Height(32), s.Width(112), s.Radius(16)).Disabled(func() bool {
			result := preview.Get()
			return result == nil || result.changes == nil || result.editRequest != request()
		}).OnClick(apply)
	})
}

func wrapLabel(mode string) string {
	return map[string]string{"": "Theo khoang", "balanced": "Cân bằng", "round": "Quả trứng", "tall": "Cao", "wide": "Rộng", "ellipse": "Elip", "diamond": "Hình thoi", "sine": "Đường sin", "rect": "Chữ nhật"}[mode]
}

func captionProof(layer *caption, source *image.NRGBA, onImage, compact bool) {
	box := layer.pixels.Rect
	if source != nil && (!compact || onImage) {
		box, _ = layer.info.chamber(source.Rect)
		box = box.Intersect(source.Rect)
	}
	if onImage {
		margin := min(150, max(32, min(box.Dx(), box.Dy())*2/3))
		box = box.Inset(-margin).Intersect(source.Rect)
	}
	pic := image.NewRGBA(box.Sub(box.Min))
	bg := image.White
	if col, err := inkColor(layer.info.Color); err == nil && int(col.R)+int(col.G)+int(col.B) > 480 {
		bg = image.Black
	}
	switch {
	case onImage:
		draw.Draw(pic, pic.Rect, source, box.Min, draw.Src)
	case layer.info.Stroke > 0:
		draw.Draw(pic, pic.Rect, image.NewUniform(color.Gray{Y: 176}), image.Point{}, draw.Src)
	default:
		draw.Draw(pic, pic.Rect, bg, image.Point{}, draw.Src)
	}
	draw.Draw(pic, layer.pixels.Rect.Sub(box.Min), layer.pixels, layer.pixels.Rect.Min, draw.Over)
	bitmap := ui.NewBitmap(pic)
	ui.Box().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Background(paper), s.Radius(2)).Draw(func(p *ui.Painter, r ui.Rect) {
		pad := float32(18)
		if compact {
			pad = 8
		}
		k := min((r.W-pad)/float32(box.Dx()), (r.H-pad)/float32(box.Dy()), 4)
		if k <= 0 {
			return
		}
		dst := ui.Rect{W: float32(box.Dx()) * k, H: float32(box.Dy()) * k}
		dst.X = r.X + (r.W-dst.W)/2
		dst.Y = r.Y + (r.H-dst.H)/2
		p.Image(bitmap, dst, ui.FillBox)
	})
}
