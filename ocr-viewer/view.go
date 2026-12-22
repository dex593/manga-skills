package main

import (
	"context"
	"fmt"
	"image"
	"path/filepath"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

func (a *app) view() {
	t := ui.LightTheme()
	t.Text = ink
	t.Accent = blue
	t.FontSize = 14
	ui.Current().SetTheme(t)
	ui.Shortcut(ui.Cmd, ui.KeyO, a.open)
	ui.Shortcut(0, ui.KeyF5, a.refresh)
	ui.Shortcut(0, ui.KeyLeft, func() { a.goTo(a.index.Peek() - 1) })
	ui.Shortcut(0, ui.KeyRight, func() { a.goTo(a.index.Peek() + 1) })
	ui.Shortcut(0, ui.KeyB, func() { toggle(a.frames) })
	ui.Shortcut(0, ui.KeyN, func() { toggle(a.numbers) })
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(white)).OnFileDrop(a.drop).Children(func() {
		ui.Row().Style(rail, s.Height(64), s.Padding(0, 20), s.Gap(12)).Children(func() {
			ui.Box().Style(s.Width(34), s.Height(34), s.Background(blue), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.TextColor(white)).Children(func() { icon(scan, 23) })
			ui.Text("OCR Viewer").Style(s.FontSize(18), s.FontWeight(s.Bold), s.NoWrap(true))
			ui.DynamicOn(a.doc.Get, func(c *chapter) {
				if c == nil {
					ui.Spacer()
					return
				}
				separator()
				ui.Icon(fileIcon).Style(s.Width(17), s.Height(17), s.TextColor(muted))
				ui.Text(filepath.Base(c.file)).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.TextColor(muted)).Tooltip(c.file)
				action(reloadIcon, "Tải lại · F5", a.refresh)
				ui.Button("").Label("Thư mục ảnh").Tooltip(c.dir).Style(control, s.Padding(8, 11), s.BorderColor(line), s.BorderWidth(1), s.Height(37)).OnClick(a.folder).Children(func() { icon(folderIcon, 17); ui.Text("Thư mục ảnh").Style(s.NoWrap(true)) })
				primary("Mở JSON / PSD", a.open)
			})
			ui.Button("Gemini ▾").Label("Cài đặt Gemini").Style(control, s.TextColor(blue), s.Background(lightBlue), s.Padding(8, 12), s.Height(37)).PopoverMenuButton(a.geminiMenu, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}})
		})
		ui.Show(func() bool { return a.problem.Get() != "" }, func() {
			ui.Row().Style(s.Background(s.Hex("#fff2e7")), s.TextColor(s.Hex("#9d3710")), s.Padding(7, 16), s.Gap(10)).Children(func() {
				ui.Text(a.problem).Style(s.Grow(1), s.MaxLines(3))
				action(closeIcon, "Đóng thông báo", func() { a.problem.Set("") })
			})
		})
		ui.DynamicOn(a.doc.Get, func(c *chapter) {
			if c == nil {
				a.welcome()
				return
			}
			ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				a.pages(c)
				ui.DynamicOn(a.index.Get, func(i int) { a.showPage(c, c.Pages[i]) })
			})
		})
	})
}

func (a *app) welcome() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Background(paper), s.Gap(16)).Children(func() {
		ui.Box().Style(s.Width(208), s.Height(132)).Draw(func(p *ui.Painter, r ui.Rect) {
			card := ui.Rect{X: r.X + 28, Y: r.Y + 10, W: 150, H: 108}
			p.Fill(card, white, 8)
			p.Border(card, line, 1, 8)
			for i := range 2 {
				x, y := card.X+18+float32(i)*32, card.Y+20+float32(i)*42
				p.Border(ui.Rect{X: x, Y: y, W: 85, H: 27}, blue, 1.7, 3)
				for j := range 2 {
					p.Fill(ui.Rect{X: x + 9, Y: y + 8 + float32(j)*8, W: 64 - float32(j)*17, H: 3}, s.Hex("#94a6c5"), 1.5)
				}
				badge(p, ui.Rect{X: x - 22, Y: y - 5, W: 21, H: 21}, strconv.Itoa(i+1), blue)
			}
			p.Icon(scan, ui.Rect{X: card.X + 116, Y: card.Y + 15, W: 22, H: 22}, muted)
		})
		ui.Text("Xem và sửa vùng chữ OCR").Style(s.FontSize(25), s.FontWeight(s.Bold))
		ui.Text("Kéo tệp *_regions.json hoặc PSD vào đây.").Style(s.TextColor(muted), s.FontSize(15))
		ui.Box().Style(s.Margin(6, 0)).Children(func() { primary("Mở JSON tọa độ", a.open) })
		ui.Text("Ctrl + O   ·   Hỗ trợ mở cả JSON và PSD").Style(small)
	})
}

func toggle(v *ui.Signal[bool]) { v.Set(!v.Peek()) }

