package main

import (
	"context"
	"fmt"
	"image"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tile tall scrolls so a single texture never exceeds the GPU size limit.
type tile struct {
	src    image.Rectangle
	bitmap *ui.Bitmap
}
type picture struct {
	original image.Image
	tiles    []tile
	img      *image.NRGBA
}

func (pic *picture) rebuild(page *page) {
	width, height := page.Width, page.Height
	const side = 4096
	tiles := make([]tile, 0, (width/side+1)*(height/side+1))
	for y := 0; y < height; y += side {
		for x := 0; x < width; x += side {
			rect := image.Rect(x, y, min(width, x+side), min(height, y+side))
			tiles = append(tiles, tile{src: rect})
		}
	}
	pic.tiles = tiles
	pic.repaint(page, image.Rect(0, 0, page.Width, page.Height))
}

func (pic *picture) repaint(page *page, area image.Rectangle) {
	for i, tile := range pic.tiles {
		if !tile.src.Overlaps(area) {
			continue
		}
		dst := image.NewRGBA(tile.src.Sub(tile.src.Min))
		page.render(dst, pic.original, tile.src, 0, true)
		pic.tiles[i].bitmap = ui.NewBitmap(dst).Pixelated()
	}
}

func loadPicture(ctx context.Context, p *page, dir string) (*picture, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	img, err := p.decode(dir)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	pic := picture{original: img, img: p.composite(img)}
	if stopErr := ctx.Err(); stopErr != nil {
		return nil, stopErr
	}
	pic.rebuild(p)
	return &pic, nil
}

func (p *page) composite(src image.Image) *image.NRGBA {
	// The cleanup tools and Gemini must never sample editable text.
	img := image.NewNRGBA(image.Rect(0, 0, p.Width, p.Height))
	p.render(img, src, img.Rect, 0, false)
	return img
}

type camera struct {
	zoom float32 // 0 fits the page, -1 fits its width, positive values use physical pixels.
	x, y float32
}

type projection struct{ left, top, k float32 }

func (m camera) project(p *page, w, h, dpi float32) projection {
	const pad = 22
	iw, ih := float32(p.Width), float32(p.Height)
	k := m.zoom / dpi
	if m.zoom <= 0 {
		k = max(1, w-2*pad) / iw
	}
	if m.zoom == 0 {
		k = min(k, max(1, h-2*pad)/ih)
	}
	clampAxis := func(offset, size, view float32) float32 {
		if size+2*pad <= view {
			return (view - size) / 2
		}
		return max(view-size-pad, min(pad, offset))
	}
	x, y := m.x, m.y
	if m.zoom <= 0 {
		x, y = (w-iw*k)/2, pad
	}
	return projection{clampAxis(x, iw*k, w), clampAxis(y, ih*k, h), k}
}

func (t projection) box(rect image.Rectangle) ui.Rect {
	return ui.Rect{X: t.left + float32(rect.Min.X)*t.k, Y: t.top + float32(rect.Min.Y)*t.k, W: float32(rect.Dx()) * t.k, H: float32(rect.Dy()) * t.k}
}

func (t projection) pixel(x, y float32) image.Point {
	return image.Pt(int(math.Floor(float64((x-t.left)/t.k))), int(math.Floor(float64((y-t.top)/t.k))))
}

func overlap(a, b ui.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func (pic *picture) draw(p *ui.Painter, r ui.Rect, t projection) {
	for _, piece := range pic.tiles {
		dst := t.box(piece.src)
		if overlap(dst, r) {
			p.Image(piece.bitmap, dst, ui.FillBox)
		}
	}
}

type sheet struct {
	artState
	*app
	*page
	pic                *picture
	selected           *ui.Signal[int]
	cam                *ui.Signal[camera]
	position           *ui.Signal[string]
	stage              ui.Element
	rows               []ui.Element
	labels             []ui.Rect
	start, prev        ui.Point
	clicks             int
	dragged            bool
	resizing           bool
	resizeIndex        int
	resizeEdges        resizeEdge
	resizeRect         image.Rectangle
	previewRect        image.Rectangle
	dragBase, dragType *ui.Bitmap
	revision           *ui.Signal[int]
	busy               *ui.Signal[bool]
	outputLabel        string
	editSlot           *ui.Signal[int]
	findOpen           *ui.Signal[bool]
	marked             []*ui.Signal[bool]
	anchor             int
	selecting          bool
	sizeGroup          *captionGroup
	pendingPT          int
	progress           *ui.Signal[webProgress]
	cancel             context.CancelFunc
	classes            map[int]regionClass
}

type resizeEdge uint8

const (
	resizeLeft resizeEdge = 1 << iota
	resizeRight
	resizeTop
	resizeBottom
)

func newSheet(a *app, p *page, pic *picture) *sheet {
	m := camera{}
	if p.Height > p.Width*3 {
		m.zoom = -1
	}
	marked := make([]*ui.Signal[bool], len(p.boxes))
	for i := range marked {
		marked[i] = ui.NewSignal(false)
	}
	return &sheet{artState: newArtState(p), app: a, page: p, pic: pic, selected: ui.NewSignal(0), editSlot: ui.NewSignal(0), findOpen: ui.NewSignal(false), marked: marked, cam: ui.NewSignal(m), position: ui.NewSignal(""), rows: make([]ui.Element, len(p.boxes)), labels: make([]ui.Rect, len(p.boxes)), classes: make(map[int]regionClass), revision: ui.NewSignal(0), busy: ui.NewSignal(false), progress: ui.NewSignal(p.lastWeb)}
}

func (v *sheet) transform() projection {
	r := v.stage.Bounds()
	return v.cam.Peek().project(v.page, r.W, r.H, ui.Current().Scale().Peek())
}

func (v *sheet) fit()      { v.cam.Set(camera{}) }
func (v *sheet) fitWidth() { v.cam.Set(camera{zoom: -1}) }
func (v *sheet) actual() {
	t := v.transform()
	v.zoomCenter(1 / (t.k * ui.Current().Scale().Peek()))
}
func (v *sheet) zoomCenter(f float32) {
	r := v.stage.Bounds()
	v.zoomAt(r.W/2, r.H/2, f)
}
func (v *sheet) zoomAt(x, y, f float32) {
	t := v.transform()
	dpi := ui.Current().Scale().Peek()
	zoom := min(float32(24), max(float32(.001), t.k*dpi*f))
	ratio := zoom / (dpi * t.k)
	v.cam.Set(camera{zoom, x - (x-t.left)*ratio, y - (y-t.top)*ratio})
}

func (v *sheet) scrollZoom(e ui.ScrollEvent) bool {
	_, dy := e.Distance()
	if dy == 0 {
		return false
	}
	if !e.Precise {
		dy = float32(math.Copysign(50, float64(dy)))
	}
	v.zoomAt(e.X, e.Y, float32(math.Exp(-float64(dy)*.004)))
	return true
}

func (edges resizeEdge) cursor() s.CursorShape {
	switch edges {
	case resizeLeft, resizeRight:
		return s.CursorResizeEW
	case resizeTop, resizeBottom:
		return s.CursorResizeNS
	case resizeLeft | resizeTop, resizeRight | resizeBottom:
		return s.CursorResizeNWSE
	default:
		return s.CursorResizeNESW
	}
}

func (v *sheet) textFrame() image.Rectangle {
	id := v.activeLayer.Peek()
	if id <= 0 || !v.hasLayer(id) || !v.frames.Peek() || v.tool.Peek() != moveTool {
		return image.Rectangle{}
	}
	e := v.edits[id-1]
	if e.text == nil || e.hidden {
		return image.Rectangle{}
	}
	r, _ := e.text.chamber(v.pic.img.Rect)
	return r.Intersect(v.pic.img.Rect)
}

func (v *sheet) resizeHandle(pt ui.Point) (int, image.Rectangle, resizeEdge) {
	if v.busy.Peek() || !v.frames.Peek() {
		return 0, image.Rectangle{}, 0
	}
	i, rect := v.selected.Peek(), v.textFrame()
	switch {
	case !rect.Empty():
		i = -v.activeLayer.Peek()
	case len(v.letters) == 0 && i >= 0 && i < len(v.boxes):
		rect = v.boxes[i].rect
	default:
		return 0, image.Rectangle{}, 0
	}
	b := v.transform().box(rect)
	// Keep the middle draggable even when a tiny box's handles overlap.
	if pt.X > b.X+b.W/4 && pt.X < b.X+3*b.W/4 && pt.Y > b.Y+b.H/4 && pt.Y < b.Y+3*b.H/4 {
		return i, rect, 0
	}
	var nearest resizeEdge
	best := float32(8 * 8)
	for _, h := range resizeHandles(b) {
		dx, dy := pt.X-h.X, pt.Y-h.Y
		if d := dx*dx + dy*dy; d < best {
			best, nearest = d, h.edges
		}
	}
	return i, rect, nearest
}

func (v *sheet) updateResize(pt ui.Point) {
	if !v.resizing || v.resizeIndex >= len(v.boxes) {
		return
	}
	minSide := 1
	if v.resizeIndex < 0 {
		minSide = minTextSide
	}
	v.previewRect = v.dragRect(v.resizeRect, v.resizeEdges, v.start, pt, minSide)
	v.stage.Repaint()
}

func (v *sheet) dragRect(r image.Rectangle, edges resizeEdge, from, to ui.Point, minSide int) image.Rectangle {
	k := v.transform().k
	dx := int(math.Round(float64((to.X - from.X) / k)))
	dy := int(math.Round(float64((to.Y - from.Y) / k)))
	if edges == 0 {
		dx = clampInt(dx, -r.Min.X, v.Width-r.Max.X)
		dy = clampInt(dy, -r.Min.Y, v.Height-r.Max.Y)
		return r.Add(image.Pt(dx, dy))
	}
	if edges&resizeLeft != 0 {
		r.Min.X = clampInt(r.Min.X+dx, 0, r.Max.X-minSide)
	}
	if edges&resizeRight != 0 {
		r.Max.X = clampInt(r.Max.X+dx, r.Min.X+minSide, v.Width)
	}
	if edges&resizeTop != 0 {
		r.Min.Y = clampInt(r.Min.Y+dy, 0, r.Max.Y-minSide)
	}
	if edges&resizeBottom != 0 {
		r.Max.Y = clampInt(r.Max.Y+dy, r.Min.Y+minSide, v.Height)
	}
	return r
}

func clampInt(v, low, high int) int {
	return max(low, min(high, v))
}

func (v *sheet) finishResize() {
	if !v.resizing || v.resizeIndex >= len(v.boxes) {
		return
	}
	i := v.resizeIndex
	current := v.previewRect
	v.stage.Repaint()
	v.resizing = false
	v.dragBase, v.dragType = nil, nil
	if current == v.resizeRect {
		return
	}
	if i < 0 {
		if v.resizeEdges != 0 {
			v.beginTextResize(&captionGroup{slots: []slot{{v.page.index, i}}}, 0, current)
			return
		}
		v.translateLayer(-i, current.Min.Sub(v.resizeRect.Min))
		return
	}
	if len(v.letters) > 0 {
		v.translateLayer(-i-1, current.Min.Sub(v.resizeRect.Min))
		return
	}
	if err := v.doc.Peek().updateRegion(v.boxes[i], current); err != nil {
		v.problem.Set(err.Error())
		return
	}
	if err := saveChapter(v.doc.Peek()); err != nil {
		if rollbackErr := v.doc.Peek().updateRegion(v.boxes[i], v.resizeRect); rollbackErr != nil {
			v.problem.Set("Không tự lưu được tọa độ và không thể hoàn tác JSON: " + rollbackErr.Error())
		} else {
			v.problem.Set("Không tự lưu được tọa độ: " + err.Error())
		}
		return
	}
	v.boxes[i].rect = current
	v.problem.Set("")
	clear(v.classes)
	v.revision.Set(v.revision.Peek() + 1)
	ui.Current().Toast(fmt.Sprintf("Đã lưu tọa độ vùng %s", v.boxes[i].id))
}

func (v *sheet) choose(i int, reveal bool) {
	if i < 0 || i >= len(v.boxes) {
		return
	}
	v.selected.Set(i)
	if !v.stackOpen.Peek() {
		v.activeLayer.Set(0)
	}
	if v.showLayers.Peek() && !v.stackOpen.Peek() && v.rows[i].Valid() {
		v.rows[i].ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
	if !reveal {
		return
	}
	t := v.transform()
	target := v.displayRect(i)
	b := t.box(target)
	r := v.stage.Bounds()
	if b.X < 8 || b.Y < 8 || b.X+b.W > r.W-8 || b.Y+b.H > r.H-8 {
		k := min(t.k, (r.W-32)/float32(target.Dx()), (r.H-32)/float32(target.Dy()))
		v.focus(i, k)
	}
}

func (v *sheet) focus(i int, k float32) { v.focusRect(v.displayRect(i), k) }

func (v *sheet) focusRect(b image.Rectangle, k float32) {
	r := v.stage.Bounds()
	v.cam.Set(camera{k * ui.Current().Scale().Peek(), (r.W - float32(b.Min.X+b.Max.X)*k) / 2, (r.H - float32(b.Min.Y+b.Max.Y)*k) / 2})
}

func (v *sheet) draggableRegion(pt ui.Point) int {
	i := v.hitRegion(pt, false)
	if i >= 0 && (v.showsCaption(i) || len(v.letters) == 0 && v.frames.Peek()) {
		return i
	}
	return -1
}

func (v *sheet) onPointer(e ui.PointerEvent, order []int) {
	if e.Button == 1 {
		return
	}
	if v.tool.Peek() != moveTool {
		v.artPointer(e)
		return
	}
	pt := ui.Point{X: e.X, Y: e.Y}
	switch e.Kind {
	case ui.PointerPress:
		v.start, v.prev, v.dragged = pt, pt, false
		v.selectMods = e.Mods
		v.clicks = e.Clicks
		v.selecting = e.Button == 0 && e.Mods&ui.Shift != 0 && len(v.letters) != 0
		if i, rect, edges := v.resizeHandle(pt); e.Button == 0 && !v.selecting && e.Mods != ui.Ctrl && edges != 0 {
			v.resizing, v.resizeIndex, v.resizeEdges = true, i, edges
			v.resizeRect = rect
			v.start, v.previewRect = pt, v.resizeRect
			v.dragged = true
			return
		}
	case ui.PointerMove:
		if v.resizing {
			v.updateResize(pt)
			return
		}
		dx, dy := pt.X-v.start.X, pt.Y-v.start.Y
		if !v.dragged && dx*dx+dy*dy < 9 {
			return
		}
		if v.selecting {
			v.dragged, v.prev = true, pt
			v.stage.Repaint()
			return
		}
		if !v.dragged && e.Button == 0 && !v.busy.Peek() && v.batchPage.Peek() == 0 {
			if id := v.hitFreeText(v.start, order); id > 0 {
				e := v.layer(id)
				v.activeLayer.Set(id)
				v.resizing, v.dragged, v.resizeIndex, v.resizeEdges = true, true, -id, 0
				v.resizeRect = e.pixels.Rect
				v.dragPreview(id, e.pixels)
				v.updateResize(pt)
				return
			}
			if i := v.draggableRegion(v.start); i >= 0 {
				rect := v.displayRect(i)
				v.selectRegion(i, false, false)
				if v.showsCaption(i) {
					v.activeLayer.Set(-i - 1)
				}
				v.resizing, v.dragged, v.resizeIndex, v.resizeEdges = true, true, i, 0
				v.resizeRect = rect
				if len(v.letters) > 0 {
					v.dragPreview(-i-1, v.letters[i].pixels)
				}
				v.updateResize(pt)
				return
			}
		}
		v.dragged = true
		t := v.transform()
		v.cam.Set(camera{t.k * ui.Current().Scale().Peek(), t.left + pt.X - v.prev.X, t.top + pt.Y - v.prev.Y})
		v.prev = pt
	case ui.PointerRelease:
		add := v.selecting
		v.selecting = false
		if v.resizing {
			v.updateResize(pt)
			v.finishResize()
			return
		}
		if v.dragged {
			if add {
				v.prev = pt
				v.selectArea()
				v.stage.Repaint()
			}
			return
		}
		if e.Button == 0 && v.selectMods == ui.Ctrl {
			v.typeInBubble(v.transform().pixel(v.start.X, v.start.Y))
			return
		}
		double := max(e.Clicks, v.clicks) >= 2
		if id := v.hitFreeText(pt, order); id > 0 && !add {
			v.activeLayer.Set(id)
			v.stackOpen.Set(true)
			if double {
				v.editFreeText(id, image.Rectangle{})
			}
			return
		}
		v.activeLayer.Set(0)
		if i := v.hitRegion(pt, true); i >= 0 {
			v.selectRegion(i, false, add)
			if !add && v.showsCaption(i) {
				v.activeLayer.Set(-i - 1)
			}
			if double && !add && v.hasLayer(-i-1) {
				v.openCaption(i, false)
			} else if double && !add {
				v.inspect(i)
			}
			return
		}
		if add {
			return
		}
		v.clearMarks()
		if double {
			pos := v.transform().pixel(pt.X, pt.Y)
			for i := range v.letters {
				if pos.In(v.boxes[i].rect) {
					v.choose(i, false)
					v.openCaption(i, false)
					return
				}
			}
			v.fit()
		}
	case ui.PointerCancel:
		v.selecting = false
		v.dragBase, v.dragType = nil, nil
		v.stage.Repaint()
		v.resizing = false
		v.dragged = false
	}
}

func (v *sheet) inspect(i int) {
	v.inspectRect(v.displayRect(i))
}

func (v *sheet) inspectRect(b image.Rectangle) {
	r := v.stage.Bounds()
	v.focusRect(b, min(12/ui.Current().Scale().Peek(), r.W*.72/float32(b.Dx()), r.H*.7/float32(b.Dy())))
}

func (v *sheet) stageView() {
	ui.Box().Ref(&v.stage).Focusable().FocusRing(false).Label("Ảnh gốc").IgnoreInput(v.switching).Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(s.Hex("#1b1b1b")), s.Overflow(s.Clip)).
		PopoverMenu(v.canvasMenu).
		OnScroll(v.scrollZoom).OnPinch(func(e ui.Pinch) { v.zoomAt(e.X, e.Y, e.Scale) }).Draw(v.paint)
	v.stagePointer()
	ui.Effect(func() {
		v.cam.Get()
		v.typing.Get()
		v.tool.Get()
		v.activeLayer.Get()
		v.polygon.Get()
		v.stackOpen.Get()
		v.selected.Get()
		for _, m := range v.marked {
			m.Get()
		}
		v.frames.Get()
		v.numbers.Get()
		v.stage.Repaint()
	})
}

func (v *sheet) paint(p *ui.Painter, r ui.Rect) {
	t := v.cam.Peek().project(v.page, r.W, r.H, p.Scale())
	t.left += r.X
	t.top += r.Y
	p.Clip(r, 0, func() {
		pageBox := t.box(image.Rect(0, 0, v.Width, v.Height))
		p.Fill(ui.Rect{X: pageBox.X - 1, Y: pageBox.Y - 1, W: pageBox.W + 2, H: pageBox.H + 3}, s.Hex("#0c0c0c"), 0)
		p.Fill(pageBox, white, 0)
		v.pic.draw(p, r, t)
		if v.typing.Peek() {
			return
		}
		if v.dragType != nil {
			p.Image(v.dragBase, t.box(v.resizeRect), ui.FillBox)
			p.Image(v.dragType, t.box(v.previewRect), ui.FillBox)
		}
		v.paintArt(p, t)
		clear(v.labels)
		if v.selecting && v.dragged {
			area := v.selectionRect()
			area.X += r.X
			area.Y += r.Y
			p.Fill(area, blue.Alpha(.12), 1)
			p.Border(area, blue, 1, 1)
		}
		if !v.frames.Peek() && !v.numbers.Peek() {
			return
		}
		boxes := make([]ui.Rect, len(v.boxes))
		frame := v.textFrame()
		if v.resizing && v.resizeIndex < 0 && v.resizeEdges != 0 {
			frame = v.previewRect
		}
		for i := range v.boxes {
			boxes[i] = t.box(v.displayRect(i))
		}
		if v.resizing && v.resizeIndex >= 0 {
			boxes[v.resizeIndex] = t.box(v.previewRect)
		}
		for i, b := range boxes {
			if !overlap(b, r) || (!frame.Empty() && overlap(b, t.box(frame))) {
				continue
			}
			col := frameBlue
			if v.showsCaption(i) {
				col = s.Hex("#087c69")
			}
			if i == v.selected.Peek() || v.marked[i].Peek() {
				col = frameOrange
			}
			if v.marked[i].Peek() {
				p.Border(ui.Rect{X: b.X - 4, Y: b.Y - 4, W: b.W + 8, H: b.H + 8}, frameBlue, 2, 1)
			}
			if v.frames.Peek() {
				// Draw outside the crop. Its first and last ink pixels remain visible.
				p.Border(ui.Rect{X: b.X - 2, Y: b.Y - 2, W: b.W + 4, H: b.H + 4}, col, 1.5, 0)
				if i == v.selected.Peek() && len(v.letters) == 0 && v.tool.Peek() == moveTool && frame.Empty() {
					drawResizeHandles(p, b, col)
				}
			}
			if v.numbers.Peek() {
				text := v.boxes[i].id
				tag := placeLabel(b, r, max(22, float32(9+len(text)*8)), boxes, v.labels[:i])
				badge(p, tag, text, col)
				v.labels[i] = tag
			}
		}
		for i := range v.labels {
			v.labels[i].X -= r.X
			v.labels[i].Y -= r.Y
		}
	})
}

type handle struct {
	X, Y  float32
	edges resizeEdge
}

func resizeHandles(b ui.Rect) [8]handle {
	return [8]handle{
		{b.X, b.Y, resizeLeft | resizeTop}, {b.X + b.W/2, b.Y, resizeTop}, {b.X + b.W, b.Y, resizeRight | resizeTop},
		{b.X, b.Y + b.H/2, resizeLeft}, {b.X + b.W, b.Y + b.H/2, resizeRight},
		{b.X, b.Y + b.H, resizeLeft | resizeBottom}, {b.X + b.W/2, b.Y + b.H, resizeBottom}, {b.X + b.W, b.Y + b.H, resizeRight | resizeBottom},
	}
}

func drawResizeHandles(p *ui.Painter, b ui.Rect, col s.Color) {
	const size = float32(7)
	for _, point := range resizeHandles(b) {
		handleBox := ui.Rect{X: point.X - size/2, Y: point.Y - size/2, W: size, H: size}
		p.Fill(handleBox, white, 0)
		p.Border(handleBox, col, 1.5, 0)
	}
}

func placeLabel(b, view ui.Rect, w float32, boxes, labels []ui.Rect) ui.Rect {
	const h = 21
	opts := []ui.Rect{
		{X: b.X - 2, Y: b.Y - h - 2, W: w, H: h}, {X: b.X - w - 2, Y: b.Y - 2, W: w, H: h},
		{X: b.X + b.W + 2, Y: b.Y - 2, W: w, H: h}, {X: b.X - 2, Y: b.Y + b.H + 2, W: w, H: h},
		{X: b.X + b.W - w + 2, Y: b.Y - h - 2, W: w, H: h}, {X: b.X + b.W - w + 2, Y: b.Y + b.H + 2, W: w, H: h},
	}
	best, n := opts[0], math.MaxInt
	for _, o := range opts {
		if o.X < view.X || o.Y < view.Y || o.X+w > view.X+view.W || o.Y+h > view.Y+view.H {
			continue
		}
		hits := 0
		for _, other := range boxes {
			if overlap(o, other) {
				hits++
			}
		}
		for _, other := range labels {
			if overlap(o, other) {
				hits++
			}
		}
		if hits == 0 {
			return o
		}
		if hits < n {
			best, n = o, hits
		}
	}
	return best
}

func badge(p *ui.Painter, r ui.Rect, text string, col s.Color) {
	p.Fill(r, col, 2)
	l := p.ShapeText(text, s.Of(s.FontSize(12), s.FontWeight(s.Bold)), 0)
	p.Text(l, r.X+(r.W-l.Width)/2, r.Y+(r.H-l.Height)/2, white)
}

func (v *sheet) withoutLayer(id int, rect image.Rectangle) *ui.Bitmap {
	base := image.NewRGBA(rect.Sub(rect.Min))
	v.render(base, v.pic.original, rect, id, true)
	return ui.NewBitmap(base).Pixelated()
}

func (v *sheet) dragPreview(id int, pixels *image.NRGBA) {
	v.dragBase = v.withoutLayer(id, pixels.Rect)
	v.dragType = ui.NewBitmap(pixels).Pixelated()
}

func (v *sheet) hitFreeText(pt ui.Point, ids []int) int {
	if len(v.edits) == 0 {
		return 0
	}
	pos := v.transform().pixel(pt.X, pt.Y)
	for i := len(ids) - 1; i >= 0; i-- {
		id := ids[i]
		e := v.layer(id)
		if e.hidden || !pos.In(e.pixels.Rect) {
			continue
		}
		if id < 0 && !v.hideTranslations {
			return 0
		}
		if id > 0 && e.text != nil {
			return id
		}
	}
	return 0
}
