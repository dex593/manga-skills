package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type artTool int

const minTextSide = 16

const (
	moveTool artTool = iota
	marqueeTool
	lassoTool
	wandTool
	cleanTool
	brushTool
	cloneTool
	textTool
	eraserTool // Append to preserve tool IDs in saved projects.
)

var artTools = [...]struct {
	icon       *ui.SVG
	key        ui.Key
	name, help string
}{
	moveTool:    {moveIcon, ui.KeyV, "Di chuyển", "Chọn và di chuyển · V"},
	marqueeTool: {symbol("M3 8V4H7M10 4H14M17 4H21V8M21 11V13M21 16V20H17M14 20H10M7 20H3V16M3 13V11"), ui.KeyM, "Vùng redraw", "Chọn vùng redraw · M"},
	lassoTool:   {symbol("M8 17C-1 15 1 4 12 4C24 4 25 17 11 18M10 17A2 2 0 1 1 6 17A2 2 0 1 1 10 17M8 19Q9 22 15 22"), ui.KeyL, "Lasso", "Lasso · L"},
	wandTool:    {symbol("M3 19L15 7L18 10L6 22ZM12 10L15 13M6 3V9M3 6H9M18 2V5M16.5 3.5H19.5M20 14V20M17 17H23"), ui.KeyW, "Magic Wand", "Magic Wand · W"},
	cleanTool:   {symbol("M3 5Q3 3 5 3H19Q21 3 21 5V14Q21 16 19 16H11L5 21V16Q3 16 3 14ZM12 6V13M8.5 9.5H15.5"), ui.KeyJ, "Xóa thoại", "Xóa thoại nhanh · J"},
	brushTool:   {symbol("M9 13C11 8 19 1 21 3C23 5 16 13 11 15ZM10 14Q5 12 5 17Q5 20 2 21Q12 22 11 15"), ui.KeyB, "Brush", "Brush · B"},
	cloneTool:   {symbol("M4 17V15Q4 12 9 12V10C9 8 6 3 12 3C18 3 15 8 15 10V12Q20 12 20 15V17ZM4 21H20"), ui.KeyS, "Clone Stamp", "Clone Stamp · S"},
	textTool:    {typeIcon, ui.KeyT, "Chữ tự do", "Tạo layer chữ · T"},
	eraserTool:  {symbol("M3 13L13 3Q14 2 15 3L21 9Q22 10 21 11L11 21H8L3 16Q1.5 14.5 3 13ZM7 9L15 17M11 21H22"), ui.KeyE, "Tẩy", "Tẩy trên layer · E"},
}

func (mode artTool) usesBrush() bool {
	return mode == brushTool || mode == cloneTool || mode == eraserTool
}

type artState struct {
	activeLayer                *ui.Signal[int]
	stackOpen                  *ui.Signal[bool]
	selectMods                 ui.Modifiers
	mask                       *ui.Signal[*image.Alpha]
	maskPreview, strokePreview *ui.Bitmap
	points                     []image.Point
	polygon                    *ui.Signal[[]image.Point]
	hoverLayer                 int
	canvasHit                  *ui.Signal[layerHit]
	layerPreview               *ui.Bitmap
	stroke                     *brushStroke
	sample                     *image.Point
	hoverPoint                 image.Point
	hovering                   bool
	manualID                   int
	typing                     *ui.Signal[bool]
	textRect                   image.Rectangle
}

func newArtState(p *page) artState {
	return artState{typing: ui.NewSignal(false), canvasHit: ui.NewSignal(layerHit{}), polygon: ui.NewSignalFunc[[]image.Point](nil, nil), activeLayer: ui.NewSignal(0), stackOpen: ui.NewSignal(len(p.boxes) == 0 && len(p.edits) > 0), mask: ui.NewSignal[*image.Alpha](nil)}
}

func (v *sheet) drawing() bool { return len(v.points) != 0 }

