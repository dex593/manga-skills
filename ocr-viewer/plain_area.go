package main

import (
	"image"
	"image/color"
	"math"
)

// An OCR box is the maximum writable selection. Its neighbors are excluded
// from the sampling band, even if their lettering touches it.
func plainArea(src *image.NRGBA, mask, full *image.Alpha, boxes []region, grow int) *image.NRGBA {
	b, page := mask.Rect, src.Bounds()
	band := max(6, grow+3)
	frame := b.Inset(-band).Intersect(page)
	g := window{frame.Dx(), frame.Dy()}
	n := g.w * g.h
	if n > 2_000_000 {
		return nil
	}
	pos := func(i int) image.Point { return image.Pt(i%g.w+frame.Min.X, i/g.w+frame.Min.Y) }
	index := func(x, y int) int { return (y-frame.Min.Y)*g.w + x - frame.Min.X }
	blocked := make([]bool, n)
	for _, other := range boxes {
		if other.rect == full.Rect {
			continue
		}
		v := other.rect.Intersect(frame)
		for y := v.Min.Y; y < v.Max.Y; y++ {
			for x := v.Min.X; x < v.Max.X; x++ {
				blocked[index(x, y)] = true
			}
		}
	}
	inside := make([]bool, n)
	queue := make([]int, 0, n)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if mask.AlphaAt(x, y).A == 0 {
				continue
			}
			i := index(x, y)
			inside[i] = true
			queue = append(queue, i)
		}
	}
	if len(queue) == 0 {
		return nil
	}
	// Chessboard distance gives the same square rings as TypeR's mask dilation.
	distance := make([]int, n)
	for _, i := range queue {
		distance[i] = -1
	}
	start := len(queue)
	for head := 0; head < len(queue); head++ {
		d := max(distance[queue[head]], 0) + 1
		if d > band {
			break
		}
		g.neighbors(queue[head], func(j int) {
			if distance[j] == 0 {
				distance[j] = d
				queue = append(queue, j)
			}
		})
	}
	midX, midY := float64(b.Min.X+b.Max.X)/2, float64(b.Min.Y+b.Max.Y)/2
	scale := float64(max(b.Dx(), b.Dy()))/2 + float64(band)
	uv := func(p image.Point) (float64, float64) {
		return (float64(p.X) - midX) / scale, (float64(p.Y) - midY) / scale
	}
	samples := make([]fitSample, 0, len(queue)-start)
	for _, i := range queue[start:] {
		pt := pos(i)
		if blocked[i] || full.AlphaAt(pt.X, pt.Y).A != 0 {
			continue
		}
		px := src.NRGBAAt(pt.X, pt.Y)
		if px.A != 255 {
			return nil
		}
		u, v := uv(pt)
		samples = append(samples, fitSample{index: i, distance: distance[i], u: float64(float32(u)), v: float64(float32(v)), pixel: channels(px)})
	}
	flat, bg := g.background(samples, band)
	if bg != nil {
		var bounds [2]rgb
		for k := range 3 {
			bounds[0][k] = 255
		}
		measured := bounds
		for i := range samples {
			p := &samples[i]
			if !p.use {
				continue
			}
			for k, value := range p.pixel {
				measured[0][k] = min(measured[0][k], value)
				measured[1][k] = max(measured[1][k], value)
			}
		}
		for _, i := range queue[:start] {
			for k, value := range bg.at(uv(pos(i))) {
				bounds[0][k] = min(bounds[0][k], value)
				bounds[1][k] = max(bounds[1][k], value)
			}
		}
		spread := 0.0
		for k := range 3 {
			if bounds[0][k] < measured[0][k]-tolerance || bounds[1][k] > measured[1][k]+tolerance {
				bg = nil
				break
			}
			spread = max(spread, bounds[1][k]-bounds[0][k])
		}
		if spread <= 6 && flat != nil {
			bg = nil
		}
	}
	shaded := bg != nil
	if !shaded {
		bg = flat
	}
	if bg == nil {
		return nil
	}
	judge(samples, bg, tolerance)
	marked := make([]bool, n)
	for i := range samples {
		p := &samples[i]
		if !p.use && !p.line {
			marked[p.index] = true
		}
	}
	if g.tone(marked, len(samples), band) {
		return nil
	}
	off := make([]bool, n)
	for i := range n {
		p := pos(i)
		c := src.NRGBAAt(p.X, p.Y)
		if inside[i] && c.A != 255 {
			return nil
		}
		off[i] = difference(channels(c), bg.at(uv(p))) > tolerance
	}
	// An outlined halftone can sit entirely inside a white box.
	if g.tone(slicesOfInk(off, inside), start, band) {
		return nil
	}
	kept := g.preserveLines(off, inside, distance, samples, band, grow+2)
	if kept == nil {
		return nil
	}
	var misses []rgb
	if shaded {
		weights := make([]int, n)
		misses = make([]rgb, n)
		for i := range samples {
			p := &samples[i]
			if !p.use {
				continue
			}
			weights[p.index] = 1
			for k, value := range bg.at(p.u, p.v) {
				misses[p.index][k] = p.pixel[k] - value
			}
		}
		carryResiduals(g, misses, weights)
	}
	out := image.NewNRGBA(b)
	changed := false
	for _, i := range queue[:start] {
		if kept[i] || blocked[i] {
			continue
		}
		p := pos(i)
		target := bg.at(uv(p))
		if shaded {
			for k := range 3 {
				target[k] += misses[i][k]
			}
		}
		px := color.NRGBA{R: shadeByte(target[0]), G: shadeByte(target[1]), B: shadeByte(target[2]), A: 255}
		was := src.NRGBAAt(p.X, p.Y)
		if was != px {
			out.SetNRGBA(p.X, p.Y, px)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return out
}

func shadeByte(v float64) byte { return byte(math.Round(max(0.0, min(255.0, v)))) }
func slicesOfInk(off, inside []bool) []bool {
	out := make([]bool, len(off))
	for i := range out {
		out[i] = off[i] && inside[i]
	}
	return out
}

func (g window) preserveLines(off, inside []bool, dist []int, samples []fitSample, band, limit int) []bool {
	depth := make([]int, len(off))
	var queue []int
	for i, on := range inside {
		if !on {
			continue
		}
		x, y := i%g.w, i/g.w
		if x == 0 || y == 0 || x == g.w-1 || y == g.h-1 || !inside[i-1] || !inside[i+1] || !inside[i-g.w] || !inside[i+g.w] {
			depth[i] = 1
			queue = append(queue, i)
		}
	}
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		g.neighbors(i, func(j int) {
			if inside[j] && depth[j] == 0 {
				depth[j] = depth[i] + 1
				queue = append(queue, j)
			}
		})
	}
	trace := func(rules []bool) ([]bool, int) {
		kept := make([]bool, len(off))
		queue = queue[:0]
		for i, hit := range rules {
			if hit {
				kept[i] = true
				queue = append(queue, i)
			}
		}
		for i := range samples {
			p := &samples[i]
			if p.distance == 1 && !p.use {
				queue = append(queue, p.index)
			}
		}
		deepest := 0
		for head := 0; head < len(queue); head++ {
			g.neighbors(queue[head], func(j int) {
				if inside[j] && off[j] && !kept[j] {
					kept[j] = true
					deepest = max(deepest, depth[j])
					queue = append(queue, j)
				}
			})
		}
		return kept, deepest
	}
	kept, deep := trace(nil)
	if deep <= limit {
		return kept
	}
	rules := g.rules(off, dist, band)
	kept, deep = trace(rules)
	if deep <= limit {
		return kept
	}
	// Only allow a contour that stays clear of deeper, independent letters.
	near := make([]int, len(off))
	queue = queue[:0]
	for i, hit := range kept {
		if hit && !rules[i] && depth[i] > limit {
			near[i] = 1
			queue = append(queue, i)
		}
	}
	letters := math.MaxInt
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		if inside[i] && off[i] && !kept[i] {
			if near[i]-1 < 3 {
				return nil
			}
			if depth[i] > limit {
				letters = min(letters, depth[i])
			}
		}
		if near[i] <= 2*band {
			g.neighbors(i, func(j int) {
				if near[j] == 0 {
					near[j] = near[i] + 1
					queue = append(queue, j)
				}
			})
		}
	}
	if letters == math.MaxInt || deep >= letters {
		return nil
	}
	return kept
}

