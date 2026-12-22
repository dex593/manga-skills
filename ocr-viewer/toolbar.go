package main

import (
	"fmt"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) menuBar() {
	ui.Row().Style(rail, s.Height(36), s.Gap(2), s.Padding(0, 9)).Children(func() {
		ui.Box().Style(s.Width(25), s.Height(25), s.Background(s.Hex("#001e36")), s.Radius(4), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Hex("#54baff"))).Children(func() { icon(scan, 20) })
		ui.Text("OCR Viewer").Style(titleStyle, s.Margin(0, 12, 0, 6), s.NoWrap(true))
		menu := func(label string, build func(*ui.Menu)) {
			ui.Button(label).Label(label).Style(control, s.Background(bar), s.Padding(4, 9)).PopoverMenuButton(build, ui.PopoverMenuButtonOptions{Panel: s.MinWidth(212), Item: s.Height(27)})
		}
		menu("Tệp", func(m *ui.Menu) {
			m.Item("Mở ảnh / JSON / PSD / .afang…").Shortcut(ui.Cmd, ui.KeyO).OnClick(a.open)
			m.Item("Mở thư mục ảnh…").Shortcut(ui.Cmd|ui.Shift, ui.KeyO).OnClick(a.openFolder)
			if c := a.doc.Peek(); c != nil {
				if c.externalOCR() {
					m.Item("Đổi thư mục ảnh gốc OCR…").OnClick(a.relinkImages)
				}
				m.Item("Tải lại").Shortcut(0, ui.KeyF5).OnClick(a.refresh)
				m.Separator()
				m.Item(c.closeLabel()).Shortcut(ui.Cmd, ui.KeyW).OnClick(a.closeCurrent)
				if c.folder && len(c.Pages) > 1 {
					m.Item("Đóng tất cả").Shortcut(ui.Cmd|ui.Shift, ui.KeyW).OnClick(a.closeAll)
				}
				if v := a.current.Peek(); v != nil {
					busy := v.busy.Peek() || a.activePage() == nil
					m.Separator()
					if c.total > 0 {
						m.Item("Nạp bản dịch…").Disabled(busy).OnClick(v.pickTypeset)
					}
					m.Item("Lưu dự án .afang").Shortcut(ui.Cmd, ui.KeyS).Disabled(busy).OnClick(v.saveProject)
					m.Item("Lưu thành…").Shortcut(ui.Cmd|ui.Shift, ui.KeyS).Disabled(busy).OnClick(v.saveProjectAs)
					m.Separator()
					m.Item("Lưu PSD hàng loạt…").Shortcut(ui.Cmd|ui.Alt, ui.KeyS).Disabled(busy).OnClick(v.saveAllPSD)
					m.Item("Xuất PNG hàng loạt…").Disabled(busy).OnClick(v.saveAllPNG)
					m.Item("Lưu PSD…").Disabled(busy).OnClick(v.savePSD)
				}
			}
		})
		ui.Show(func() bool { return a.current.Get() != nil }, func() {
			menu("Chỉnh sửa", func(m *ui.Menu) {
				v := a.current.Peek()
				busy := v.busy.Peek() || a.activePage() == nil
				m.Item("Hoàn tác layer").Shortcut(ui.Cmd, ui.KeyZ).Disabled(busy || !v.canUndo()).OnClick(v.undo)
				m.Item("Bỏ chọn").Shortcut(ui.Cmd, ui.KeyD).Disabled(v.mask.Peek() == nil && !v.polygonOpen()).OnClick(v.deselect)
				m.Item("Xóa layer").Shortcut(0, ui.KeyDelete).Disabled(busy || !v.hasLayer(v.activeLayer.Peek()) || v.polygonOpen()).OnClick(v.deleteKey)
				m.Separator()
				m.Item("Tìm kiếm…").Shortcut(ui.Cmd, ui.KeyF).Disabled(busy).OnClick(v.openFind)
				m.Item("Sửa thoại…").Shortcut(0, ui.KeyF2).Disabled(busy || !v.hasSelectedText()).OnClick(v.editSelectedText)
				m.Item("Sửa hàng loạt…").Disabled(busy || len(v.letters) == 0).OnClick(func() { v.openCaption(v.selected.Peek(), true) })
				m.Item("Nhập ảnh đã xóa chữ…").Disabled(busy || len(v.boxes) == 0).OnClick(v.importResult)
			})
			menu("Hiển thị", func(m *ui.Menu) {
				m.Item("Vừa ảnh").Shortcut(0, ui.Key0).OnClick(a.pageAction((*sheet).fit))
				m.Item("Vừa chiều ngang").OnClick(a.pageAction((*sheet).fitWidth))
				m.Item("Kích thước thật").Shortcut(0, ui.Key1).OnClick(a.pageAction((*sheet).actual))
				m.Separator()
				m.Item("Khung vùng chữ").Shortcut(ui.Cmd, ui.KeyH).Checked(a.frames.Peek()).OnClick(func() { toggle(a.frames) })
				m.Item("Số thứ tự").Shortcut(0, ui.KeyN).Checked(a.numbers.Peek()).OnClick(func() { toggle(a.numbers) })
			})
			menu("Cửa sổ", func(m *ui.Menu) {
				m.Item("Danh sách ảnh").Shortcut(0, ui.KeyF6).Checked(a.showPages.Peek()).OnClick(func() { toggle(a.showPages) })
				m.Item("Layer và thuộc tính").Shortcut(0, ui.KeyF7).Checked(a.showLayers.Peek()).OnClick(func() { toggle(a.showLayers) })
			})
		})
		ui.DynamicOn(a.doc.Get, func(c *chapter) {
			if c == nil {
				ui.Spacer()
				return
			}
			separator()
			path := func() string {
				if v := a.current.Get(); v != nil {
					v.revision.Get()
				}
				return c.documentPath()
			}
			ui.Text(func() string { return filepath.Base(path()) }).Style(small, s.SingleLine(true), s.Grow(1), s.MinWidth(0)).Tooltip(path)
			action(saveIcon, "Lưu dự án .afang · Ctrl+S", a.pageAction((*sheet).saveProject)).Style(s.Background(bar)).Disabled(a.pageUnavailable)
			action(reloadIcon, "Tải lại · F5", a.refresh).Style(s.Background(bar))
			action(folderIcon, "Mở thư mục ảnh · Ctrl+Shift+O", a.openFolder).Style(s.Background(bar))
			ui.Button("Mở tệp").Label("Mở JSON / PSD").Tooltip("Mở ảnh, JSON, PSD hoặc .afang · Ctrl+O").Style(secondary, s.Height(26), s.Margin(0, 5)).OnClick(a.open)
		})
		ui.Button("").Label("Cài đặt Gemini").Style(control, s.Background(bar)).PopoverMenuButton(a.geminiMenu, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}}).Children(func() {
			icon(sparkIcon, 16)
			ui.Text("Gemini")
			icon(downIcon, 12)
		})
	})
}

