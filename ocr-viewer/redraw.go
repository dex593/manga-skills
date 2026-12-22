package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/vector"
)

func isManualLayer(name string) bool {
	kind, _, _ := strings.Cut(name, " ")
	switch kind {
	case "Selection", "Paint", "Brush", "Clone", "Fill", "Redraw", "Text", "Repair":
		return true
	}
	return false
}

func checkArea(r image.Rectangle) error {
	if r.Empty() {
		return errors.New("vùng chọn trống")
	}
	if r.Dx() > 16_000_000/r.Dy() {
		return errors.New("vùng sửa vượt 16 triệu pixel, hãy chọn vùng nhỏ hơn")
	}
	return nil
}

func regionMask(points []image.Point, freehand bool) (*image.Alpha, error) {
	r := pointBox(points)
	if err := checkArea(r); err != nil {
		return nil, err
	}
	mask := image.NewAlpha(r)
	if !freehand {
		draw.Draw(mask, r, image.Opaque, image.Point{}, draw.Src)
		return mask, nil
	}
	if len(points) < 3 {
		return nil, errors.New("kéo một đường khép kín quanh vùng muốn sửa")
	}
	z := vector.NewRasterizer(r.Dx(), r.Dy())
	for i, pt := range points {
		pt = pt.Sub(r.Min)
		x, y := float32(pt.X)+.5, float32(pt.Y)+.5
		if i == 0 {
			z.MoveTo(x, y)
		} else {
			z.LineTo(x, y)
		}
	}
	z.ClosePath()
	z.Draw(mask, r, image.Opaque, image.Point{})
	for _, a := range mask.Pix {
		if a != 0 {
			return mask, nil
		}
	}
	return nil, errors.New("vùng Lasso không có diện tích")
}

// Walk horizontal runs so the frontier stays small even for a solid bubble.
func wandMask(src *image.NRGBA, seed image.Point, limit int) (*image.Alpha, error) {
	if !seed.In(src.Rect) {
		return nil, errors.New("chọn một điểm trong ảnh")
	}
	limit = clampInt(limit, 0, 255)
	base := src.NRGBAAt(seed.X, seed.Y)
	visited := image.NewAlpha(src.Rect)
	match := func(x, y int) bool {
		if !image.Pt(x, y).In(src.Rect) || visited.AlphaAt(x, y).A != 0 {
			return false
		}
		c := src.NRGBAAt(x, y)
		return colorDistance(c, base) <= limit && absInt(int(c.A)-int(base.A)) <= limit
	}
	var bounds image.Rectangle
	todo := []image.Point{seed}
	for len(todo) > 0 {
		pt := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		x, y := pt.X, pt.Y
		if !match(x, y) {
			continue
		}
		for match(x-1, y) {
			x--
		}
		start := x
		above, below := false, false
		for ; match(x, y); x++ {
			visited.SetAlpha(x, y, color.Alpha{A: 255})
			up, down := match(x, y-1), match(x, y+1)
			if up && !above {
				todo = append(todo, image.Pt(x, y-1))
			}
			if down && !below {
				todo = append(todo, image.Pt(x, y+1))
			}
			above, below = up, down
		}
		bounds = bounds.Union(image.Rect(start, y, x, y+1))
		if err := checkArea(bounds); err != nil {
			return nil, err
		}
	}
	mask := image.NewAlpha(bounds)
	draw.Draw(mask, bounds, visited, bounds.Min, draw.Src)
	return mask, nil
}

// A stroke samples the page before the stroke, including when the two paths overlap.
type brushStroke struct {
	pixels *image.NRGBA
	source *image.NRGBA
	erase  *image.NRGBA
	target int
	offset image.Point
	ink    color.NRGBA
	radius float64
	clip   *image.Alpha
	bounds image.Rectangle
	dirty  image.Rectangle
}

