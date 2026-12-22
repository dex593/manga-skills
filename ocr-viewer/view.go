package main

import (
	"context"
	"fmt"
	"image"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

func (a *app) view() {
	t := ui.DarkTheme()
	t.Background, t.Surface, t.SurfaceHover, t.SurfacePressed = panel, paper, hover, line
	t.Text, t.TextMuted, t.Border, t.BorderStrong = ink, muted, s.Hex("#555555"), s.Hex("#919191")
	t.Accent, t.AccentHover, t.Focus, t.Selection = accent, accentHover, blue, lightBlue
	t.Inverse, t.InverseText = s.Hex("#111111"), ink
	t.FontSize, t.Radius, t.Spacing = 13, 3, 3
	ui.Current().SetTheme(t)
	ui.Shortcut(ui.Cmd, ui.KeyO, a.open)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyO, a.openFolder)
	ui.Shortcut(ui.Cmd, ui.KeyW, a.closeCurrent)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyW, a.closeAll)
	ui.Shortcut(0, ui.KeyF5, a.refresh)
	for key, delta := range map[ui.Key]image.Point{
		ui.KeyLeft: {-1, 0}, ui.KeyRight: {1, 0}, ui.KeyUp: {0, -1}, ui.KeyDown: {0, 1},
	} {
		ui.Shortcut(0, key, func() { a.arrow(delta) })
		ui.Shortcut(ui.Shift, key, func() { a.arrow(delta.Mul(10)) })
	}
	ui.Shortcut(ui.Cmd, ui.KeyH, func() { toggle(a.frames) })
	ui.Shortcut(0, ui.KeyN, func() { toggle(a.numbers) })
	ui.Shortcut(0, ui.KeyF6, func() { toggle(a.showPages) })
	ui.Shortcut(0, ui.KeyF7, func() { toggle(a.showLayers) })
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(panel)).OnFileDrop(a.drop).Children(func() {
		a.menuBar()
		a.folderLoader()
		ui.Show(func() bool { return a.problem.Get() != "" }, func() {
			ui.Row().Style(s.Background(s.Hex("#502f21")), s.TextColor(s.Hex("#ffdbbc")), s.Padding(4, 12), s.Gap(10)).Children(func() {
				ui.Text(a.problem).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(3)).Tooltip(a.problem)
				action(closeIcon, "Đóng thông báo", func() { a.problem.Set("") }).Style(s.Background(s.Hex("#502f21")))
			})
		})
		ui.DynamicOn(a.doc.Get, func(c *chapter) {
			if c == nil {
				a.welcome()
				return
			}
			hasPage := func() bool { return a.current.Get() != nil }
			ui.Show(hasPage, a.options)
			ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				ui.Show(hasPage, a.tools)
				ui.Show(a.showPages, func() { a.pages(c) })
				ui.Errored(func(err error, retry func()) { a.pageError(c, err, retry) }, func() { a.showPage(c) })
			})
		})
	})
}