func (a *app) pages(c *chapter) {
	ui.Column().Style(s.Width(216), s.BorderColor(line), s.BorderWidth(0, 1, 0, 0), s.NoShrink(true)).Children(func() {
		ui.Row().Style(rail).Children(func() {
			icon(photoIcon, 17)
			ui.Text("Danh sách ảnh").Style(titleStyle)
			ui.Spacer()
			count(len(c.Pages))
		})
		a.list = ui.List(c.Pages, func(p *page) int { return p.index }, func(p *page, _ ui.ListRow) {
			active := func() bool { return a.index.Get() == p.index }
			ui.Row().Label(p.Image).Style(s.Height(66), s.Margin(3, 9), s.Padding(6, 10), s.Radius(7), s.Gap(11),
				s.Cursor(s.CursorPointer), s.Hover(s.Background(hover)), s.When(active, s.Background(lightBlue))).OnClick(func() { a.goTo(p.index) }).Children(func() {
				thumbnail(c, p)
				ui.Column().Style(s.Grow(1), s.Gap(4), s.MinWidth(0)).Children(func() {
					ui.Text(p.Image).Style(s.SingleLine(true), s.FontWeight(s.Semibold), s.When(active, s.TextColor(blue))).Tooltip(p.Image)
					ui.Text(func() string {
						if v := a.current.Get(); v != nil {
							v.revision.Get()
						}
						if layers := len(p.edits) + len(p.letters); layers > 0 {
							return fmt.Sprintf("%d vùng · %d layer", len(p.boxes), layers)
						}
						return fmt.Sprintf("%d vùng", len(p.boxes))
					}).Style(small, s.SingleLine(true))
				})
			})
		}).RowHeight(72).Overscan(1).Label("Danh sách trang").Style(s.Grow(1), s.MinHeight(0))
		ui.Column().Style(s.BorderColor(line), s.BorderWidth(1, 0, 0, 0), s.Padding(12, 12), s.Gap(6)).Children(func() {
			if c.total > 0 {
				a.batchControls(c)
			}
			ui.Text(c.Chapter).Style(s.SingleLine(true), s.FontWeight(s.Semibold))
			ui.Textf("%d dòng OCR  ·  %d khung", len(c.Units), c.total).Style(small)
		})
	})
}

// Bound concurrent thumbnail decoding when the file list scrolls quickly.
var thumbSlot = make(chan struct{}, 1)

func thumbnail(c *chapter, p *page) {
	ui.Box().Style(s.Width(46), s.Height(52), s.Radius(4), s.Overflow(s.Clip), s.Background(paper), s.BorderWidth(1), s.BorderColor(line), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		thumb := ui.NewAsync(func() *page { return p }, func(ctx context.Context, item *page) (*ui.Bitmap, error) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case thumbSlot <- struct{}{}:
			}
			defer func() { <-thumbSlot }()
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			img, err := item.decode(c.dir)
			if err != nil {
				return nil, err
			}
			rect := img.Bounds()
			rect.Max.Y = min(rect.Max.Y, rect.Min.Y+rect.Dx()*2)
			k := min(88.0/float64(rect.Dx()), 100.0/float64(rect.Dy()))
			dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(rect.Dx())*k)), max(1, int(float64(rect.Dy())*k))))
			draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, rect, draw.Src, nil)
			return ui.NewBitmap(dst), nil
		})
		ui.Errored(func(err error, _ func()) { ui.Text("!").Tooltip(err.Error()).Style(s.TextColor(orange)) }, func() {
			ui.DynamicOn(thumb.Get, func(b *ui.Bitmap) { ui.Image(b).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill)) })
		})
	})
}

func (a *app) showPage(c *chapter, p *page) {
	ui.Errored(func(err error, _ func()) {
		ui.Column().Style(s.Grow(1), s.Padding(30), s.Gap(16), s.Align(s.Center), s.Justify(s.Center), s.Background(paper)).Children(func() {
			ui.Text("Không thể mở " + p.Image).Style(titleStyle)
			ui.Text(err.Error()).Style(s.TextColor(muted), s.MaxWidth(550))
			ui.Button("Chọn thư mục ảnh").OnClick(a.folder)
		})
	}, func() {
		ui.Loading(func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Background(paper)).Children(func() { ui.Text("Đang mở " + p.Image).Style(s.TextColor(muted)) })
		}, func() {
			frozen := *p
			frozen.edits = slices.Clone(p.edits)
			frozen.letters = slices.Clone(p.letters)
			data := ui.NewAsync(func() *page { return &frozen }, func(ctx context.Context, item *page) (*picture, error) {
				return loadPicture(ctx, item, c.dir)
			})
			ui.DynamicOn(data.Get, func(pic *picture) {
				v := newSheet(a, p, pic)
				a.current.Set(v)
				ui.OnCleanup(func() {
					if a.current.Peek() == v {
						a.current.Set(nil)
					}
					if v.cancel != nil {
						v.cancel()
					}
				})
				v.workspace(len(c.Pages))
				v.inspector()
			})
		})
	})
}

