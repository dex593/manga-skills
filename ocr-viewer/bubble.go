package main

import (
	"image"
	"image/draw"
	"math"
)

// TypeR Studio's opening and neck tests, using a 3-4 chamfer distance
// (three units per pixel). The zero rim is outside even for a solid rectangle.
type bubbleDepth struct {
	rect   image.Rectangle
	stride int
	dist   []int32
}

func measureBubble(mask, ink *image.Alpha) bubbleDepth {
	r := mask.Rect
	w := r.Dx() + 2
	d := make([]int32, w*(r.Dy()+2))
	for y := range r.Dy() {
		for x := range r.Dx() {
			j := y*mask.Stride + x
			if mask.Pix[j] == 0 && (ink == nil || ink.Pix[y*ink.Stride+x] == 0) {
				continue
			}
			i := (y+1)*w + x + 1
			d[i] = min(d[i-1]+3, d[i-w]+3, d[i-w-1]+4, d[i-w+1]+4)
		}
	}
	for i := len(d) - w - 2; i > w; i-- {
		if d[i] != 0 {
			d[i] = min(d[i], d[i+1]+3, d[i+w]+3, d[i+w-1]+4, d[i+w+1]+4)
		}
	}
	return bubbleDepth{r, w, d}
}

// Erode, keep the connected core closest to the click, then restore its
// bounds by the same radius. A speech tail cannot pull the center sideways.
func (b bubbleDepth) opened(at image.Point, radius int, bounds image.Rectangle) image.Rectangle {
	limit := 3 * radius
	local := at.Sub(b.rect.Min).Add(image.Pt(1, 1))
	seed := local.Y*b.stride + local.X
	if int(b.dist[seed]) <= limit {
		best := math.MaxInt
		for i, depth := range b.dist {
			if int(depth) > limit {
				dx, dy := i%b.stride-local.X, i/b.stride-local.Y
				if delta := dx*dx + dy*dy; delta < best {
					best, seed = delta, i
				}
			}
		}
		if int(b.dist[seed]) <= limit {
			return image.Rectangle{}
		}
	}
	w := b.stride
	safe := bounds.Inset(radius).Sub(b.rect.Min).Add(image.Pt(1, 1))
	queue := []int{seed}
	defer func() {
		for _, i := range queue {
			b.dist[i] = -b.dist[i]
		}
	}()
	b.dist[seed] = -b.dist[seed]
	x0, y0, x1, y1 := w, b.rect.Dy()+2, 0, 0
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		x, y := i%w, i/w
		if !image.Pt(x, y).In(safe) {
			return image.Rectangle{}
		}
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		for _, j := range [...]int{i - 1, i + 1, i - w, i + w} {
			if int(b.dist[j]) > limit {
				b.dist[j] = -b.dist[j]
				queue = append(queue, j)
			}
		}
	}
	return image.Rect(x0-1, y0-1, x1, y1).Inset(-radius).Add(b.rect.Min).Intersect(b.rect)
}

func (b bubbleDepth) chamber(at image.Point) image.Rectangle {
	if !at.In(b.rect) {
		return image.Rectangle{}
	}
	short := min(b.rect.Dx(), b.rect.Dy())
	var body image.Rectangle
	for radius := min(short/2-1, max(4, (short+5)/10)); radius > 0; radius /= 2 {
		body = b.opened(at, radius, b.rect)
		if body.Dx() >= minTextSide && body.Dy() >= minTextSide {
			break
		}
	}
	if body.Empty() {
		return body
	}
	// Climb away from the wall to the local depth peak. A neck below
	// 85% of this depth can separate two lobes, including diagonal pairs.
	w := b.stride
	p := at.Sub(b.rect.Min).Add(image.Pt(1, 1))
	peak := p.Y*w + p.X
	for {
		next := peak
		for _, j := range [...]int{peak - 1, peak + 1, peak - w, peak + w, peak - w - 1, peak - w + 1, peak + w - 1, peak + w + 1} {
			if b.dist[j] > b.dist[next] {
				next = j
			}
		}
		if next == peak {
			break
		}
		peak = next
	}
	// Allow one pixel of rounding at a nearly flat neck.
	radius := int(b.dist[peak])*85/300 - 1
	if radius < minTextSide/2 {
		return body
	}
	center := b.rect.Min.Add(image.Pt(peak%w-1, peak/w-1))
	lobe := b.opened(center, radius, b.rect)
	if lobe == body {
		return body
	}
	var other image.Point
	var depth int32
	for i, d := range b.dist {
		if d > depth {
			pt := b.rect.Min.Add(image.Pt(i%w-1, i/w-1))
			if pt.In(body) && !pt.In(lobe) {
				other, depth = pt, d
			}
		}
	}
	if depth < b.dist[peak]/3 {
		return body
	}
	// Judge a pair by its smaller chamber, including when the click was
	// inside the larger one. Ignore the small bumps of cloud balloons.
	if depth < b.dist[peak] {
		lobe = b.opened(center, max(1, int(depth)*85/300-1), b.rect)
	}
	if other.In(lobe) {
		return body
	}
	return lobe
}

// Only the text tool may bridge a broken outline. Never widen the area
// that the cleaner is authorized to paint.
func textBubble(img *image.NRGBA, at image.Point, limit int) image.Rectangle {
	// Bound the flood on long strips. A component reaching this window's
	// edge needs the same gap test as one reaching the edge of the page.
	window := img.Rect
	if window.Dx()*window.Dy() > 2_000_000 {
		window = image.Rectangle{Min: at, Max: at}.Inset(-700).Intersect(window)
	}
	src, ok := img.SubImage(window).(*image.NRGBA)
	if !ok || !at.In(window) {
		return image.Rectangle{}
	}
	bg, err := wandMask(src, at, limit)
	if err != nil {
		return image.Rectangle{}
	}
	// A click on a stroke can land in a tiny component. Probe just past
	// the stroke, accepting only a background that encloses the click.
	if min(bg.Rect.Dx(), bg.Rect.Dy()) < minTextSide+4 {
		r := bg.Rect.Inset(-2)
		for _, seed := range [...]image.Point{{r.Min.X, at.Y}, {r.Max.X - 1, at.Y}, {at.X, r.Min.Y}, {at.X, r.Max.Y - 1}} {
			other, probeErr := wandMask(src, seed, limit)
			if probeErr != nil || !at.In(other.Rect) || min(other.Rect.Dx(), other.Rect.Dy()) < minTextSide+4 {
				continue
			}
			bg = other
			break
		}
	}
	if !bg.Rect.In(window.Inset(1)) {
		depth := measureBubble(bg, nil)
		var closed image.Rectangle
		last := 0
		for _, permille := range [...]int{4, 8, 12, 16, 20, 25, 30} {
			radius := max(1, (img.Rect.Dx()*permille+500)/1000)
			if radius == last {
				continue
			}
			last = radius
			r := depth.opened(at, radius, window.Inset(1))
			if at.In(r) {
				closed = r
				break
			}
		}
		if closed.Empty() {
			return image.Rectangle{}
		}
		cut := image.NewAlpha(closed)
		draw.Draw(cut, closed, bg, closed.Min, draw.Src)
		bg = cut
	}
	ink, core, err := bubbleInk(bg, window)
	if err != nil || bg.AlphaAt(at.X, at.Y).A == 0 && ink.AlphaAt(at.X, at.Y).A == 0 {
		return image.Rectangle{}
	}
	return bubbleTextRect(ink, core, at)
}