func (a *app) pageUnavailable() bool {
	v := a.current.Get()
	return v == nil || v.busy.Get()
}

// Long-lived toolbar buttons resolve their target when pressed.
func (a *app) pageAction(run func(*sheet)) func() {
	return func() {
		if v := a.activePage(); v != nil {
			run(v)
		}
	}
}

func (a *app) options() {
	c := a.doc.Peek()
	ui.Row().Style(rail, s.Background(panel), s.Height(39), s.Gap(3)).Children(func() {
		ui.DynamicOn(a.tool.Get, a.artOptions)
		separator()
		action(minusIcon, "Thu nhỏ · −", a.pageAction(func(v *sheet) { v.zoomCenter(.8) }))
		ui.Button(func() string {
			v := a.current.Get()
			if v == nil {
				return ""
			}
			m := v.cam.Get()
			if m.zoom == 0 {
				return "Vừa ảnh"
			}
			if m.zoom < 0 {
				return "Vừa ngang"
			}
			return fmt.Sprintf("%.0f%%", m.zoom*100)
		}).Label("100% · 1").Tooltip("Kích thước thật · 1").Style(control, s.Width(82), s.Background(paper), s.Height(25)).OnClick(a.pageAction((*sheet).actual))
		action(plusIcon, "Phóng to · +", a.pageAction(func(v *sheet) { v.zoomCenter(1.25) }))
		action(fitIcon, "Vừa ảnh · 0", a.pageAction((*sheet).fit))
		action(widthIcon, "Vừa chiều ngang", a.pageAction((*sheet).fitWidth))
		separator()
		action(undoIcon, "Hoàn tác", a.pageAction((*sheet).undo)).Tooltip("Hoàn tác layer · Ctrl+Z").Disabled(func() bool {
			v := a.current.Get()
			if v == nil {
				return true
			}
			v.revision.Get()
			return !v.canUndo() || v.busy.Get()
		})
		ui.Spacer()
		if c.total > 0 {
			ui.DynamicOn(func() string {
				if v := a.current.Get(); v != nil {
					v.revision.Get()
				}
				return c.typesetFile
			}, func(file string) {
				name, hint := "Thêm bản dịch", "Nhập *_typeset.json do skill tạo"
				if file != "" {
					name, hint = "Đổi bản dịch", file
					if c.project != "" {
						hint = "Bản dịch trong dự án .afang"
					}
					action(closeIcon, "Gỡ bản dịch", a.pageAction((*sheet).removeTypeset)).Tooltip("Gỡ bản dịch để sửa khung OCR · Giữ layer xóa").Disabled(a.pageUnavailable)
				}
				ui.Button(name).Label(name).Style(secondary, s.Padding(4, 12)).Tooltip(hint).Disabled(a.pageUnavailable).OnClick(a.pageAction((*sheet).pickTypeset))
			})
		}
		ui.Button("").Label("Lưu PSD").Tooltip("Xuất trang hiện tại thành PSD").Style(solid, s.Margin(0, 0, 0, 5), s.Padding(4, 14)).Disabled(a.pageUnavailable).OnClick(a.pageAction((*sheet).savePSD)).Children(func() {
			icon(saveIcon, 16)
			ui.Text("Lưu PSD").Style(s.NoWrap(true))
		})
	})
}

