package main

import (
	"fmt"
	"image"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (v *sheet) inspector() {
	ui.Column().IgnoreInput(v.switching).AccessHidden(v.switching).Style(s.Width(300), s.NoShrink(true), s.BorderWidth(0, 0, 0, 1), s.BorderColor(line)).Children(func() {
		ui.Row().Style(rail, s.Gap(3)).Children(func() {
			for i, label := range []string{"Vùng OCR", "Layer"} {
				stack := i == 1
				ui.Button(label).Label(label).Style(control, s.Background(bar), s.When(func() bool { return v.stackOpen.Get() == stack }, s.Background(field), s.TextColor(blue))).OnClick(func() {
					v.stackOpen.Set(stack)
					if !stack {
						v.activeLayer.Set(0)
					}
				})
			}
			ui.Spacer()
			ui.DynamicOn(v.revision.Get, func(_ int) {
				if v.doc.Peek().typesetFile == "" {
					return
				}
				eye, label := eyeIcon, "Ẩn toàn bộ bản dịch"
				if v.hideTranslations {
					eye, label = eyeOffIcon, "Hiện toàn bộ bản dịch"
				}
				action(eye, label, v.toggleTranslations).Style(s.TextColor(blue), s.Background(lightBlue)).Disabled(v.busy)
			})
			ui.DynamicOn(func() int {
				if v.stackOpen.Get() {
					v.revision.Get()
					return len(v.layerIDs())
				}
				return len(v.boxes)
			}, count)
			action(nextIcon, "Thu gọn layer · F7", func() { v.showLayers.Set(false) }).Style(s.Background(bar), s.Width(22))
		})
		ui.DynamicOn(v.stackOpen.Get, func(stack bool) {
			if stack {
				v.stackPanel()
				return
			}
			v.ocrPanel()
		})
	})
}

func (v *sheet) ocrPanel() {
	if len(v.boxes) == 0 {
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.TextColor(muted)).Children(func() { icon(boxIcon, 26); ui.Text("Trang này không có vùng chữ.") })
		return
	}
	available := ui.NewMemo(func() int {
		v.revision.Get()
		n := 0
		for i := range v.letters {
			if !v.letters[i].removed {
				n++
			}
		}
		return n
	})
	ui.DynamicOn(available.Get, func(total int) {
		if total == 0 {
			return
		}
		state := ui.NewSignal(ui.CheckOff)
		num := ui.NewMemo(func() int {
			n := 0
			for _, mark := range v.marked {
				if mark.Get() {
					n++
				}
			}
			return n
		})
		ui.Watch(num.Get, func(n, _ int) {
			switch n {
			case 0:
				state.Set(ui.CheckOff)
			case total:
				state.Set(ui.CheckOn)
			default:
				state.Set(ui.CheckMixed)
			}
		})
		ui.Row().Style(s.Align(s.Center), s.Padding(4, 10), s.Gap(6), s.FontSize(13), s.Background(paper)).Children(func() {
			ui.CheckboxState(state, "Chọn cả trang").OnChange(func() {
				v.anchor = 0
				on := state.Peek() == ui.CheckOn
				for j, mark := range v.marked {
					mark.Set(on && v.hasLayer(-j-1))
				}
			})
			ui.Text(func() string { return fmt.Sprintf("%d / %d", num.Get(), total) }).Style(small)
			ui.Spacer()
			for _, step := range []int{-1, 1} {
				text, label := "A−", "Giảm 1 pt · Ctrl+Shift+< hoặc ←"
				if step > 0 {
					text, label = "A+", "Tăng 1 pt · Ctrl+Shift+> hoặc →"
				}
				ui.Button(text).Label(label).Tooltip(label).Style(control, s.Width(34), s.Height(27), s.Padding(3), s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(blue)).OnClick(func() { v.stepSize(step) })
			}
		})
	})
	ui.ScrollView().Label("Thứ tự đọc và layer").Style(s.Grow(1), s.MinHeight(0), s.Padding(0, 0, 5, 0), s.Gap(0)).Children(func() {
		layers := ui.NewMemoFunc(func() map[string][]int {
			v.revision.Get()
			byRegion := make(map[string][]int)
			for index := range v.edits {
				id := v.layerRegion(index + 1)
				if id == "" {
					continue
				}
				byRegion[id] = append(byRegion[id], index)
			}
			return byRegion
		}, nil)
		for i, b := range v.boxes {
			active := func() bool { return v.selected.Get() == i }
			over := func() bool { return v.canvasHit.Get().region == b.id }
			folded := ui.NewSignal(false)
			ui.Row().Ref(&v.rows[i]).Label("Vùng "+b.id).Style(s.Align(s.Start), s.Padding(7, 10), s.Gap(9), s.BorderWidth(0, 0, 1, 3), s.BorderColor(bar), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(field)), s.When(v.marked[i], s.Background(lightBlue)), s.When(active, s.Background(hover), s.BorderColor(orange), s.BorderWidth(0, 0, 0, 3)), s.When(over, s.Background(lightBlue), s.BorderColor(blue))).OnClick(func() {
				add := ui.Current().Modifiers()&ui.Shift != 0
				v.selectRegion(i, true, add)
				if !add {
					ui.Current().WriteClipboard(b.text)
					ui.Current().Toast("Đã chép lời gốc vùng " + b.id)
				}
			}).Children(func() {
				ui.Text(b.id).Style(s.Background(paper), s.TextColor(blue), s.FontWeight(s.Semibold), s.FontSize(12), s.MinWidth(23), s.TextAlign(s.Center), s.Padding(3, 5), s.Radius(2), s.When(active, s.Background(frameOrange), s.TextColor(white)))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(b.text).Style(s.FontSize(13), s.MaxLines(4), s.When(active, s.TextColor(white))).Tooltip(b.text + "\nBấm để sao chép · Shift + bấm để chọn nhiều vùng")
					clue := fmt.Sprintf("Dòng %d", b.line)
					if b.parts > 1 {
						clue = fmt.Sprintf("Ảnh %s  ·  Dòng %d  ·  Mảnh %d/%d", b.source, b.line, b.part, b.parts)
					}
					ui.Text(clue).Style(small, s.When(active, s.TextColor(ink)))
				})
				ui.Dynamic(func() {
					if len(layers.Get()[b.id]) != 0 || v.hasLayer(-i-1) {
						ui.DynamicOn(folded.Get, func(closed bool) {
							pic, label := downIcon, "Thu gọn layer vùng "
							if closed {
								pic, label = nextIcon, "Mở layer vùng "
							}
							action(pic, label+b.id, func() { toggle(folded) }).Style(s.Padding(4), s.Width(26), s.Height(26), s.Background(s.RGBA(0, 0, 0, 0)))
						})
					}
				})
			})
			ui.Dynamic(func() {
				indices := layers.Get()[b.id]
				if len(indices) > 0 || v.hasLayer(-i-1) {
					ui.Show(func() bool { return !folded.Get() }, func() { v.layerRows(i, indices) })
				}
			})
		}
	})
	v.rows[v.selected.Peek()].ScrollIntoView(ui.ScrollIntoViewOptions{})
	ui.Watch(v.canvasHit.Get, func(hit, _ layerHit) {
		if hit.region == "" {
			return
		}
		if i := v.regionIndex(hit.region); i >= 0 && v.rows[i].Valid() {
			v.rows[i].ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	})
	ui.DynamicOn(v.revision.Get, func(_ int) { ui.DynamicOn(v.selected.Get, v.detail) })
}