// Keep thin horizontal/vertical rules connected to the outside of the selection.
func (g window) rules(off []bool, dist []int, band int) []bool {
	thin := make([]bool, len(off))
	runs := func(lines, length, step, stride int) {
		marked := make([]bool, len(off))
		for row := range lines {
			start := 0
			for x := 0; x <= length; x++ {
				if x < length && off[row*stride+x*step] {
					continue
				}
				if x-start >= max(24, 4*band) {
					for j := start; j < x; j++ {
						marked[row*stride+j*step] = true
					}
				}
				start = x + 1
			}
		}
		for x := range length {
			start := 0
			for row := 0; row <= lines; row++ {
				if row < lines && marked[row*stride+x*step] {
					continue
				}
				if row-start <= max(3, (band+1)/2) {
					for j := start; j < row; j++ {
						thin[j*stride+x*step] = true
					}
				}
				start = row + 1
			}
		}
	}
	runs(g.h, g.w, 1, g.w)
	runs(g.w, g.h, g.w, 1)
	out := make([]bool, len(off))
	g.components(thin, func(piece []int) {
		for _, i := range piece {
			if dist[i] >= 0 && (dist[i] == 0 || dist[i] >= band || i%g.w == 0 || i%g.w == g.w-1 || i/g.w == 0 || i/g.w == g.h-1) {
				for _, j := range piece {
					out[j] = true
				}
				return
			}
		}
	})
	return out
}
