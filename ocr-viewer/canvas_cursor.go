package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A press captures the pointer. OnPointerMove alone stops at mouse-down.
func (v *sheet) stagePointer() {
	type pointer struct {
		at         ui.Point
		over, down bool
	}
	mouse := ui.NewSignal(pointer{})
	shape := ui.NewSignal(s.CursorDefault)
	order := ui.NewMemoFunc(func() []int { v.revision.Get(); return v.layerIDs() }, nil)
	var overlay ui.Element
	v.stage.Style(s.Cursor(shape)).OnPointerMove(func(x, y float32) {
		r := v.stage.Bounds()
		mouse.Set(pointer{at: ui.Point{X: x + r.X, Y: y + r.Y}, over: true})
	}).OnPointer(func(e ui.PointerEvent) {
		v.onPointer(e, order.Peek())
		mouse.Set(pointer{at: e.Window, over: e.Kind != ui.PointerCancel, down: e.Kind == ui.PointerPress || e.Kind == ui.PointerMove})
	}).OnHover(func(inside bool) {
		if !inside {
			mouse.Set(pointer{})
		}
	}).Children(func() {
		// A moving tool icon need not repaint the page, frames or labels.
		overlay = ui.Box().IgnoreInput(true).Style(s.Position(s.Absolute), s.Insets(0)).Draw(func(p *ui.Painter, r ui.Rect) {
			if shape.Peek() == s.CursorNone {
				v.drawToolCursor(p, r, mouse.Peek().at)
			}
		})
	})
	size, dpi := v.stage.Size(), ui.Current().Scale()
	ui.Effect(func() {
		m := mouse.Get()
		size.Get()
		r := v.stage.Bounds()
		v.hovering = m.over && r.Contains(m.at) && !v.typing.Get() && !v.switching()
		next := s.CursorDefault
		if v.hovering {
			t := v.cam.Get().project(v.page, r.W, r.H, dpi.Get())
			pt := ui.Point{X: m.at.X - r.X, Y: m.at.Y - r.Y}
			v.hoverPoint = t.pixel(pt.X, pt.Y)
			ids := order.Get()
			if !v.drawing() && !v.resizing && !v.selecting {
				v.canvasHit.Set(v.hitLayer(v.hoverPoint, ids))
			}
			next = v.pointerShape(pt, m.down, ids)
		} else {
			v.canvasHit.Set(layerHit{})
		}
		if v.hovering && v.hoverPoint.In(v.pic.img.Rect) {
			v.position.Set(fmt.Sprintf("X %d   Y %d", v.hoverPoint.X, v.hoverPoint.Y))
		} else {
			v.position.Set("")
		}
		if next == s.CursorNone || shape.Peek() == s.CursorNone {
			overlay.Repaint()
		}
		shape.Set(next)
		if v.polygonOpen() {
			v.stage.Repaint()
		}
	})
}

func (v *sheet) pointerShape(pt ui.Point, down bool, order []int) s.CursorShape {
	if v.busy.Get() {
		return s.CursorProgress
	}
	mode, mods := v.tool.Get(), ui.Current().Modifiers()
	inside := v.hoverPoint.In(v.pic.img.Rect)
	if mode != moveTool {
		if !inside && !v.drawing() {
			return s.CursorDefault
		}
		if mode == textTool && (mods != ui.Ctrl || v.drawing()) {
			return s.CursorText
		}
		v.diameter.Get()
		v.mask.Get()
		return s.CursorNone
	}
	switch {
	case v.resizing:
		if v.resizeEdges != 0 {
			return v.resizeEdges.cursor()
		}
		return s.CursorMove
	case v.selecting || !down && mods&ui.Shift != 0 && len(v.letters) > 0:
		return s.CursorCrosshair
	case down && v.dragged:
		return s.CursorGrabbing
	case mods == ui.Ctrl && inside:
		return s.CursorNone
	}
	v.activeLayer.Get()
	v.selected.Get()
	v.frames.Get()
	v.numbers.Get()
	if _, _, edges := v.resizeHandle(pt); edges != 0 {
		return edges.cursor()
	}
	if v.batchPage.Get() == 0 && (v.hitFreeText(pt, order) > 0 || v.draggableRegion(pt) >= 0) {
		return s.CursorMove
	}
	if v.hitRegion(pt, true) >= 0 {
		return s.CursorPointer
	}
	if down {
		return s.CursorGrabbing
	}
	return s.CursorGrab
}