func (v *sheet) switchTool(tool artTool) {
	if v.resizing || v.selecting || v.drawing() || v.busy.Peek() {
		return
	}
	if v.polygonOpen() && tool != lassoTool {
		v.cancelArt()
	}
	v.tool.Set(tool)
	if tool == eraserTool {
		v.stackOpen.Set(true)
		if v.activeLayer.Peek() == 0 {
			v.activeLayer.Set(v.paintLayer())
		}
	}
	v.stage.Focus()
}

func (v *sheet) combineMask(m *image.Alpha) {
	v.problem.Set("")
	old := v.mask.Peek()
	if old == nil || v.selectMods&(ui.Alt|ui.Shift) == 0 {
		v.setMask(m)
		return
	}
	r := old.Rect.Union(m.Rect)
	intersect := v.selectMods&(ui.Alt|ui.Shift) == ui.Alt|ui.Shift
	subtract := v.selectMods&ui.Alt != 0
	if intersect {
		r = old.Rect.Intersect(m.Rect)
		if r.Empty() {
			v.setMask(nil)
			return
		}
	} else if subtract {
		r = old.Rect
	}
	if err := checkArea(r); err != nil {
		v.problem.Set(err.Error())
		return
	}
	out := image.NewAlpha(r)
	draw.Draw(out, r, old, r.Min, draw.Src)
	if !subtract {
		draw.Draw(out, m.Rect, m, m.Rect.Min, draw.Over)
	} else {
		overlap := r.Intersect(m.Rect)
		for y := overlap.Min.Y; y < overlap.Max.Y; y++ {
			for x := overlap.Min.X; x < overlap.Max.X; x++ {
				i := out.PixOffset(x, y)
				factor := m.AlphaAt(x, y).A
				if !intersect {
					factor = 255 - factor
				}
				out.Pix[i] = shadeByte(float64(out.Pix[i]) * float64(factor) / 255)
			}
		}
		var b image.Rectangle
		for i, a := range out.Pix {
			if a == 0 {
				continue
			}
			pt := r.Min.Add(image.Pt(i%r.Dx(), i/r.Dx()))
			b = b.Union(image.Rectangle{Min: pt, Max: pt.Add(image.Pt(1, 1))})
		}
		if b.Empty() {
			v.setMask(nil)
			return
		}
		if b != r {
			cropped := image.NewAlpha(b)
			draw.Draw(cropped, b, out, b.Min, draw.Src)
			out = cropped
		}
	}
	v.setMask(out)
}

func (v *sheet) setMask(mask *image.Alpha) {
	if v.polygonOpen() {
		v.polygon.Set(nil)
	}
	v.maskPreview = nil
	if mask != nil {
		overlay := image.NewRGBA(mask.Rect)
		draw.DrawMask(overlay, mask.Rect, image.NewUniform(color.NRGBA{R: 42, G: 152, B: 255, A: 55}), image.Point{}, mask, mask.Rect.Min, draw.Src)
		v.maskPreview = ui.NewBitmap(overlay)
	}
	v.mask.Set(mask)
	v.stage.Repaint()
}

func (v *sheet) cancelArt() {
	if v.polygonOpen() {
		v.polygon.Set(nil)
	}
	v.points, v.stroke, v.strokePreview = nil, nil, nil
	v.stage.Repaint()
}

func (v *sheet) deselect() {
	v.cancelArt()
	v.setMask(nil)
	v.activeLayer.Set(0)
}

func (v *sheet) eraserTarget() (id int, label string) {
	id = v.activeLayer.Peek()
	if id == 0 {
		id = v.paintLayer()
	}
	if id <= 0 || !v.hasLayer(id) || v.layer(id).text != nil || v.layer(id).isSelection() {
		return 0, "Chọn layer ảnh cần tẩy"
	}
	e := v.layer(id)
	if e.hidden {
		return 0, "Đang ẩn · " + layerLabel(e)
	}
	return id, layerLabel(e)
}