func (a *app) welcome() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Background(paper), s.Gap(14)).Children(func() {
		ui.Box().Style(s.Width(208), s.Height(132)).Draw(func(p *ui.Painter, r ui.Rect) {
			card := ui.Rect{X: r.X + 30, Y: r.Y + 9, W: 148, H: 110}
			p.Fill(card, panel, 2)
			p.Border(card, hover, 1, 2)
			for i := range 2 {
				x, y := card.X+18+float32(i)*32, card.Y+21+float32(i)*42
				rect := ui.Rect{X: x, Y: y, W: 85, H: 27}
				col := muted
				if i == 0 {
					col = blue
					drawResizeHandles(p, rect, col)
				}
				p.Border(rect, col, 1, 0)
				for j := range 2 {
					p.Fill(ui.Rect{X: x + 9, Y: y + 8 + float32(j)*8, W: 64 - float32(j)*17, H: 3}, col, 1)
				}
			}
			p.Icon(moveIcon, ui.Rect{X: card.X + 117, Y: card.Y + 13, W: 20, H: 20}, blue)
		})
		ui.Text("Mở ảnh hoặc chương truyện").Style(s.FontSize(24), s.FontWeight(s.Semibold))
		ui.Text("Kéo thư mục ảnh, ảnh, PSD, dự án .afang hoặc *_regions.json vào đây").Style(s.TextColor(muted), s.FontSize(14))
		ui.Row().Style(s.Margin(10, 0), s.Gap(12)).Children(func() {
			ui.Button("").Label("Mở JSON tọa độ").Tooltip("Mở ảnh, JSON, PSD hoặc .afang · Ctrl+O").Style(solid, s.Height(36), s.Padding(6, 18), s.Radius(4)).OnClick(a.open).Children(func() {
				icon(fileIcon, 18)
				ui.Text("Mở tệp").Style(s.NoWrap(true))
			})
			ui.Button("").Label("Mở thư mục ảnh").Tooltip("Mở thư mục ảnh · Ctrl+Shift+O").Style(secondary, s.Height(36), s.Padding(6, 18), s.Radius(4)).OnClick(a.openFolder).Children(func() {
				icon(folderIcon, 18)
				ui.Text("Mở thư mục ảnh").Style(s.NoWrap(true))
			})
		})
		ui.Text("Ctrl + O   Mở tệp          Ctrl + Shift + O   Mở thư mục ảnh").Style(small)
	})
}

func toggle(v *ui.Signal[bool]) { v.Set(!v.Peek()) }

func (a *app) pages(c *chapter) {
	ui.OnCleanup(func() { a.list = nil })
	ui.Column().Style(s.Width(202), s.BorderColor(line), s.BorderWidth(0, 1, 0, 0), s.NoShrink(true)).Children(func() {
		ui.Row().Style(rail).Children(func() {
			icon(photoIcon, 16)
			ui.Text("Danh sách ảnh").Style(titleStyle)
			count(len(c.Pages))
			ui.Spacer()
			action(prevIcon, "Thu gọn danh sách ảnh · F6", func() { a.showPages.Set(false) }).Style(s.Background(bar), s.Width(22))
		})
		a.list = ui.List(c.Pages, func(p *page) int { return p.index }, func(p *page, _ ui.ListRow) {
			active := func() bool { return a.index.Get() == p.index }
			ui.Row().Label(p.Image).Style(s.Height(62), s.Padding(5, 9), s.Gap(10), s.BorderWidth(0, 0, 1, 3), s.BorderColor(bar),
				s.Cursor(s.CursorPointer), s.Hover(s.Background(field)), s.When(active, s.Background(hover), s.BorderColor(blue), s.BorderWidth(0, 0, 0, 3))).OnClick(func() { a.goTo(p.index) }).Children(func() {
				thumbnail(c, p)
				ui.Column().Style(s.Grow(1), s.Gap(4), s.MinWidth(0)).Children(func() {
					ui.Text(p.Image).Style(s.SingleLine(true), s.FontWeight(s.Semibold), s.When(active, s.TextColor(white))).Tooltip(p.Image)
					ui.Text(func() string {
						if v := a.current.Get(); v != nil {
							v.revision.Get()
						}
						if layers := len(p.layerIDs()); layers > 0 {
							if c.total == 0 {
								return fmt.Sprintf("%d layer", layers)
							}
							return fmt.Sprintf("%d vùng · %d layer", len(p.boxes), layers)
						}
						if c.total == 0 {
							return fmt.Sprintf("%d × %d px", p.Width, p.Height)
						}
						return fmt.Sprintf("%d vùng", len(p.boxes))
					}).Style(small, s.SingleLine(true), s.When(active, s.TextColor(ink)))
				})
			})
		}).RowHeight(62).Overscan(1).Label("Danh sách trang").Style(s.Grow(1), s.MinHeight(0))
		a.list.ScrollTo(a.index.Peek(), s.Start)
		ui.Column().Style(s.BorderColor(line), s.BorderWidth(1, 0, 0, 0), s.Padding(10), s.Gap(5)).Children(func() {
			ui.Text(c.Chapter).Style(s.SingleLine(true), s.FontWeight(s.Semibold)).Tooltip(c.Chapter)
			if c.total == 0 {
				ui.Textf("%d ảnh", len(c.Pages)).Style(small)
			} else {
				ui.Textf("%d dòng OCR  ·  %d khung", len(c.Units), c.total).Style(small)
			}
			a.batchControls(c)
		})
	})
}