var (
	pickCursor      = symbol("M12 4L20 12M14 6L17 3A2.8 2.8 0 0 1 21 7L18 10M13 7L4 16V19L2 22L6 20H8L17 11")
	targetCursor    = symbol("M5 12A7 7 0 1 1 19 12A7 7 0 1 1 5 12M12 2V8M12 16V22M2 12H8M16 12H22")
	intersectCursor = symbol("M3 3H15V15H3ZM9 9H21V21H9Z")
)

func (v *sheet) drawToolCursor(p *ui.Painter, r ui.Rect, at ui.Point) {
	mode, mods := v.tool.Peek(), ui.Current().Modifiers()
	if v.drawing() || v.polygonOpen() {
		mods = v.selectMods
	}
	icon := artTools[mode].icon
	var mark *ui.SVG
	var tip ui.Path
	x, y := at.X, at.Y
	reach, gap := float32(7), float32(7)
	switch mode {
	case moveTool, textTool:
		icon = scan
	case marqueeTool, lassoTool, wandTool:
		if v.mask.Peek() != nil {
			switch {
			case mods&(ui.Shift|ui.Alt) == ui.Shift|ui.Alt:
				mark = intersectCursor
			case mods&ui.Shift != 0:
				mark = plusIcon
			case mods&ui.Alt != 0:
				mark = minusIcon
			}
		}
	case brushTool, cloneTool, eraserTool:
		if mode != eraserTool && mods&ui.Alt != 0 {
			icon = pickCursor
			if mode == cloneTool {
				icon = targetCursor
			}
		} else {
			t := v.transform()
			x = r.X + t.left + (float32(v.hoverPoint.X)+.5)*t.k
			y = r.Y + t.top + (float32(v.hoverPoint.Y)+.5)*t.k
			radius := v.diameter.Peek() / 2
			if v.stroke != nil {
				radius, icon = v.stroke.radius, nil
			}
			rad := max(2, float32(radius)*t.k)
			tip.Circle(x, y, rad)
			reach = min(5, rad-4)
			if rad <= 40 {
				gap = max(gap, rad*.71+2)
			}
			if mode == cloneTool && v.sample == nil {
				mark = targetCursor
			}
		}
	case cleanTool:
		if v.mask.Peek() != nil {
			mark = artTools[marqueeTool].icon
		}
	}
	if reach > 2 {
		for _, d := range []float32{-1, 1} {
			tip.MoveTo(x+2*d, y)
			tip.LineTo(x+reach*d, y)
			tip.MoveTo(x, y+2*d)
			tip.LineTo(x, y+reach*d)
		}
	}
	p.StrokePath(&tip, 3, line)
	p.StrokePath(&tip, 1.25, white)
	if icon == nil {
		return
	}
	// Keep the hotspot clear and flip the icon at the canvas edges.
	left, top := x+gap, y+gap
	if left+28 > r.X+r.W {
		left = x - gap - 20
	}
	if top+20 > r.Y+r.H {
		top = y - gap - 20
	}
	cursorIcon(p, icon, left, top, 20)
	if mark != nil {
		cursorIcon(p, mark, left+14, top-7, 14)
	}
}

func cursorIcon(p *ui.Painter, icon *ui.SVG, x, y, size float32) {
	for _, d := range []float32{-1, 1} {
		p.Icon(icon, ui.Rect{X: x + d, Y: y, W: size, H: size}, line)
		p.Icon(icon, ui.Rect{X: x, Y: y + d, W: size, H: size}, line)
	}
	p.Icon(icon, ui.Rect{X: x, Y: y, W: size, H: size}, white)
}
