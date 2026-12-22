package main

import (
	"errors"
	"image"
	"image/draw"
)

// Patch pixels use original page coordinates. Transparent pixels retain the art.
type patch struct {
	name      string
	pixels    *image.NRGBA
	text      *typeItem
	remaining *image.Alpha
	hidden    bool
	blob      string // Immutable recovery pixels, reusable across visibility and camera changes.
}

func (p patch) apply(dst *image.NRGBA) {
	if p.hidden {
		return
	}
	b := p.pixels.Bounds()
	draw.Draw(dst, b, p.pixels, b.Min, draw.Over)
}

var errNoInk = errors.New("không thấy nét chữ tương phản trong khung")

// TypeR / geminipts letterMask: compare with the dominant border color on plain
// backgrounds, or use local contrast in four directions on textured artwork.
func letterMask(src *image.NRGBA, b image.Rectangle, class regionClass) (*image.Alpha, error) {
	if class.art != nil {
		mask := image.NewAlpha(b)
		draw.Draw(mask, b, class.art, b.Min, draw.Src)
		return mask, nil
	}
	if b.Empty() || !b.In(src.Bounds()) || b.Dx()*b.Dy() > 16_000_000 {
		return nil, errors.New("vùng không hợp lệ hoặc vượt 16 triệu pixel")
	}
	mask := image.NewAlpha(b)
	radius := clampInt((min(b.Dx(), b.Dy())+12)/24, 2, 7)
	count := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			ink := colorDistance(c, class.Background) > 32
			if class.Kind == regionComplex {
				ink = colorDistance(c, src.NRGBAAt(max(b.Min.X, x-radius), y)) > 72 ||
					colorDistance(c, src.NRGBAAt(min(b.Max.X-1, x+radius), y)) > 72 ||
					colorDistance(c, src.NRGBAAt(x, max(b.Min.Y, y-radius))) > 72 ||
					colorDistance(c, src.NRGBAAt(x, min(b.Max.Y-1, y+radius))) > 72
			}
			if ink {
				mask.Pix[mask.PixOffset(x, y)] = 255
				count++
			}
		}
	}
	if count == 0 && class.Kind != regionComplex {
		return nil, errNoInk
	}
	if (class.Kind == regionComplex && count*1000 < len(mask.Pix)*65) || (class.Kind == regionSimple && count*1000 < len(mask.Pix)*12) {
		draw.Draw(mask, b, image.Opaque, image.Point{}, draw.Src)
		return mask, nil
	}
	if class.Kind == regionComplex {
		bridgeLetters(mask, 5*radius)
	}
	// Expand strokes without allowing the mask to grow outside the OCR box.
	return expandMask(mask, textGrow(src.Bounds())), nil
}

// Only close short gaps enclosed horizontally AND vertically.
func bridgeLetters(mask *image.Alpha, limit int) {
	inside := make([]byte, len(mask.Pix))
	scan := func(start, step, n int) {
		prev := -1
		for i := 0; i < n; i++ {
			if mask.Pix[start+i*step] == 0 {
				continue
			}
			if prev >= 0 && i-prev <= limit {
				for j := prev + 1; j < i; j++ {
					inside[start+j*step]++
				}
			}
			prev = i
		}
	}
	w, h := mask.Rect.Dx(), mask.Rect.Dy()
	for y := range h {
		scan(y*w, 1, w)
	}
	for x := range w {
		scan(x, w, h)
	}
	for i, n := range inside {
		if n == 2 {
			mask.Pix[i] = 255
		}
	}
}

func maskedPatch(name string, source image.Image, origin image.Point, mask *image.Alpha) patch {
	b := mask.Bounds()
	pixels := image.NewNRGBA(b)
	draw.DrawMask(pixels, b, source, origin, mask, b.Min, draw.Src)
	return patch{name: name, pixels: pixels}
}
