package main

import (
	"image"
	"image/draw"
)

func textGrow(page image.Rectangle) int {
	short, long := min(page.Dx(), page.Dy()), max(page.Dx(), page.Dy())
	return max(2, (min(long, (short*145+50)/100)*3+500)/1000)
}

// Square dilation in two linear passes. Masks here are tightly packed.
func expandMask(mask *image.Alpha, radius int) *image.Alpha {
	w, h := mask.Rect.Dx(), mask.Rect.Dy()
	row := image.NewAlpha(mask.Rect)
	out := image.NewAlpha(mask.Rect)
	sweep := func(src, dst []byte, lines, length, stride, step int) {
		for line := range lines {
			offset := line * stride
			last := -radius - 1
			for x := -radius; x < length; x++ {
				if x+radius < length && src[offset+(x+radius)*step] != 0 {
					last = x + radius
				}
				if x >= 0 && last >= x-radius {
					dst[offset+x*step] = 255
				}
			}
		}
	}
	sweep(mask.Pix, row.Pix, h, w, w, 1)
	sweep(row.Pix, out.Pix, w, h, 1, w)
	return out
}

// Group nearby strokes using the grown mask, but return only original pixels.
func splitMask(mask *image.Alpha, link, least int) []*image.Alpha {
	remaining := expandMask(mask, link).Pix
	w := mask.Rect.Dx()
	var pieces []*image.Alpha
	var queue []int
	for start, hit := range remaining {
		if hit == 0 {
			continue
		}
		queue = append(queue[:0], start)
		remaining[start] = 0
		var r image.Rectangle
		count := 0
		add := func(i int) {
			if remaining[i] != 0 {
				remaining[i] = 0
				queue = append(queue, i)
			}
		}
		for head := 0; head < len(queue); head++ {
			i := queue[head]
			x, y := i%w, i/w
			if mask.Pix[i] != 0 {
				r = r.Union(image.Rect(x, y, x+1, y+1))
				count++
			}
			if x > 0 {
				add(i - 1)
			}
			if x+1 < w {
				add(i + 1)
			}
			if i >= w {
				add(i - w)
			}
			if i+w < len(remaining) {
				add(i + w)
			}
		}
		if count < least {
			continue
		}
		part := image.NewAlpha(r.Add(mask.Rect.Min))
		for _, i := range queue {
			if mask.Pix[i] != 0 {
				part.Pix[(i/w-r.Min.Y)*part.Stride+i%w-r.Min.X] = 255
			}
		}
		pieces = append(pieces, part)
	}
	return pieces
}

// TypeR areasOf retries a failed group at two smaller distances. Each pixel
// belongs either to local paint or to the remaining selection for Gemini.
func plainParts(src *image.NRGBA, full *image.Alpha, boxes []region) (paint *image.NRGBA, art *image.Alpha) {
	grow := textGrow(src.Bounds())
	link := (grow + 1) / 2
	left := splitMask(full, link, 12)
	judgePart := func(piece *image.Alpha) bool {
		p := plainArea(src, piece, full, boxes, grow)
		if p == nil {
			return false
		}
		if paint == nil {
			paint = image.NewNRGBA(full.Rect)
		}
		draw.Draw(paint, p.Rect, p, p.Rect.Min, draw.Over)
		return true
	}
	unresolved := left[:0]
	for _, piece := range left {
		if !judgePart(piece) {
			unresolved = append(unresolved, piece)
		}
	}
	for _, near := range []int{max(1, (link+1)/3), 1} {
		var next []*image.Alpha
		for _, piece := range unresolved {
			parts := splitMask(piece, near, 1)
			if len(parts) < 2 {
				next = append(next, piece)
				continue
			}
			for _, p := range parts {
				if !judgePart(p) {
					next = append(next, p)
				}
			}
		}
		unresolved = next
		if near == 1 {
			break
		}
	}
	if len(unresolved) > 0 {
		art = image.NewAlpha(full.Rect)
		for _, piece := range unresolved {
			draw.Draw(art, piece.Rect, piece, piece.Rect.Min, draw.Over)
		}
	}
	return paint, art
}