func (v *sheet) layerRows(i int, indices []int) {
	ui.Column().Style(s.Padding(0, 10, 0, 24), s.BorderColor(bar), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		for n, index := range indices {
			layer := v.edits[index]
			kind := "Đơn sắc"
			if strings.HasPrefix(layer.name, "Gemini ") {
				kind = "Gemini"
			}
			tint := layerGroups[v.layerGroup(index+1)].tint
			eye, verb, state, color := eyeIcon, "Ẩn", "", tint
			if layer.hidden {
				eye, verb, state, color = eyeOffIcon, "Hiện", "Đã ẩn", muted
			}
			label := fmt.Sprintf("%s layer %d vùng %s", verb, n+1, v.boxes[i].id)
			v.layerRow(ui.Row(), index+1).Style(s.Height(33), s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(16), s.Height(33)).Draw(func(p *ui.Painter, r ui.Rect) {
					h := r.H
					if n == len(indices)-1 && len(v.letters) == 0 {
						h = r.H / 2
					}
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 1.5, H: h}, s.Hex("#727272"), 0)
					p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H/2 - 1, W: r.W, H: 1.5}, s.Hex("#727272"), 0)
				})
				ui.Button("").Label(label).Tooltip(label).Style(control, s.Grow(1), s.Height(28), s.Padding(4, 6), s.Background(panel), s.TextColor(color), s.FontSize(12), s.When(func() bool { return v.canvasHit.Get().id == index+1 }, s.Background(panel.Mix(tint, .35)), s.TextColor(white))).
					Disabled(v.busy).DimDisabled(false).OnClick(func() {
					v.choose(i, false)
					v.toggleLayer(index)
				}).Children(func() {
					icon(eye, 16)
					ui.Textf("Layer %d · %s", n+1, kind).Style(s.FontWeight(s.Semibold))
					ui.Spacer()
					ui.Text(state)
				})
			})
		}
		if v.hasLayer(-i - 1) {
			v.captionRow(i)
		}
	})
}