func (a *app) tools() {
	ui.Column().Style(s.Width(41), s.NoShrink(true), s.Padding(6, 4), s.Gap(3), s.Align(s.Center), s.BorderWidth(0, 1, 0, 0), s.BorderColor(line)).Children(func() {
		toolButton := s.Of(s.Width(32), s.Height(32), s.Padding(6))
		on := s.Of(s.Background(line), s.TextColor(blue))
		divider := func() { ui.Box().Style(s.Height(1), s.Width(25), s.Background(line), s.Margin(4, 0)) }
		for _, mode := range [...]artTool{moveTool, marqueeTool, lassoTool, wandTool, cleanTool, brushTool, cloneTool, eraserTool, textTool} {
			item := artTools[mode]
			if mode == marqueeTool || mode == cleanTool || mode == textTool {
				divider()
			}
			selectTool := a.pageAction(func(v *sheet) { v.switchTool(mode) })
			ui.Shortcut(0, item.key, selectTool)
			action(item.icon, item.help, selectTool).Style(toolButton, s.When(func() bool { return a.tool.Get() == mode }, on)).Disabled(a.pageUnavailable)
		}
		divider()
		action(searchIcon, "Tìm kiếm · Ctrl+F", a.pageAction((*sheet).openFind)).Style(toolButton).Disabled(a.pageUnavailable)
		action(boxIcon, "Phóng tới vùng đã chọn", a.pageAction(func(v *sheet) { v.inspect(v.selected.Peek()) })).Style(toolButton).Disabled(func() bool { v := a.current.Get(); return v == nil || len(v.boxes) == 0 })

		ui.Spacer()
		divider()
		action(leftPanelIcon, "Danh sách ảnh · F6", func() { toggle(a.showPages) }).Style(toolButton, s.When(a.showPages, on))
		action(rightPanelIcon, "Layer và thuộc tính · F7", func() { toggle(a.showLayers) }).Style(toolButton, s.When(a.showLayers, on))
	})
}
