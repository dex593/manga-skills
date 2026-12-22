package main

import (
	"fmt"
	"image"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (v *sheet) inspector() {
	ui.DialogFor(v.editSlot, v.captionEditor)
	ui.Shortcut(0, ui.KeyF2, func() { v.openCaption(v.selected.Peek(), false) })
	ui.Column().Style(s.Width(294), s.NoShrink(true), s.BorderWidth(0, 0, 0, 1), s.BorderColor(line)).Children(func() {
		ui.Row().Style(rail).Children(func() {
			icon(orderIcon, 18)
			ui.Text("Thứ tự đọc và layer").Style(titleStyle)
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
			count(len(v.boxes))
		})
		if len(v.boxes) == 0 {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.TextColor(muted)).Children(func() { icon(boxIcon, 26); ui.Text("Trang này không có vùng chữ.") })
			return
		}
		ui.Show(func() bool { v.revision.Get(); return len(v.letters) > 0 }, func() {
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
				case len(v.marked):
					state.Set(ui.CheckOn)
				default:
					state.Set(ui.CheckMixed)
				}
			})
			ui.Row().Style(s.Align(s.Center), s.Padding(6, 12), s.Gap(6), s.FontSize(13), s.Background(paper)).Children(func() {
				ui.CheckboxState(state, "Chọn cả trang").OnChange(func() {
					v.anchor = 0
					on := state.Peek() == ui.CheckOn
					for _, mark := range v.marked {
						mark.Set(on)
					}
				})
				ui.Text(func() string { return fmt.Sprintf("%d / %d", num.Get(), len(v.marked)) }).Style(small)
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
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Padding(8, 9), s.Gap(4)).Children(func() {
			layers := ui.NewMemoFunc(func() map[string][]int {
				v.revision.Get()
				byRegion := make(map[string][]int)
				for index, layer := range v.edits {
					_, id, _ := strings.Cut(layer.name, " ")
					byRegion[id] = append(byRegion[id], index)
				}
				return byRegion
			}, nil)
			for i, b := range v.boxes {
				active := func() bool { return v.selected.Get() == i }
				folded := ui.NewSignal(false)
				ui.Row().Ref(&v.rows[i]).Label("Vùng "+b.id).Style(s.Align(s.Start), s.Padding(9, 10), s.Gap(9), s.Radius(7), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(hover)), s.When(active, s.Background(s.Hex("#fff3ec"))), s.When(v.marked[i], s.Background(lightBlue))).OnClick(func() {
					add := ui.Current().Modifiers()&ui.Shift != 0
					v.selectRegion(i, true, add)
					if !add {
						ui.Current().WriteClipboard(b.text)
						ui.Current().Toast("Đã chép lời gốc vùng " + b.id)
					}
				}).Children(func() {
					ui.Text(b.id).Style(s.Background(lightBlue), s.TextColor(blue), s.FontWeight(s.Semibold), s.FontSize(12), s.MinWidth(23), s.TextAlign(s.Center), s.Padding(4, 5), s.Radius(5), s.When(active, s.Background(orange), s.TextColor(white)))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
						ui.Text(b.text).Style(s.FontSize(14), s.MaxLines(4)).Tooltip(b.text + "\nBấm để sao chép · Shift + bấm để chọn nhiều vùng")
						clue := fmt.Sprintf("Dòng %d", b.line)
						if b.parts > 1 {
							clue = fmt.Sprintf("Ảnh %s  ·  Dòng %d  ·  Mảnh %d/%d", b.source, b.line, b.part, b.parts)
						}
						ui.Text(clue).Style(small)
					})
					ui.Dynamic(func() {
						if len(layers.Get()[b.id]) != 0 || len(v.letters) > 0 {
							ui.DynamicOn(folded.Get, func(closed bool) {
								pic, label := downIcon, "Thu gọn layer vùng "
								if closed {
									pic, label = nextIcon, "Mở layer vùng "
								}
								action(pic, label+b.id, func() { toggle(folded) }).Style(s.Padding(4), s.Width(26), s.Height(26))
							})
						}
					})
				})
				ui.Dynamic(func() {
					indices := layers.Get()[b.id]
					if len(indices) > 0 || len(v.letters) > 0 {
						ui.Show(func() bool { return !folded.Get() }, func() { v.layerRows(i, indices) })
					}
				})
			}
		})
		ui.DynamicOn(v.revision.Get, func(_ int) { ui.DynamicOn(v.selected.Get, v.detail) })
	})
}

func (v *sheet) layerRows(i int, indices []int) {
	ui.Column().Style(s.Padding(0, 5, 0, 21)).Children(func() {
		for n, index := range indices {
			layer := v.edits[index]
			kind := "Đơn sắc"
			if strings.HasPrefix(layer.name, "Gemini ") {
				kind = "Gemini"
			}
			eye, verb, state, color := eyeIcon, "Ẩn", "", blue
			if layer.hidden {
				eye, verb, state, color = eyeOffIcon, "Hiện", "Đã ẩn", muted
			}
			label := fmt.Sprintf("%s layer %d vùng %s", verb, n+1, v.boxes[i].id)
			ui.Row().Style(s.Height(33), s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(16), s.Height(33)).Draw(func(p *ui.Painter, r ui.Rect) {
					h := r.H
					if n == len(indices)-1 && len(v.letters) == 0 {
						h = r.H / 2
					}
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 1.5, H: h}, s.Hex("#afc2df"), 0)
					p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H/2 - 1, W: r.W, H: 1.5}, s.Hex("#afc2df"), 0)
				})
				ui.Button("").Label(label).Tooltip(label).Style(control, s.Grow(1), s.Height(30), s.Padding(5, 8), s.Background(paper), s.TextColor(color), s.FontSize(12)).
					Disabled(v.busy).DimDisabled(false).OnClick(func() {
					v.choose(i, true)
					v.toggleLayer(index)
				}).Children(func() {
					icon(eye, 16)
					ui.Textf("Layer %d · %s", n+1, kind).Style(s.FontWeight(s.Semibold))
					ui.Spacer()
					ui.Text(state)
				})
			})
		}
		if len(v.letters) > 0 {
			v.captionRow(i)
		}
	})
}