func (v *sheet) captionRow(i int) {
	c := &v.letters[i]
	t := &c.info
	eye, verb, fg, bg := eyeIcon, "Ẩn", s.Hex("#a4e4d6"), s.Hex("#293c39")
	if c.hidden {
		eye, verb, fg, bg = eyeOffIcon, "Hiện", muted, paper
	}
	label := verb + " bản dịch vùng " + v.boxes[i].id
	chamber, _ := t.chamber(image.Rect(0, 0, v.Width, v.Height))
	hint := fmt.Sprintf("%s\n%s · %s · %g pt (%g px)\n%s · %d px/dòng · viền %d px\nKhung chữ %v · Khoang dàn %v", strings.Join(t.Lines, "\n"), t.Preset.Name, t.Preset.Font, t.SizePT, t.SizePX, t.Align, t.Leading, t.Stroke, t.Box, rectValues(chamber))
	v.layerRow(ui.Row(), -i-1).Style(s.Gap(5), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(16), s.Height(48)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 1.5, H: r.H / 2}, s.Hex("#727272"), 0)
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H/2 - 1, W: r.W, H: 1.5}, s.Hex("#727272"), 0)
		})
		action(eye, label, func() {
			c.hidden = !c.hidden
			v.typeDirty = true
			v.choose(i, false)
			v.refreshPixels()
		}).Disabled(v.busy).Style(s.Width(29), s.Height(36), s.Padding(4), s.TextColor(fg))
		ui.Button("").Label("Sửa bản dịch vùng "+v.boxes[i].id).Tooltip("Sửa lời và kiểu chữ · F2\n"+hint).Style(control, s.Grow(1), s.MinWidth(0), s.Height(42), s.Padding(4, 7), s.Background(bg), s.TextColor(fg), s.When(func() bool { return v.canvasHit.Get().id == -i-1 }, s.Background(panel.Mix(layerGroups[0].tint, .35)), s.TextColor(white))).
			Disabled(v.busy).DimDisabled(false).OnClick(func() {
			if ui.Current().Modifiers()&ui.Shift != 0 {
				v.selectRegion(i, true, true)
				return
			}
			v.choose(i, false)
			v.openCaption(i, false)
		}).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(t.Text).Style(s.SingleLine(true), s.FontSize(13), s.FontWeight(s.Semibold))
				ui.Textf("%g pt · %s", t.SizePT, t.Preset.Name).Style(s.SingleLine(true), s.FontSize(12))
			})
			icon(pencilIcon, 15)
		})
		ui.Checkbox(v.marked[i], "").Label("Chọn vùng " + v.boxes[i].id).Tooltip("Chọn để sửa kiểu chữ hàng loạt").OnChange(func() { v.anchor = 0 })
	})
}