func (b *brushStroke) line(from, to image.Point) error {
	d := to.Sub(from)
	r := int(math.Ceil(b.radius))
	area := image.Rect(from.X, from.Y, to.X, to.Y).Inset(-r - 1).Intersect(b.bounds)
	if b.clip != nil {
		area = area.Intersect(b.clip.Rect)
	}
	if area.Empty() {
		return nil
	}
	if b.pixels == nil || !area.In(b.pixels.Rect) {
		grown := area.Inset(-32).Intersect(b.bounds)
		if b.pixels != nil {
			grown = grown.Union(b.pixels.Rect)
		}
		if err := checkArea(grown); err != nil {
			return err
		}
		next := image.NewNRGBA(grown)
		if b.pixels != nil {
			draw.Draw(next, b.pixels.Rect, b.pixels, b.pixels.Rect.Min, draw.Src)
		}
		b.pixels = next
	}
	steps := max(1, int(math.Ceil(math.Hypot(float64(d.X), float64(d.Y))/max(1, b.radius*.35))))
	for j := 0; j <= steps; j++ {
		center := from.Add(d.Mul(j).Div(steps))
		box := image.Rect(center.X-r, center.Y-r, center.X+r+1, center.Y+r+1).Intersect(area)
		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				coverage := min(1, b.radius+.5-math.Hypot(float64(x-center.X), float64(y-center.Y)))
				if coverage <= 0 {
					continue
				}
				if b.clip != nil {
					coverage *= float64(b.clip.AlphaAt(x, y).A) / 255
				}
				c := b.ink
				if b.source != nil {
					c = b.source.NRGBAAt(x+b.offset.X, y+b.offset.Y)
				}
				c.A = uint8(math.Round(float64(c.A) * coverage))
				// Ignore eraser coverage too faint to change even one alpha level.
				if b.erase != nil && int(b.erase.NRGBAAt(x, y).A)*int(c.A) < 128 {
					continue
				}
				if c.A > b.pixels.NRGBAAt(x, y).A {
					b.pixels.SetNRGBA(x, y, c)
					b.dirty = b.dirty.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
	}
	return nil
}

func (p *page) paintLayer() int {
	for i, e := range p.edits {
		if strings.HasPrefix(e.name, "Paint ") {
			return i + 1
		}
	}
	return 0
}

func copyPixels(src *image.NRGBA, r image.Rectangle) *image.NRGBA {
	dst := image.NewNRGBA(r)
	draw.Draw(dst, r, src, r.Min, draw.Src)
	return dst
}

func (b *brushStroke) apply(dst *image.NRGBA) {
	if b.erase == nil {
		draw.Draw(dst, b.dirty, b.pixels, b.dirty.Min, draw.Over)
		return
	}
	for y := b.dirty.Min.Y; y < b.dirty.Max.Y; y++ {
		for x := b.dirty.Min.X; x < b.dirty.Max.X; x++ {
			a := b.pixels.NRGBAAt(x, y).A
			if a == 0 {
				continue
			}
			c := dst.NRGBAAt(x, y)
			c.A = shadeByte(float64(c.A) * float64(255-a) / 255)
			if c.A == 0 {
				c = color.NRGBA{}
			}
			dst.SetNRGBA(x, y, c)
		}
	}
}

func (v *sheet) previewStroke(b *brushStroke) {
	// Composite in stack order so erasing reveals the layers below the target.
	p := *v.page
	p.edits = slices.Clone(p.edits)
	if b.target == 0 {
		p.edits = append(p.edits, patch{pixels: b.pixels})
		p.syncOrder()
	} else {
		e := &p.edits[b.target-1]
		e.pixels = copyPixels(e.pixels, b.dirty)
		b.apply(e.pixels)
	}
	preview := image.NewRGBA(b.dirty)
	p.render(preview, v.pic.original, b.dirty, 0, true)
	v.strokePreview = ui.NewBitmap(preview).Pixelated()
}

func (v *sheet) commitStroke(b *brushStroke) {
	if b.target == 0 {
		v.addManual("Paint", copyPixels(b.pixels, b.dirty), nil)
		return
	}
	e := &v.edits[b.target-1]
	old := e.pixels
	// Keep just the overwritten pixels, even for a paint layer spanning a long page.
	before := copyPixels(old, old.Rect.Intersect(b.dirty))
	v.layerHistory = append(v.layerHistory, layerUndo{after: len(v.edits), edit: b.target, bounds: old.Rect, before: patch{pixels: before}})
	e.pixels = copyPixels(old, old.Rect.Union(b.dirty))
	b.apply(e.pixels)
	e.blob = ""
	v.unsaved = true
	v.activeLayer.Set(b.target)
	v.stackOpen.Set(true)
	v.problem.Set("")
	v.repaintArt(b.dirty)
}

func (v *sheet) addManual(kind string, pixels *image.NRGBA, mask *image.Alpha) {
	v.applyChanges([]patch{{name: fmt.Sprintf("%s %d", kind, len(v.edits)+1), pixels: pixels, remaining: mask}})
	v.activeLayer.Set(len(v.edits))
	v.stackOpen.Set(true)
	v.problem.Set("")
}

func (v *sheet) cleanMask(mask *image.Alpha) {
	if !mask.Opaque() && mask.Rect.Dx()*mask.Rect.Dy() <= 2_000_000 {
		if paint := selectionPaint(v.pic.img, mask); paint != nil {
			v.commitRedraw(paint)
			return
		}
	}
	class, err := classifyRegion(v.pic.img, mask.Rect)
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if class.Kind == regionSimple || class.Kind == regionBlank {
		if class.paint == nil {
			class.paint = image.NewNRGBA(mask.Rect)
		}
		cleanPaper(v.pic.img, class.paint, mask)
	}
	if class.paint == nil {
		v.problem.Set("Không thấy chữ trên nền trơn. Thử khoanh sát chữ hơn, dùng cọ hoặc Clone Stamp.")
		return
	}
	e := maskedPatch("", class.paint, mask.Rect.Min, mask)
	v.commitRedraw(e.pixels)
}

func (v *sheet) commitRedraw(pixels *image.NRGBA) {
	for i := 3; i < len(pixels.Pix); i += 4 {
		if pixels.Pix[i] != 0 {
			v.addManual("Redraw", pixels, nil)
			return
		}
	}
	v.problem.Set("")
	ui.Current().Toast("Không có chữ cần xóa trong vùng chọn.")
}

// The wand tolerance finds the outline, but also admits pale remnants of
// lettering. Estimate the paper away from the ink and leave gradients alone.
func paperColor(src, paint *image.NRGBA, area *image.Alpha) (color.NRGBA, bool) {
	var hist [3][256]int
	n := 0
	r := area.Rect
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if area.AlphaAt(x, y).A == 0 || (paint != nil && paint.NRGBAAt(x, y).A != 0) {
				continue
			}
			c := src.NRGBAAt(x, y)
			if c.A != 255 {
				continue
			}
			hist[0][c.R]++
			hist[1][c.G]++
			hist[2][c.B]++
			n++
		}
	}
	if n < 64 {
		return color.NRGBA{}, false
	}
	paper := color.NRGBA{A: 255}
	for k, channel := range []*byte{&paper.R, &paper.G, &paper.B} {
		left := (n + 1) / 2
		for left > hist[k][*channel] {
			left -= hist[k][*channel]
			(*channel)++
		}
		closeN, near, paperN := 0, 0, 0
		for value, count := range &hist[k] {
			d := absInt(value - int(*channel))
			if d <= 2 {
				closeN += count
			}
			if d <= 12 {
				near += count
			}
			if d <= 24 {
				paperN += count
			}
		}
		if closeN*2 < n || near*10 < paperN*9 {
			return color.NRGBA{}, false
		}
	}
	return paper, true
}