// Bound concurrent thumbnail decoding when the file list scrolls quickly.
var thumbSlot = make(chan struct{}, 1)

func thumbnail(c *chapter, p *page) {
	ui.Box().Style(s.Width(46), s.Height(50), s.Radius(1), s.Overflow(s.Clip), s.Background(paper), s.BorderWidth(1), s.BorderColor(line), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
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

type pageLoad struct {
	index int
	pic   *picture
	err   error
}

func (a *app) pageError(c *chapter, err error, retry func()) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(30), s.Gap(16), s.Align(s.Center), s.Justify(s.Center), s.Background(paper)).Children(func() {
		ui.Text("Không thể mở " + c.Pages[a.index.Peek()].Image).Style(titleStyle)
		ui.Text(err.Error()).Style(s.TextColor(muted), s.MaxWidth(550))
		ui.Button("Thử lại").OnClick(retry)
		if c.externalOCR() {
			ui.Button("Đổi thư mục ảnh gốc OCR").OnClick(a.relinkImages)
		}
	})
}

func (a *app) showPage(c *chapter) {
	host := ui.Current()
	// One loader per document keeps the previous sheet mounted and drops superseded results.
	data := ui.NewAsync(func() *page {
		i := a.index.Get()
		if i < 0 || i >= len(c.Pages) || a.activePage() != nil {
			return nil
		}
		frozen := *c.Pages[i]
		frozen.edits = slices.Clone(frozen.edits)
		frozen.letters = slices.Clone(frozen.letters)
		frozen.order = slices.Clone(frozen.order)
		return &frozen
	}, func(ctx context.Context, p *page) (*pageLoad, error) {
		if p == nil {
			return nil, nil
		}
		// Image codecs cannot stop mid-decode. Bound memory during rapid key repeats.
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case a.pageSlot <- struct{}{}:
		}
		defer func() { <-a.pageSlot }()
		pic, err := loadPicture(ctx, p, c.dir)
		return &pageLoad{p.index, pic, err}, nil
	})
	firstError := ui.NewSignal[*pageLoad](nil)
	ui.Watch(data.Get, func(result, _ *pageLoad) {
		if result == nil || a.doc.Peek() != c || a.index.Peek() != result.index {
			return
		}
		p := c.Pages[result.index]
		if result.err != nil {
			if old := a.current.Peek(); old != nil {
				a.goTo(old.page.index)
				host.Toast("Không thể mở " + p.Image + " · " + result.err.Error())
			} else {
				firstError.Set(result)
			}
			return
		}
		v := newSheet(a, p, result.pic)
		// A search jump keeps the displayed scale even if the page dimensions differ.
		if old := a.current.Peek(); old != nil && a.findTarget != nil && a.findTarget.page == p.index {
			v.cam.Set(camera{zoom: old.transform().k * host.Scale().Peek()})
		}
		if c.total == 0 {
			v.stackOpen.Set(true)
		}
		if state := c.resume; state != nil && state.Page == p.index {
			v.cam.Set(camera{state.Zoom, state.X, state.Y})
			v.selected.Set(state.Selected)
			v.anchor = state.Anchor
			if state.Version >= 2 {
				v.stackOpen.Set(state.Stack)
				v.activeLayer.Set(state.ActiveLayer)
			}
			for _, i := range state.Marked {
				v.marked[i].Set(true)
			}
		}
		c.resume = nil
		a.current.Set(v)
	})
	ui.DynamicOn(a.current.Get, func(v *sheet) {
		if v == nil {
			ui.Dynamic(func() {
				i, failed := a.index.Get(), firstError.Get()
				if i < 0 || i >= len(c.Pages) {
					return
				}
				if failed != nil && failed.index == i {
					a.pageError(c, failed.err, func() { firstError.Set(nil); ui.Refresh(data) })
					return
				}
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Background(paper)).Children(func() {
					ui.Text("Đang mở " + c.Pages[i].Image).Style(s.TextColor(muted))
				})
			})
			return
		}
		v.autosave(c)
		ui.OnCleanup(func() {
			if v.cancel != nil {
				v.cancel()
			}
		})
		v.workspace(len(c.Pages))
		ui.DialogFor(v.editSlot, v.captionEditor)
		ui.DialogBase(v.typing, func(_, surface ui.Element) {
			surface.Style(s.Width(s.Fill), s.Height(s.Fill))
			v.captionEditor(len(v.letters)+1, surface)
		})
		ui.Dialog(v.findOpen, v.findDialog)
		ui.Show(a.showLayers, v.inspector)
		if target := a.findTarget; target != nil && target.page == v.page.index {
			a.findTarget = nil
			size := v.stage.Size()
			ui.Watch(size.Get, func(now, before ui.Size) {
				if before.Width == 0 && now.Width > 0 && now.Height > 0 {
					v.revealMatch(target.index)
				}
			})
		}
	})
}

