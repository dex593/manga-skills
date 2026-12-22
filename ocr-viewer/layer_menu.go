package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

var trashIcon = symbol("M3 6H21M9 6V3H15V6M5 6L6 21H18L19 6M10 10V17M14 10V17")

func (p *page) layerRegion(id int) string {
	if id < 0 {
		return p.boxes[-id-1].id
	}
	name := p.edits[id-1].name
	kind, regionID, _ := strings.Cut(name, " ")
	if kind == "Clean" || kind == "Gemini" {
		return regionID
	}
	return ""
}

func (p *page) layerLocation(id int) string {
	r := p.layer(id).pixels.Rect
	if regionID := p.layerRegion(id); regionID != "" {
		return fmt.Sprintf("Vùng %s · %d × %d px", regionID, r.Dx(), r.Dy())
	}
	return fmt.Sprintf("X %d  Y %d · %d × %d", r.Min.X, r.Min.Y, r.Dx(), r.Dy())
}

func (v *sheet) showLayerArea(id int, on bool) {
	if !on && v.hoverLayer != id {
		return
	}
	v.hoverLayer, v.layerPreview = 0, nil
	if on && v.hasLayer(id) {
		v.hoverLayer = id
		e := v.layer(id)
		r := e.pixels.Rect
		if r.Dx() <= 4096 && r.Dy() <= 4096 && r.Dx()*r.Dy() <= 2_000_000 {
			var alpha image.Image = e.pixels
			if e.isSelection() {
				alpha = e.remaining
			}
			tint := image.NewRGBA(r)
			draw.DrawMask(tint, r, image.NewUniform(color.NRGBA{43, 159, 255, 145}), image.Point{}, alpha, r.Min, draw.Src)
			v.layerPreview = ui.NewBitmap(tint)
		}
	}
	v.stage.Repaint()
}

func (v *sheet) layerRow(row ui.Element, id int) ui.Element {
	ui.OnCleanup(func() { v.showLayerArea(id, false) })
	if !v.stackOpen.Peek() {
		ui.Watch(func() bool { return v.canvasHit.Get().id == id }, func(hit, _ bool) {
			if hit {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
	}
	return row.OnHover(func(on bool) { v.showLayerArea(id, on) }).PopoverMenu(func(m *ui.Menu) { v.layerMenu(m, id) })
}

func (v *sheet) paintLayerArea(p *ui.Painter, t projection) {
	if frame := v.textFrame(); !frame.Empty() && v.hoverLayer == 0 && !v.selecting {
		if v.resizing {
			if v.resizeIndex >= 0 || v.resizeEdges == 0 {
				return
			}
			frame = v.previewRect
		}
		box := t.box(frame)
		p.Border(box, accentHover, 1, 0)
		drawResizeHandles(p, box, accentHover)
		return
	}
	id := v.hoverLayer
	if id == 0 && v.frames.Peek() && v.stackOpen.Peek() && !v.tool.Peek().usesBrush() {
		id = v.activeLayer.Peek()
	}
	if !v.hasLayer(id) || v.resizing || v.drawing() || v.polygonOpen() {
		return
	}
	e := v.layer(id)
	if e.isSelection() && v.hoverLayer == 0 {
		return
	}
	box := t.box(e.pixels.Rect)
	if v.hoverLayer != 0 {
		if v.layerPreview != nil {
			p.Image(v.layerPreview, box, ui.FillBox)
		} else {
			p.Fill(box, blue.Alpha(.15), 0)
		}
	}
	p.Border(box, line, 3, 0)
	p.Border(box, blue, 1.5, 0)
}

func (v *sheet) toggleStackLayer(id int) {
	if id > 0 {
		v.toggleLayer(id - 1)
		return
	}
	c := &v.letters[-id-1]
	c.hidden = !c.hidden
	v.typeDirty = true
	v.refreshPixels()
}

func (v *sheet) layerMenu(m *ui.Menu, id int) {
	if !v.hasLayer(id) {
		return
	}
	v.activeLayer.Set(id)
	e := v.layer(id)
	order := v.layerIDs()
	i := slices.Index(order, id)
	busy := v.busy.Peek() || v.drawing() || v.polygonOpen()
	m.Item("Phóng tới vùng · " + layerLabel(e)).OnClick(func() { v.showLayers.Set(true); v.stackOpen.Set(true); v.selectLayer(id); v.inspectRect(e.pixels.Rect) })
	if e.text != nil {
		m.Item("Sửa chữ…").Disabled(busy).OnClick(func() { v.activeLayer.Set(id); v.editSelectedText() })
	} else if !e.isSelection() {
		m.Item("Tẩy trên layer").Shortcut(0, ui.KeyE).Disabled(busy || e.hidden).OnClick(func() { v.switchTool(eraserTool) })
	}
	if !e.isSelection() {
		name := "Ẩn layer"
		if e.hidden {
			name = "Hiện layer"
		}
		m.Item(name).Disabled(busy).OnClick(func() { v.toggleStackLayer(id) })
	}
	m.Separator()
	m.Item("Đưa lên").Disabled(busy || i == len(order)-1).OnClick(func() { v.moveLayer(id, 1) })
	m.Item("Đưa xuống").Disabled(busy || i <= 0).OnClick(func() { v.moveLayer(id, -1) })
	m.Separator()
	m.Item("Xóa layer").Shortcut(0, ui.KeyDelete).Disabled(busy).OnClick(func() { v.deleteLayer(id) })
}

func (v *sheet) canvasMenu(m *ui.Menu) {
	if v.polygonOpen() {
		m.Item("Khép vùng").Shortcut(0, ui.KeyEnter).Disabled(len(v.polygon.Peek()) < 3).OnClick(v.finishPolygon)
		m.Item("Lùi một điểm").Shortcut(0, ui.KeyBackspace).OnClick(v.popCorner)
		m.Item("Hủy đa giác").Shortcut(0, ui.KeyEscape).OnClick(v.cancelArt)
		return
	}
	if v.mask.Peek() != nil {
		m.Item("Bỏ chọn").Shortcut(ui.Cmd, ui.KeyD).OnClick(v.deselect)
		m.Item("Tô màu vùng chọn").Disabled(v.busy.Peek()).OnClick(func() { v.maskAction("Fill") })
		m.Item("Xóa thoại trong vùng").Disabled(v.busy.Peek()).OnClick(func() { v.maskAction("Redraw") })
		m.Separator()
	}
	if id := v.canvasHit.Peek().id; id != 0 {
		v.layerMenu(m, id)
		m.Separator()
	}
	m.Item("Hoàn tác").Shortcut(ui.Cmd, ui.KeyZ).Disabled(!v.canUndo() || v.busy.Peek()).OnClick(v.undo)
	m.Item("Tạo layer chữ").Shortcut(0, ui.KeyT).OnClick(func() { v.switchTool(textTool) })
	m.Item("Vừa ảnh").Shortcut(0, ui.Key0).OnClick(v.fit)
}
