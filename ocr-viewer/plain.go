package main

import (
	"image/color"
	"math"
	"slices"
)

// TypeR Studio, web/textmask.js plainOf. A border histogram only seeds the
// letter mask. The final decision comes from pixels around the strokes.
const tolerance = 20

type rgb [3]float64
type surface [6]rgb
type fitSample struct {
	index, distance int
	u, v            float64
	pixel           rgb
	line, use       bool
}

func channels(p color.NRGBA) rgb { return rgb{float64(p.R), float64(p.G), float64(p.B)} }
func difference(a, b rgb) float64 {
	return max(math.Abs(a[0]-b[0]), math.Abs(a[1]-b[1]), math.Abs(a[2]-b[2]))
}
func basis(u, v float64) [6]float64 { return [6]float64{1, u, v, u * u, u * v, v * v} }
func (s *surface) at(u, v float64) rgb {
	var c rgb
	for i, term := range basis(u, v) {
		for k := range c {
			c[k] += s[i][k] * term
		}
	}
	return c
}

// Fit all three channels with the same six-term quadratic, with ridge
// regularization to avoid extrapolating strongly from a narrow strip.
func fitShading(samples []fitSample) (surface, bool) {
	var a [6][9]float64
	count := 0
	for i := range samples {
		p := &samples[i]
		if !p.use {
			continue
		}
		count++
		terms := basis(p.u, p.v)
		for j, t := range terms {
			for k, val := range terms {
				a[j][k] += t * val
			}
			for k, val := range p.pixel {
				a[j][6+k] += t * val
			}
		}
	}
	if count < 12 {
		return surface{}, false
	}
	for i := range 6 {
		ridge := 1e-3
		if i == 0 {
			ridge = 1e-9
		}
		a[i][i] += float64(count) * ridge
	}
	for col := range 6 {
		pivot := col
		for row := col + 1; row < 6; row++ {
			if math.Abs(a[row][col]) > math.Abs(a[pivot][col]) {
				pivot = row
			}
		}
		if math.Abs(a[pivot][col]) < 1e-12 {
			return surface{}, false
		}
		a[col], a[pivot] = a[pivot], a[col]
		for row := range 6 {
			if row == col {
				continue
			}
			f := a[row][col] / a[col][col]
			for j := col; j < 9; j++ {
				a[row][j] -= f * a[col][j]
			}
		}
	}
	var result surface
	for i := range result {
		for k := range 3 {
			result[i][k] = a[i][6+k] / a[i][i]
		}
	}
	return result, true
}

func judge(samples []fitSample, s *surface, keep float64) (float64, bool) {
	near, matched, all, total := 0, 0, 0, 0
	sum := 0.0
	for i := range samples {
		p := &samples[i]
		if p.line {
			p.use = false
			continue
		}
		d := difference(p.pixel, s.at(p.u, p.v))
		p.use = d <= keep
		total++
		if d <= tolerance {
			all++
		}
		if p.distance <= 2 {
			near++
			if d <= tolerance {
				matched++
				sum += d
			}
		}
	}
	avg := sum / float64(max(1, matched))
	return avg, near > 0 && matched*100 >= 85*near && all*100 >= 60*total && avg <= 5
}

type window struct{ w, h int }

func (g window) neighbors(i int, visit func(int)) {
	x, y := i%g.w, i/g.w
	for yy := max(0, y-1); yy <= min(g.h-1, y+1); yy++ {
		for xx := max(0, x-1); xx <= min(g.w-1, x+1); xx++ {
			visit(yy*g.w + xx)
		}
	}
}

// Consume an 8-connected component at a time.
func (g window) components(marked []bool, visit func([]int)) {
	var queue []int
	for start, hit := range marked {
		if !hit {
			continue
		}
		marked[start] = false
		queue = append(queue[:0], start)
		for head := 0; head < len(queue); head++ {
			g.neighbors(queue[head], func(n int) {
				if marked[n] {
					marked[n] = false
					queue = append(queue, n)
				}
			})
		}
		visit(queue)
	}
}