func (v *sheet) captionRow(i int) {
	c := &v.letters[i]
	t := &c.info
	eye, verb, fg, bg := eyeIcon, "Ẩn", s.Hex("#085f52"), s.Hex("#e5f6f1")
	if c.hidden {
		eye, verb, fg, bg = eyeOffIcon, "Hiện", muted, paper
	}
	label := verb + " bản dịch vùng " + v.boxes[i].id
	chamber, _ := t.chamber(image.Rect(0, 0, v.Width, v.Height))
	hint := fmt.Sprintf("%s\n%s · %s · %g pt (%g px)\n%s · %d px/dòng · viền %d px\nKhung chữ %v · Khoang dàn %v", strings.Join(t.Lines, "\n"), t.Preset.Name, t.Preset.Font, t.SizePT, t.SizePX, t.Align, t.Leading, t.Stroke, t.Box, rectValues(chamber))
	ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(16), s.Height(48)).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 1.5, H: r.H / 2}, s.Hex("#afc2df"), 0)
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H/2 - 1, W: r.W, H: 1.5}, s.Hex("#afc2df"), 0)
		})
		action(eye, label, func() {
			c.hidden = !c.hidden
			v.typeDirty = true
			v.choose(i, true)
			v.refreshPixels()
		}).Disabled(v.busy).Style(s.Width(29), s.Height(36), s.Padding(4), s.TextColor(fg))
		ui.Button("").Label("Sửa bản dịch vùng "+v.boxes[i].id).Tooltip("Sửa lời và kiểu chữ · F2\n"+hint).Style(control, s.Grow(1), s.MinWidth(0), s.Height(46), s.Padding(5, 8), s.Background(bg), s.TextColor(fg)).
			Disabled(v.busy).DimDisabled(false).OnClick(func() {
			if ui.Current().Modifiers()&ui.Shift != 0 {
				v.selectRegion(i, true, true)
				return
			}
			v.choose(i, true)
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
	ui.Column().Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(line), s.Padding(10, 16, 12, 16), s.Gap(8)).Children(func() {
		if len(v.letters) == 0 {
			rect := b.rect
			coords := fmt.Sprintf("[%d, %d, %d, %d]", rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y)
			ui.Row().Style(s.Gap(5)).Children(func() {
				ui.Text("Vùng " + b.id).Style(titleStyle)
				ui.Spacer()
				ui.Textf("%d × %d px", rect.Dx(), rect.Dy()).Style(small)
				action(fitIcon, "Phóng tới vùng", func() { v.inspect(i) })
			})
			ui.Box().Label("Ảnh cắt chính xác").Tooltip("Phóng tới vùng").OnClick(func() { v.inspect(i) }).Style(s.Height(94), s.Background(paper), s.Cursor(s.CursorPointer), s.BorderWidth(1), s.BorderColor(line), s.Radius(6)).Draw(func(p *ui.Painter, r ui.Rect) {
				v.crop(p, r, rect)
			})
			ui.Row().Style(s.Gap(4)).Children(func() {
				for j, val := range []int{rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y} {
					ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
						ui.Text([]string{"X₀", "Y₀", "X₁", "Y₁"}[j]).Style(small)
						ui.Textf("%d", val).Style(s.FontWeight(s.Semibold), s.FontSize(14))
					})
				}
				action(copyIcon, "Sao chép tọa độ", func() {
					ui.Current().WriteClipboard(coords)
					ui.Current().Toast("Đã sao chép " + coords)
				})
			})
		}
		switch {
		case len(v.letters) > 0:
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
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
				return ui.Button(label).Label(label).Style(control, s.Width(126), s.FontSize(13), s.Background(paper)).DimDisabled(false).OnClick(fn)
			}
			ui.Row().Style(s.Gap(6)).Children(func() {
				button("Xóa đơn sắc", v.removeSelected).Disabled(busy || classifyErr != nil || classified.paint == nil).Tooltip("Chỉ xóa phần nền trơn của vùng đang chọn")
				button("Gửi Gemini", v.geminiSelected).Disabled(busy || classifyErr != nil || classified.Kind == regionBlank).Tooltip("Dùng phiên đã đăng nhập trong Chrome, ghép lại theo mask cục bộ").Style(s.Background(lightBlue), s.TextColor(blue))
			})
			ui.Row().Style(s.Gap(6)).Children(func() {
				ui.Button("Xóa đơn sắc cả trang").Label("Xóa đơn sắc cả trang").Style(control, s.Grow(1), s.FontSize(13), s.TextColor(blue), s.Background(lightBlue)).Disabled(busy).DimDisabled(false).OnClick(v.removePage)
				ui.Button("↓").Label("Nhập ảnh đã xóa chữ").Tooltip("Nhập ảnh đã xóa chữ cho vùng đang chọn").Style(control, s.Width(34)).Disabled(busy).DimDisabled(false).OnClick(v.importResult)
			})
			ui.Button("Gửi Gemini · Nền phức tạp cả trang").Label("Gửi vùng phức tạp cả trang").Tooltip("Ghép các vùng phức tạp trên trang thành một ảnh rồi gửi Gemini một lần").Style(solid, s.Width(s.Fill), s.FontSize(13)).Disabled(busy).DimDisabled(false).OnClick(v.geminiPage)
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