func (v *sheet) artPointer(e ui.PointerEvent) {
	mode := v.tool.Peek()
	if e.Kind == ui.PointerCancel || v.busy.Peek() {
		v.cancelArt()
		return
	}
	pos := v.transform().pixel(e.X, e.Y)
	bounds := v.pic.img.Rect
	if e.Kind == ui.PointerPress {
		if e.Button != 0 || !pos.In(bounds) {
			return
		}
		if mode == cleanTool && v.mask.Peek() != nil {
			v.cleanMask(v.mask.Peek())
			return
		}
		if mode == lassoTool {
			v.stage.Focus()
			if v.polygonOpen() {
				v.addCorner(pos, e)
				return
			}
		}
		v.start = ui.Point{X: e.X, Y: e.Y}
		v.selectMods = e.Mods
		if mode == wandTool {
			mask, err := wandMask(v.pic.img, pos, clampInt(int(v.wandLimit.Peek()), 0, 255))
			if err != nil {
				v.problem.Set(err.Error())
				return
			}
			v.combineMask(mask)
			return
		}
		if mode.usesBrush() {
			if mode != eraserTool && e.Mods&ui.Alt != 0 {
				if mode == cloneTool {
					v.sample = &pos
					v.stage.Repaint()
				} else {
					c := v.pic.img.NRGBAAt(pos.X, pos.Y)
					v.brushColor.Set(s.RGB(c.R, c.G, c.B))
				}
				return
			}
			c := v.brushColor.Peek()
			b := &brushStroke{ink: color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}, radius: min(256, max(1, v.diameter.Peek())) / 2, clip: v.mask.Peek(), bounds: bounds}
			if mode == eraserTool {
				id, label := v.eraserTarget()
				if id == 0 {
					ui.Current().Toast(label)
					return
				}
				b.target, b.erase = id, v.layer(id).pixels
				b.bounds = b.erase.Rect
				b.ink = color.NRGBA{A: 255}
			} else {
				b.target = v.paintLayer()
				if b.target > 0 && v.layer(b.target).hidden {
					ui.Current().Toast("Bật hiển thị layer " + layerLabel(v.layer(b.target)) + " trước khi sửa")
					return
				}
			}
			if mode == cloneTool {
				if v.sample == nil {
					ui.Current().Toast("Alt + bấm vào ảnh để lấy mẫu trước")
					return
				}
				b.source, b.offset = v.pic.img, v.sample.Sub(pos)
			}
			v.stroke = b
		}
		v.points = []image.Point{pos}
	} else if !v.drawing() {
		return
	}
	pos.X = clampInt(pos.X, 0, bounds.Max.X-1)
	pos.Y = clampInt(pos.Y, 0, bounds.Max.Y-1)
	if mode == lassoTool && len(v.points) == 1 {
		dx, dy := e.X-v.start.X, e.Y-v.start.Y
		if dx*dx+dy*dy < 9 {
			if e.Kind == ui.PointerRelease {
				v.polygon.Set(v.points)
				v.points = nil
				v.problem.Set("")
			}
			return
		}
	}
	last := v.points[len(v.points)-1]
	if mode == lassoTool || len(v.points) == 1 {
		if last != pos {
			v.points = append(v.points, pos)
		}
	} else {
		v.points[1] = pos
	}
	v.stage.Repaint()
	if b := v.stroke; b != nil {
		if err := b.line(last, pos); err != nil {
			v.cancelArt()
			v.problem.Set(err.Error())
			return
		}
		if e.Kind == ui.PointerRelease {
			v.cancelArt()
			if !b.dirty.Empty() {
				v.commitStroke(b)
			}
		} else if !b.dirty.Empty() {
			v.previewStroke(b)
		}
		return
	}
	if e.Kind != ui.PointerRelease {
		return
	}
	points := v.points
	v.cancelArt()
	if mode == marqueeTool && len(points) == 1 {
		if v.selectMods&(ui.Shift|ui.Alt) == 0 {
			v.deselect()
		}
		return
	}
	if mode == cleanTool && len(points) == 1 {
		for _, box := range v.boxes {
			if pos.In(box.rect) {
				points = []image.Point{box.rect.Min, box.rect.Max.Sub(image.Pt(1, 1))}
				break
			}
		}
		if len(points) == 1 {
			v.cleanBubble(pos)
			return
		}
	}
	if mode == textTool {
		dx, dy := e.X-v.start.X, e.Y-v.start.Y
		if dx*dx+dy*dy < 9 {
			if v.selectMods == ui.Ctrl {
				v.typeInBubble(points[0])
			} else {
				v.editTextAt(points[0])
			}
			return
		}
		r := pointBox(points)
		if r.Dx() < minTextSide || r.Dy() < minTextSide {
			ui.Current().Toast("Kéo khung chữ rộng và cao ít nhất 16 px")
			return
		}
		v.problem.Set("")
		v.editFreeText(0, r)
		return
	}
	mask, err := regionMask(points, mode == lassoTool)
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if mode == cleanTool {
		v.cleanMask(mask)
		return
	}
	v.combineMask(mask)
}