func (v *sheet) detail(i int) {
	b := v.boxes[i]
	classified, classifyErr := v.classify(i)
	windowSize := ui.Current().Size()
	ui.Column().Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(line), s.Padding(0, 12, 10, 12), s.Gap(6)).Children(func() {
		if !v.hasLayer(-i - 1) {
			rect := b.rect
			coords := fmt.Sprintf("[%d, %d, %d, %d]", rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y)
			ui.Row().Style(s.Height(34), s.Gap(6)).Children(func() {
				icon(orderIcon, 15)
				ui.Text("Vùng " + b.id).Style(titleStyle)
				ui.Spacer()
				ui.Textf("%d × %d px", rect.Dx(), rect.Dy()).Style(small)
				action(fitIcon, "Phóng tới vùng", func() { v.inspect(i) })
			})
			ui.Box().Label("Ảnh cắt chính xác").Tooltip("Phóng tới vùng").OnClick(func() { v.inspect(i) }).Style(s.Height(86), s.When(func() bool { return windowSize.Get().Height < 700 }, s.Height(62)), s.Background(paper), s.Cursor(s.CursorPointer), s.BorderWidth(1), s.BorderColor(line), s.Hover(s.BorderColor(blue))).Draw(func(p *ui.Painter, r ui.Rect) {
				v.crop(p, r, rect)
			})
			ui.Row().Style(s.Gap(4)).Children(func() {
				for j, val := range []int{rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y} {
					ui.Column().Style(s.Width(0), s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text([]string{"X₀", "Y₀", "X₁", "Y₁"}[j]).Style(small)
						ui.Textf("%d", val).Style(s.FontSize(12), s.Background(paper), s.Padding(3, 4), s.Radius(2), s.SingleLine(true))
					})
				}
				action(copyIcon, "Sao chép tọa độ", func() {
					ui.Current().WriteClipboard(coords)
					ui.Current().Toast("Đã sao chép " + coords)
				})
			})
		}
		switch {
		case v.hasLayer(-i - 1):
			ui.Row().Style(s.Gap(6), s.Margin(9, 0, 0, 0), s.Align(s.Center)).Children(func() {
				ui.Button("Sửa thoại").Label("Sửa thoại").Tooltip("Sửa lời, kiểu chữ và bo thoại · F2").Style(control, s.FontSize(13), s.Height(32), s.Width(101), s.TextColor(blue), s.Background(lightBlue)).Disabled(v.busy).OnClick(func() { v.openCaption(i, false) })
				ui.Button("").Label("Sửa hàng loạt").Style(control, s.Height(32), s.Grow(1), s.FontSize(13), s.Background(lightBlue), s.TextColor(blue)).Disabled(v.busy).OnClick(func() { v.openCaption(i, true) }).Children(func() {
					ui.Text(func() string {
						n := 0
						for _, m := range v.marked {
							if m.Get() {
								n++
							}
						}
						if n > 0 {
							return fmt.Sprintf("Sửa hàng loạt (%d)", n)
						}
						return "Sửa hàng loạt"
					})
				})
			})
		case classifyErr != nil:
			ui.Text("Loại vùng: chưa xác định").Style(small).Tooltip(classifyErr.Error())
		case classified.Kind == regionBlank:
			ui.Text("Đã sạch hoặc không thấy nét chữ").Style(small)
		case classified.art != nil && classified.BorderDominant == 0:
			ui.Text("Còn phần nền phức tạp").Style(small)
		default:
			kind := map[regionKind]string{regionSimple: "Đơn sắc", regionMixed: "Hỗn hợp", regionComplex: "Phức tạp"}[classified.Kind]
			ui.Textf("%s  ·  nền trội %.0f%%  ·  biên %.0f%%", kind, classified.BorderDominant*100, classified.EdgeDensity*100).Style(small)
		}
		ui.DynamicOn(v.busy.Get, func(busy bool) {
			button := func(label string, fn func()) ui.Element {
				return ui.Button(label).Label(label).Style(control, s.Width(0), s.Grow(1), s.FontSize(13), s.Background(field)).DimDisabled(false).OnClick(fn)
			}
			ui.Row().Style(s.Gap(6)).Children(func() {
				button("Xóa đơn sắc", v.removeSelected).Disabled(busy || classifyErr != nil || classified.paint == nil).Tooltip("Chỉ xóa phần nền trơn của vùng đang chọn")
				button("Gửi Gemini", v.geminiSelected).Disabled(busy || classifyErr != nil || classified.Kind == regionBlank).Tooltip("Dùng phiên đã đăng nhập trong Chrome, ghép lại theo mask cục bộ")
			})
			ui.Row().Style(s.Gap(6)).Children(func() {
				ui.Button("Xóa đơn sắc cả trang").Label("Xóa đơn sắc cả trang").Style(control, s.Grow(1), s.FontSize(13), s.TextColor(ink), s.Background(field)).Disabled(busy).DimDisabled(false).OnClick(v.removePage)
				action(importIcon, "Nhập ảnh đã xóa chữ", v.importResult).Tooltip("Nhập ảnh đã xóa chữ cho vùng đang chọn").Style(s.Width(34), s.Background(field)).Disabled(busy).DimDisabled(false)
			})
			ui.Button("Gửi Gemini · Nền phức tạp cả trang").Label("Gửi vùng phức tạp cả trang").Tooltip("Ghép các vùng phức tạp trên trang thành một ảnh rồi gửi Gemini một lần").Style(secondary, s.Width(s.Fill), s.Height(30), s.FontSize(13)).Disabled(busy).DimDisabled(false).OnClick(v.geminiPage)
		})
	})
}

func (v *sheet) crop(p *ui.Painter, r ui.Rect, rect image.Rectangle) {
	k := min((r.W-16)/float32(rect.Dx()), (r.H-16)/float32(rect.Dy()), 8)
	dst := ui.Rect{W: float32(rect.Dx()) * k, H: float32(rect.Dy()) * k}
	dst.X = r.X + (r.W-dst.W)/2
	dst.Y = r.Y + (r.H-dst.H)/2
	p.Clip(dst, 0, func() {
		p.Fill(dst, white, 0)
		v.pic.draw(p, dst, projection{dst.X - float32(rect.Min.X)*k, dst.Y - float32(rect.Min.Y)*k, k})
	})
}