func (v *sheet) switching() bool { return v.app.index.Get() != v.page.index }

func (v *sheet) workspace(total int) {
	a := v.app
	p := v.page
	closeLabel := a.doc.Peek().closeLabel()
	ui.Show(func() bool { return !v.switching() }, func() {
		ui.Shortcut(ui.Cmd, ui.KeyF, v.openFind)
		ui.Shortcut(0, ui.KeyF2, v.editSelectedText)
		ui.Shortcut(ui.Cmd, ui.KeyD, v.deselect)
		ui.Shortcut(0, ui.KeyEscape, v.escapeSelection)
		ui.Shortcut(0, ui.KeyDelete, v.deleteKey)
		for key, delta := range map[ui.Key]float64{ui.KeyBracketLeft: -2, ui.KeyBracketRight: 2} {
			ui.Shortcut(0, key, func() {
				if v.tool.Peek().usesBrush() {
					v.diameter.Set(min(256, max(1, v.diameter.Peek()+delta)))
				}
			})
		}
		ui.Shortcut(ui.Cmd, ui.KeyZ, v.undo)
		sizeShortcuts(v.stepSize)
		ui.Shortcut(0, ui.KeyMinus, func() { v.zoomCenter(.8) })
		ui.Shortcut(0, ui.KeyEqual, func() { v.zoomCenter(1.25) })
		ui.Shortcut(0, ui.Key0, v.fit)
		ui.Shortcut(0, ui.Key1, v.actual)
		ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyS, v.saveProjectAs)
		ui.Shortcut(ui.Cmd|ui.Alt, ui.KeyS, v.saveAllPSD)
		ui.Shortcut(ui.Cmd, ui.KeyS, v.saveProject)
	})
	host := ui.Current()
	loading := ui.NewSignal(false)
	ui.Watch(v.switching, func(pending, _ bool) {
		loading.Set(false)
		if pending {
			ui.OnCleanup(host.After(160*time.Millisecond, func() { loading.Set(true) }))
		}
	})
	ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Show(func() bool { return v.mask.Get() == nil && !v.polygonOpen() }, func() {
			ui.Row().Style(rail, s.Padding(0, 6, 0, 0), s.Gap(3)).Children(func() {
				ui.Row().Style(s.Height(33), s.Gap(7), s.Padding(0, 12), s.MinWidth(0), s.Background(field), s.BorderWidth(0, 1, 0, 0), s.BorderColor(line)).Children(func() {
					icon(fileIcon, 15)
					ui.Text(p.Image).Style(titleStyle, s.SingleLine(true), s.MinWidth(0)).Tooltip(p.Image)
					ui.Show(func() bool { v.revision.Get(); return p.unsaved || p.typeDirty || v.doc.Peek().projectDirty }, func() {
						ui.Text("*").Style(s.TextColor(orange), s.FontSize(16)).Tooltip("Có thay đổi chưa lưu")
					})
					action(closeIcon, closeLabel+" · Ctrl+W", a.closeCurrent).Style(s.Width(22), s.Height(22), s.Padding(3), s.Background(field)).Disabled(func() bool { return v.switching() || a.batchPage.Get() != 0 })
				})
				ui.Spacer()
				action(prevIcon, "Ảnh trước · ←", func() { a.goTo(a.index.Peek() - 1) }).Style(s.Background(bar)).Disabled(func() bool { return a.index.Get() == 0 || a.batchPage.Get() != 0 })
				ui.Textf("%d / %d", p.index+1, total).Style(s.NoWrap(true), small)
				action(nextIcon, "Ảnh sau · →", func() { a.goTo(a.index.Peek() + 1) }).Style(s.Background(bar)).Disabled(func() bool { return a.index.Get()+1 == total || a.batchPage.Get() != 0 })
			})
		})
		v.polygonBar()
		v.maskBar()
		ui.Show(func() bool { return !a.showPages.Get() && a.batchPage.Get() != 0 }, func() {
			a.batchControls(a.doc.Peek())
		})
		v.progressPanel()
		v.stageView()
		size, scale := v.stage.Size(), ui.Current().Scale()
		ui.Row().Style(s.Padding(0, 10), s.Height(27), s.Gap(5), s.BorderColor(line), s.BorderWidth(1, 0, 0, 0), small).Children(func() {
			ui.Text(func() string {
				r, dpi := size.Get(), scale.Get()
				k := v.cam.Get().project(p, r.Width, r.Height, dpi).k
				return fmt.Sprintf("%.1f%%", k*dpi*100)
			}).Style(s.TextColor(ink), s.NoWrap(true))
			separator()
			ui.Textf("%d × %d px", p.Width, p.Height).Style(s.NoWrap(true))
			separator()
			ui.Text(func() string {
				if loading.Get() {
					return fmt.Sprintf("Đang mở ảnh %d / %d…", a.index.Get()+1, total)
				}
				if pos := v.position.Get(); pos != "" {
					return pos
				}
				switch v.tool.Get() {
				case lassoTool, marqueeTool, wandTool:
					return "Shift thêm · Alt trừ · Ctrl+D bỏ chọn"
				case brushTool:
					return "[ ] đổi cỡ cọ · Kéo trên ảnh để vẽ"
				case cloneTool:
					return "[ ] đổi cỡ · Alt + bấm lấy mẫu"
				case eraserTool:
					return "[ ] đổi cỡ · Kéo để tẩy trên layer đang chọn"
				case textTool:
					return "Kéo khung · Ctrl + bấm nền bóng thoại"
				case cleanTool:
					return "Kéo khung trên ảnh · V để di chuyển"
				case moveTool:
					if v.activeLayer.Get() != 0 {
						return "Mũi tên dịch 1 px · Shift 10 px · Esc bỏ chọn"
					}
				}
				if len(v.boxes) > 0 {
					if a.doc.Peek().project != "" {
						return "Kéo vùng · Ctrl+S để lưu dự án"
					}
					return "Kéo vùng · Thả để lưu JSON"
				}
				return "Kéo để di chuyển góc nhìn"
			}).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.When(func() bool { return v.position.Get() != "" }, s.TextColor(blue)))
			ui.Text("RGB/8").Style(s.NoWrap(true))
		})
	})
}