func cleanPaper(src, paint *image.NRGBA, area *image.Alpha) (color.NRGBA, bool) {
	paper, ok := paperColor(src, paint, area)
	if !ok {
		return paper, false
	}
	r := area.Rect
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if area.AlphaAt(x, y).A == 0 || paint.NRGBAAt(x, y).A != 0 {
				continue
			}
			c := src.NRGBAAt(x, y)
			if c.A == 255 && c != paper && colorDistance(c, paper) <= 24 {
				paint.SetNRGBA(x, y, paper)
			}
		}
	}
	return paper, true
}

// Use the lasso itself as the fence. Its bounding box can include a panel
// border or a character's face that is unrelated to the selected lettering.
func selectionPaint(src *image.NRGBA, area *image.Alpha) *image.NRGBA {
	paper, ok := paperColor(src, nil, area)
	if !ok {
		return nil
	}
	r := area.Rect
	bg := image.NewAlpha(r)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			if area.AlphaAt(x, y).A != 0 && c.A == 255 && colorDistance(c, paper) <= 24 {
				bg.SetAlpha(x, y, color.Alpha{A: 255})
			}
		}
	}
	ink, core, err := enclosedInk(bg, area)
	if err != nil {
		return nil
	}
	for i, a := range core.Pix {
		if a != 0 {
			pt := r.Min.Add(image.Pt(i%r.Dx(), i/r.Dx()))
			if src.NRGBAAt(pt.X, pt.Y) != paper {
				ink.Pix[i] = 255
			}
		}
		if ink.Pix[i] != 0 {
			ink.Pix[i] = area.AlphaAt(r.Min.X+i%r.Dx(), r.Min.Y+i/r.Dx()).A
		}
	}
	return maskedPatch("", image.NewUniform(paper), image.Point{}, ink).pixels
}

// Return the enclosed ink and a separate background mask for halo removal.
// A gap in the outline that reaches a page edge must not clean the whole page.
func bubbleInk(bg *image.Alpha, bounds image.Rectangle) (ink, interior *image.Alpha, err error) {
	r := bg.Rect
	if !r.In(bounds.Inset(1)) || r.Dx()*r.Dy() > 2_000_000 {
		return nil, nil, errors.New("bóng thoại hở hoặc quá lớn. Kéo khung quanh phần chữ cần xóa")
	}
	return enclosedInk(bg, nil)
}