func (v *sheet) workspace(total int) {
	a := v.app
	p := v.page
	ui.Shortcut(ui.Cmd, ui.KeyZ, v.undo)
	for _, key := range []ui.Key{ui.KeyComma, ui.KeyLeft} {
		ui.Shortcut(ui.Ctrl|ui.Shift, key, func() { v.stepSize(-1) })
	}
	for _, key := range []ui.Key{ui.KeyPeriod, ui.KeyRight} {
		ui.Shortcut(ui.Ctrl|ui.Shift, key, func() { v.stepSize(1) })
	}
	ui.Shortcut(0, ui.KeyUp, func() { v.choose(v.selected.Peek()-1, true) })
	ui.Shortcut(0, ui.KeyDown, func() { v.choose(v.selected.Peek()+1, true) })
	ui.Shortcut(0, ui.KeyMinus, func() { v.zoomCenter(.8) })
	ui.Shortcut(0, ui.KeyEqual, func() { v.zoomCenter(1.25) })
	ui.Shortcut(0, ui.Key0, v.fit)
	ui.Shortcut(0, ui.Key1, v.actual)
	ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Row().Style(rail, s.Gap(3), s.Padding(0, 10)).Children(func() {
			action(prevIcon, "Ảnh trước · ←", func() { a.goTo(p.index - 1) }).Disabled(func() bool { return p.index == 0 || a.batchPage.Get() != 0 })
			ui.Textf("%d / %d", p.index+1, total).Style(s.NoWrap(true), s.FontWeight(s.Semibold), s.FontSize(13))
			action(nextIcon, "Ảnh sau · →", func() { a.goTo(p.index + 1) }).Disabled(func() bool { return p.index+1 == total || a.batchPage.Get() != 0 })
			ui.Spacer()
			action(minusIcon, "Thu nhỏ · −", func() { v.zoomCenter(.8) })
			ui.Button(func() string {
				m := v.cam.Get()
				if m.zoom == 0 {
					return "Vừa ảnh"
				}
				if m.zoom < 0 {
					return "Vừa ngang"
				}
				return fmt.Sprintf("%.0f%%", m.zoom*100)
			}).Label("100% · 1").Tooltip("Kích thước thật · 1").Style(control, s.Width(84), s.FontSize(13), s.FontWeight(s.Semibold)).OnClick(v.actual)
			action(plusIcon, "Phóng to · +", func() { v.zoomCenter(1.25) })
			action(fitIcon, "Vừa ảnh · 0", v.fit)
			action(widthIcon, "Vừa chiều ngang", v.fitWidth)
			ui.DynamicOn(v.revision.Get, func(_ int) {
				if len(v.edits) > 0 {
					action(undoIcon, "Hoàn tác", v.undo).Tooltip("Hoàn tác xóa chữ · Ctrl+Z").Disabled(v.busy)
				}
			})
			ui.Spacer()
			action(boxIcon, "Hiện hoặc ẩn khung · B", func() { toggle(a.frames) }).Style(s.When(a.frames, s.Background(lightBlue), s.TextColor(blue)))
			action(numIcon, "Hiện hoặc ẩn số · N", func() { toggle(a.numbers) }).Style(s.When(a.numbers, s.Background(lightBlue), s.TextColor(blue)))
		})
		v.progressPanel()
		v.canvas()
		ui.Row().Style(s.Padding(0, 14), s.Height(36), s.Gap(10), s.BorderColor(line), s.BorderWidth(1, 0, 0, 0), small).Children(func() {
			ui.Textf("%d × %d px", p.Width, p.Height).Style(s.NoWrap(true))
			ui.Text(v.position).Style(s.Grow(1), s.SingleLine(true), s.TextColor(blue))
			if v.doc.Peek().total > 0 {
				ui.DynamicOn(v.revision.Get, func(_ int) {
					file := v.doc.Peek().typesetFile
					if file != "" {
						action(closeIcon, "Gỡ bản dịch", v.removeTypeset).Tooltip("Gỡ bản dịch để sửa khung OCR · Giữ layer xóa").Disabled(v.busy)
						ui.Button("Đổi bản dịch").Label("Đổi bản dịch").Style(control, s.FontSize(13), s.Background(lightBlue), s.TextColor(blue)).Tooltip(file).Disabled(v.busy).OnClick(v.pickTypeset)
					} else {
						ui.Button("Thêm bản dịch").Label("Thêm bản dịch").Style(control, s.FontSize(13), s.Background(lightBlue), s.TextColor(blue), s.FontWeight(s.Semibold)).Tooltip("Nhập *_typeset.json do skill tạo").Disabled(v.busy).OnClick(v.pickTypeset)
					}
				})
			}
			ui.Button("Lưu PSD").Label("Lưu PSD").Style(control, s.TextColor(blue), s.FontWeight(s.Semibold)).Disabled(v.busy).OnClick(v.savePSD)
		})
	})
}