func (v *sheet) typeInBubble(at image.Point) {
	if v.busy.Peek() || !at.In(v.pic.img.Rect) {
		return
	}
	r := textBubble(v.pic.img, at, int(v.wandLimit.Peek()))
	if r.Empty() {
		ui.Current().Toast("Không tìm thấy khoang đủ rộng. Bấm vào nền trong bóng hoặc dùng T để kéo khung.")
		return
	}
	v.problem.Set("")
	v.editFreeText(0, r)
}

func pointBox(points []image.Point) image.Rectangle {
	var r image.Rectangle
	for _, pt := range points {
		r = r.Union(image.Rectangle{Min: pt, Max: pt.Add(image.Pt(1, 1))})
	}
	return r
}

func (v *sheet) paintArt(p *ui.Painter, t projection) {
	if b := v.stroke; b != nil && v.strokePreview != nil {
		box := t.box(b.dirty)
		p.Fill(box, white, 0)
		p.Image(v.strokePreview, box, ui.FillBox)
	}
	if m := v.mask.Peek(); m != nil {
		b := t.box(m.Rect)
		p.Image(v.maskPreview, b, ui.FillBox)
		p.Border(b, blue, 1, 0)
	}
	v.paintLayerArea(p, t)
	mode := v.tool.Peek()
	v.paintPolygon(p, t)
	if v.drawing() && v.stroke == nil {
		if mode == lassoTool {
			var path ui.Path
			for i, pt := range v.points {
				x, y := t.left+float32(pt.X)*t.k, t.top+float32(pt.Y)*t.k
				if i == 0 {
					path.MoveTo(x, y)
				} else {
					path.LineTo(x, y)
				}
			}
			path.Close()
			p.StrokePath(&path, 3, line)
			p.StrokePath(&path, 1, blue)
		} else {
			r := t.box(pointBox(v.points))
			p.Fill(r, blue.Alpha(.12), 0)
			p.Border(r, blue, 1.5, 0)
		}
	}
	if mode == cloneTool && v.sample != nil {
		at := *v.sample
		if v.stroke != nil {
			at = v.hoverPoint.Add(v.stroke.offset)
		}
		x, y := t.left+(float32(at.X)+.5)*t.k, t.top+(float32(at.Y)+.5)*t.k
		p.Line(x-7, y, x+7, y, 4, white)
		p.Line(x, y-7, x, y+7, 4, white)
		p.Line(x-7, y, x+7, y, 2, frameOrange)
		p.Line(x, y-7, x, y+7, 2, frameOrange)
	}
}

func (v *sheet) maskAction(kind string) {
	mask := v.mask.Peek()
	if mask == nil || v.busy.Peek() || v.drawing() {
		return
	}
	switch kind {
	case "Fill":
		c := v.brushColor.Peek()
		ink := image.NewUniform(color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A})
		v.addManual(kind, maskedPatch("", ink, image.Point{}, mask).pixels, nil)
	case "Redraw":
		v.cleanMask(mask)
	case "Gemini":
		v.sendMask(mask)
	}
}