func enclosedInk(bg, fence *image.Alpha) (ink, interior *image.Alpha, err error) {
	r := bg.Rect
	mask := image.NewAlpha(r)
	var queue []image.Point
	push := func(x, y int) {
		if image.Pt(x, y).In(r) && bg.AlphaAt(x, y).A == 0 && mask.AlphaAt(x, y).A == 0 {
			mask.SetAlpha(x, y, color.Alpha{A: 255})
			queue = append(queue, image.Pt(x, y))
		}
	}
	for x := r.Min.X; x < r.Max.X; x++ {
		push(x, r.Min.Y)
		push(x, r.Max.Y-1)
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		push(r.Min.X, y)
		push(r.Max.X-1, y)
	}
	if fence != nil {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if fence.AlphaAt(x, y).A == 0 {
					push(x, y)
				}
			}
		}
	}
	for len(queue) > 0 {
		at := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		push(at.X-1, at.Y)
		push(at.X+1, at.Y)
		push(at.X, at.Y-1)
		push(at.X, at.Y+1)
	}
	// At this point mask marks the exterior, including lines connected to it.
	core := expandMask(mask, 2)
	inset := r.Inset(2)
	count := 0
	for i, a := range bg.Pix {
		pt := r.Min.Add(image.Pt(i%r.Dx(), i/r.Dx()))
		if a != 0 && core.Pix[i] == 0 && pt.In(inset) {
			core.Pix[i] = 255
		} else {
			core.Pix[i] = 0
		}
		if a == 0 && mask.Pix[i] == 0 {
			mask.Pix[i] = 255
			count++
		} else {
			mask.Pix[i] = 0
		}
	}
	if count > len(bg.Pix)/2 {
		return nil, nil, errors.New("hãy bấm phần nền trống bên trong bóng thoại hoặc kéo quanh chữ")
	}
	return mask, core, nil
}

func (v *sheet) bubbleAt(pos image.Point) (ink, core *image.Alpha, err error) {
	img := v.pic.img
	bg, err := wandMask(img, pos, int(v.wandLimit.Peek()))
	if err != nil {
		return nil, nil, err
	}
	return bubbleInk(bg, img.Rect)
}

// An inscribed rectangle skips tails and corners.
// Include enclosed ink so existing lettering does not split the frame.
func bubbleTextRect(ink, core *image.Alpha, at image.Point) image.Rectangle {
	r := measureBubble(core, ink).chamber(at)
	if r.Empty() {
		return r
	}
	at = r.Min.Add(r.Size().Div(2))
	heights := make([]int, r.Dx()+1)
	stack := make([]int, 0, r.Dx()+1)
	var best image.Rectangle
	bestScore := 0.
	for y := r.Min.Y; y < r.Max.Y; y++ {
		stack = stack[:0]
		for x := 0; x <= r.Dx(); x++ {
			if x < r.Dx() {
				i := core.PixOffset(r.Min.X+x, y)
				if core.Pix[i] != 0 || ink.Pix[i] != 0 {
					heights[x]++
				} else {
					heights[x] = 0
				}
			}
			// A shorter column closes every taller rectangle to its left.
			for len(stack) > 0 && heights[stack[len(stack)-1]] > heights[x] {
				h := heights[stack[len(stack)-1]]
				stack = stack[:len(stack)-1]
				left := 0
				if len(stack) > 0 {
					left = stack[len(stack)-1] + 1
				}
				if h < minTextSide || x-left < minTextSide {
					continue
				}
				// Prefer a large rectangle centered on the opened chamber.
				box := image.Rect(r.Min.X+left, y+1-h, r.Min.X+x, y+1)
				dx := float64(2*at.X+1-box.Min.X-box.Max.X) / float64(box.Dx())
				dy := float64(2*at.Y+1-box.Min.Y-box.Max.Y) / float64(h)
				if score := float64(box.Dx()*h) / (1 + dx*dx + dy*dy); score > bestScore {
					best, bestScore = box, score
				}
			}
			stack = append(stack, x)
		}
	}
	short := min(best.Dx(), best.Dy())
	return best.Inset(min(short/24, max(0, (short-minTextSide)/2)))
}

func (v *sheet) cleanBubble(pos image.Point) {
	img := v.pic.img
	mask, core, err := v.bubbleAt(pos)
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	paint := image.NewNRGBA(mask.Rect)
	fill, flat := cleanPaper(img, paint, core)
	if !flat {
		fill = img.NRGBAAt(pos.X, pos.Y)
	}
	draw.DrawMask(paint, mask.Rect, image.NewUniform(fill), image.Point{}, mask, mask.Rect.Min, draw.Over)
	v.commitRedraw(paint)
}