func (g window) tone(off []bool, count, band int) bool {
	owners := make([]int, len(off))
	var dots []int
	groups := 0
	g.components(off, func(piece []int) {
		if len(piece) > max(9, (band*band+2)/4) {
			return
		}
		groups++
		dots = append(dots, piece...)
		for _, i := range piece {
			owners[i] = groups
		}
	})
	if groups < 8 || len(dots)*1000 < count*15 {
		return false
	}
	pixels := float64(len(dots))
	need := max(6, int(math.Ceil(pixels*max(.18, pixels/float64(count)+.09))))
	repeats := func(dx, dy int) bool {
		hits := 0
		for _, i := range dots {
			j := i + dy*g.w + dx
			if i%g.w+dx < 0 || i%g.w+dx >= g.w || j >= len(owners) || owners[j] == 0 || owners[j] == owners[i] {
				continue
			}
			hits++
			if hits >= need {
				return true
			}
		}
		return false
	}
	for d := 3; d <= min(16, band+2); d++ {
		if repeats(d, 0) || repeats(0, d) {
			return true
		}
	}
	for x := 2; x <= min(8, band+2); x++ {
		for y := 1; y <= x; y++ {
			if (repeats(x, y) && repeats(-y, x)) || (y < x && repeats(-x, y) && repeats(y, x)) {
				return true
			}
		}
	}
	return false
}

func (g window) background(samples []fitSample, band int) (flat, shading *surface) {
	var values [3][]float64
	for i := range samples {
		if samples[i].distance <= 2 {
			for k, c := range samples[i].pixel {
				values[k] = append(values[k], c)
			}
		}
	}
	if len(values[0]) < 12 {
		return nil, nil
	}
	flat = new(surface)
	for k, list := range values {
		slices.Sort(list)
		flat[0][k] = list[len(list)/2]
	}
	marked := make([]bool, g.w*g.h)
	for i := range samples {
		p := &samples[i]
		if p.distance <= 2 && difference(p.pixel, flat[0]) > tolerance {
			marked[p.index] = true
		}
	}
	var lines []int
	g.components(marked, func(piece []int) {
		if len(piece) >= 4*band {
			lines = append(lines, piece...)
		}
	})
	if len(lines)*2 <= len(values[0]) {
		for _, i := range lines {
			marked[i] = true
		}
	}
	for i := range samples {
		samples[i].line = marked[samples[i].index]
	}
	flatError, flatOK := judge(samples, flat, tolerance)
	if flatOK && flatError <= 1 {
		return flat, nil
	}
	if !flatOK {
		flat = nil
	}
	for i := range samples {
		p := &samples[i]
		p.use = p.distance <= 2 && !p.line
	}
	var smooth surface
	var smoothOK bool
	var smoothError float64
	for _, limit := range []float64{80, 40, 20, 20} {
		next, valid := fitShading(samples)
		if !valid {
			break
		}
		smooth = next
		smoothError, smoothOK = judge(samples, &smooth, limit)
	}
	if smoothOK && (!flatOK || smoothError+1 < flatError) {
		return flat, &smooth
	}
	return flat, nil
}

// Multiscale interpolation of residuals keeps a shaded fill continuous at its edge.
func carryResiduals(g window, values []rgb, weights []int) {
	if g.w == 1 && g.h == 1 {
		return
	}
	half := window{(g.w + 1) / 2, (g.h + 1) / 2}
	small := make([]rgb, half.w*half.h)
	counts := make([]int, len(small))
	for i, n := range weights {
		if n == 0 {
			continue
		}
		j := (i/g.w/2)*half.w + (i%g.w)/2
		counts[j] += n
		for k := range 3 {
			small[j][k] += values[i][k] * float64(n)
		}
	}
	for j, n := range counts {
		if n > 0 {
			for k := range 3 {
				small[j][k] /= float64(n)
			}
		}
	}
	carryResiduals(half, small, counts)
	for i, n := range weights {
		if n > 0 {
			continue
		}
		x := max(0.0, min(float64(half.w-1), float64(i%g.w)*.5-.25))
		y := max(0.0, min(float64(half.h-1), float64(i/g.w)*.5-.25))
		x0, y0 := int(x), int(y)
		x1, y1 := min(half.w-1, x0+1), min(half.h-1, y0+1)
		tx, ty := x-float64(x0), y-float64(y0)
		for k := range 3 {
			top := small[y0*half.w+x0][k]*(1-tx) + small[y0*half.w+x1][k]*tx
			bottom := small[y1*half.w+x0][k]*(1-tx) + small[y1*half.w+x1][k]*tx
			values[i][k] = top*(1-ty) + bottom*ty
		}
	}
}