func (a *app) artOptions(mode artTool) {
	item := artTools[mode]
	icon(item.icon, 17)
	ui.Text(item.name).Style(titleStyle, s.MinWidth(82))
	separator()
	switch mode {
	case moveTool:
		ui.Checkbox(a.frames, "Khung").Tooltip("Hiện hoặc ẩn khung · Ctrl+H")
		ui.Checkbox(a.numbers, "Số thứ tự").Style(s.Margin(0, 6)).Tooltip("Hiện hoặc ẩn số · N")
	case brushTool, cloneTool, eraserTool:
		ui.Text("Cỡ").Style(small)
		ui.NumberInput(a.diameter, 1, 256, 1).Label("Cỡ cọ").Style(s.Width(110))
		if mode == brushTool {
			ui.ColorWell(a.brushColor).Label("Màu cọ")
		}
		if mode == eraserTool {
			ui.Text(func() string {
				v := a.current.Get()
				if v == nil {
					return ""
				}
				v.revision.Get()
				v.activeLayer.Get()
				_, label := v.eraserTarget()
				return label
			}).Style(small, s.SingleLine(true), s.MinWidth(0))
		} else {
			ui.Text("Alt + bấm lấy mẫu").Style(small, s.NoWrap(true))
		}
	case wandTool:
		ui.Text("Dung sai").Style(small)
		ui.NumberInput(a.wandLimit, 0, 255, 1).Label("Dung sai Magic Wand").Style(s.Width(110))
	case lassoTool:
		ui.Text("Chấm từng đỉnh · Enter để khép · Kéo để vẽ tay").Style(small, s.SingleLine(true), s.MinWidth(0))
	case marqueeTool:
		ui.Text("Kéo để khoanh vùng").Style(small)
	case cleanTool:
		ui.Text("Bấm nền bóng thoại hoặc kéo quanh chữ").Style(small)
	case textTool:
		ui.Checkbox(a.inlineText, "Gõ trên ảnh").Tooltip("Bấm chữ để sửa, kéo để tạo khung · Bỏ tích để mở hộp thoại")
		ui.Text("Bấm chữ để sửa · Kéo để tạo · Ctrl + bấm để tự khoanh").Style(small, s.Margin(0, 8), s.SingleLine(true), s.MinWidth(0))
	}
}

func (v *sheet) maskBar() {
	ui.Show(func() bool { return v.mask.Get() != nil && !v.polygonOpen() }, func() {
		ui.Row().Style(rail, s.Gap(5)).Children(func() {
			ui.ColorWell(v.brushColor).Label("Màu tô")
			for _, item := range []struct{ title, kind string }{{"Tô", "Fill"}, {"Xóa thoại", "Redraw"}, {"Gemini", "Gemini"}} {
				ui.Button(item.title).Label("Vùng chọn · "+item.title).Style(control, s.Padding(3, 6)).Disabled(v.busy).OnClick(func() { v.maskAction(item.kind) })
			}
			ui.Spacer()
			ui.Button("Bỏ chọn").Label("Bỏ chọn · Ctrl+D").Tooltip("Bỏ chọn · Ctrl+D hoặc Esc").Style(control, s.Padding(3, 7)).OnClick(v.deselect)
		})
	})
}

func (v *sheet) sendMask(mask *image.Alpha) {
	r := mask.Rect.Inset(-40).Intersect(v.pic.img.Rect)
	if r.Dx() > 32768 || r.Dy() > 32768 || r.Dx() > 16_777_216/r.Dy() {
		v.problem.Set("Thu nhỏ vùng gửi Gemini")
		return
	}
	job := &webJob{source: imageNRGBA(v.pic.img.SubImage(r)), origin: r.Min, parts: []cleanup{{mask: mask, id: fmt.Sprintf("R%d", len(v.edits)+1)}}}
	v.runGemini(job, true)
}
