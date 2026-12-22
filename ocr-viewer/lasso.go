package main

import (
	"fmt"
	"image"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A click starts a polygon. Dragging from the first point keeps freehand Lasso.
func (v *sheet) polygonOpen() bool { return len(v.polygon.Get()) > 0 }

func (v *sheet) aimCorner(pt image.Point, mods ui.Modifiers, zoom float32) image.Point {
	pts := v.polygon.Peek()
	if len(pts) == 0 {
		return pt
	}
	if len(pts) >= 3 {
		d := pt.Sub(pts[0])
		if math.Hypot(float64(d.X), float64(d.Y))*float64(zoom) <= 7 {
			return pts[0]
		}
	}
	if mods&ui.Shift != 0 {
		from := pts[len(pts)-1]
		d := pt.Sub(from)
		a := math.Round(math.Atan2(float64(d.Y), float64(d.X))/(math.Pi/4)) * (math.Pi / 4)
		sin, cos := math.Sincos(a)
		length := float64(d.X)*cos + float64(d.Y)*sin
		pt = from.Add(image.Pt(int(math.Round(length*cos)), int(math.Round(length*sin))))
	}
	pt.X = clampInt(pt.X, 0, v.Width-1)
	pt.Y = clampInt(pt.Y, 0, v.Height-1)
	return pt
}

func (v *sheet) addCorner(pt image.Point, e ui.PointerEvent) {
	pts := v.polygon.Peek()
	pt = v.aimCorner(pt, e.Mods, v.transform().k)
	if len(pts) >= 3 && (pt == pts[0] || e.Clicks >= 2) {
		v.finishPolygon()
		return
	}
	if pt != pts[len(pts)-1] {
		v.polygon.Set(append(pts, pt))
	}
	if e.Mods&ui.Cmd != 0 && len(v.polygon.Peek()) >= 3 {
		v.finishPolygon()
	}
}

func (v *sheet) finishPolygon() {
	points := v.polygon.Peek()
	if len(points) < 3 || v.busy.Peek() {
		return
	}
	mask, err := regionMask(points, true)
	if err != nil {
		ui.Current().Toast(err.Error())
		return
	}
	v.polygon.Set(nil)
	v.combineMask(mask)
	v.stage.Focus()
}

func (v *sheet) popCorner() {
	if pts := v.polygon.Peek(); len(pts) > 0 {
		v.polygon.Set(pts[:len(pts)-1])
		v.stage.Focus()
	}
}

func (v *sheet) escapeSelection() {
	if v.drawing() || v.polygonOpen() {
		v.cancelArt()
		return
	}
	v.deselect()
}

func (v *sheet) paintPolygon(p *ui.Painter, t projection) {
	pts := v.polygon.Peek()
	if len(pts) == 0 {
		return
	}
	screen := func(pt image.Point) (float32, float32) {
		return t.left + (float32(pt.X)+.5)*t.k, t.top + (float32(pt.Y)+.5)*t.k
	}
	var path ui.Path
	path.MoveTo(screen(pts[0]))
	for _, pt := range pts[1:] {
		path.LineTo(screen(pt))
	}
	closing := false
	if v.hovering {
		next := v.aimCorner(v.hoverPoint, ui.Current().Modifiers(), t.k)
		closing = len(pts) >= 3 && next == pts[0]
		path.LineTo(screen(next))
	}
	p.StrokePath(&path, 3, line)
	p.StrokePath(&path, 1.5, blue)
	for i, pt := range pts {
		x, y := screen(pt)
		var dot ui.Path
		radius := float32(3)
		if i == 0 {
			radius = 4
			if closing {
				radius = 7
			}
		}
		dot.Circle(x, y, radius)
		p.FillPath(&dot, white)
		p.StrokePath(&dot, 1.5, blue)
	}
}

func (v *sheet) polygonBar() {
	ui.Show(v.polygonOpen, func() {
		ui.Shortcut(0, ui.KeyEnter, v.finishPolygon)
		ui.Shortcut(0, ui.KeyBackspace, v.popCorner)
		ui.Row().Style(rail, s.Gap(5), s.Padding(0, 6)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("%d điểm", len(v.polygon.Get())) }).Style(small, s.NoWrap(true))
			ui.Button("Khép vùng").Label("Khép vùng").Tooltip("Enter · Nhấp đúp hoặc bấm lại điểm đầu").Style(control).Disabled(func() bool { return len(v.polygon.Get()) < 3 }).OnClick(v.finishPolygon)
			ui.Button("Lùi điểm").Label("Lùi điểm").Tooltip("Backspace hoặc Delete").Style(control).OnClick(v.popCorner)
			ui.Spacer()
			ui.Button("Hủy · Esc").Label("Hủy đa giác").Style(control).OnClick(v.cancelArt)
		})
	})
}
