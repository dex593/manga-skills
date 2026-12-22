package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

type glyphShape struct {
	outline sfnt.Segments
	idx     sfnt.GlyphIndex
	advance float64
}

type inkFace struct {
	glyphs                  map[rune]glyphShape
	kern                    map[[2]rune]float64
	sx, sy, shear, tracking float64
	fill, stroke            color.NRGBA
}

func inkColor(value string) (color.NRGBA, error) {
	if value == "" {
		value = "#000000"
	}
	b, err := hex.DecodeString(strings.TrimPrefix(value, "#"))
	if err != nil || len(b) != 3 || len(value) != 7 || value[0] != '#' {
		return color.NRGBA{}, errors.New("màu chữ phải ở dạng #RRGGBB")
	}
	return color.NRGBA{R: b[0], G: b[1], B: b[2], A: 255}, nil
}

func (f *inkFace) setColors(t *typeItem) error {
	var err error
	if f.fill, err = inkColor(t.Color); err != nil {
		return err
	}
	if f.stroke, err = inkColor(t.StrokeColor); err != nil {
		return err
	}
	if t.Stroke > 0 && colorDistance(f.fill, f.stroke) < 24 {
		return errors.New("màu viền quá gần màu chữ. Chọn màu tương phản hoặc đặt viền 0 px")
	}
	return nil
}

// A color-only edit preserves the original glyphs, line breaks and alpha.
// Recover fill coverage from the channel with the greatest stroke contrast.
func (src *caption) recolor(t typeItem) (*caption, error) {
	colors := [4][3]int{}
	for i, value := range []string{src.info.Color, src.info.StrokeColor, t.Color, t.StrokeColor} {
		col, err := inkColor(value)
		if err != nil {
			return nil, err
		}
		colors[i] = [3]int{int(col.R), int(col.G), int(col.B)}
	}
	channel := 0
	if t.Stroke > 0 {
		for _, base := range []int{2, 0} {
			contrast := 0
			for k := range 3 {
				d := absInt(colors[base][k] - colors[base+1][k])
				if d > contrast {
					contrast = d
					channel = k
				}
			}
			if contrast < 24 {
				return nil, errors.New("màu viền quá gần màu chữ. Chọn màu tương phản hoặc đặt viền 0 px")
			}
		}
	}
	layer := *src
	layer.info = t
	img := *src.pixels
	img.Pix = slices.Clone(img.Pix)
	layer.pixels = &img
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+3] == 0 {
			continue
		}
		a := 1.
		if t.Stroke > 0 {
			a = min(1., max(0., float64(int(img.Pix[i+channel])-colors[1][channel])/float64(colors[0][channel]-colors[1][channel])))
		}
		for k := range 3 {
			img.Pix[i+k] = byte(math.Round(a*float64(colors[2][k]) + (1-a)*float64(colors[3][k])))
		}
	}
	return &layer, nil
}

// Paint one outline behind the approved glyphs without rewrapping or
// charging two extra stroke widths between every pair of baselines.
func (src *caption) repaint(t typeItem, p *page, i int) (*caption, error) {
	if t.Stroke == src.info.Stroke {
		return src.recolor(t)
	}
	if t.Stroke < 0 || t.Stroke > 32 {
		return nil, errors.New("độ dày viền phải từ 0 đến 32 px")
	}
	var face inkFace
	if err := face.setColors(&t); err != nil {
		return nil, err
	}
	inset := src.info.Stroke - t.Stroke
	r := src.pixels.Rect.Inset(inset)
	t.Box = rectValues(r)
	t.LineBoxes = slices.Clone(t.LineBoxes)
	for j, b := range t.LineBoxes {
		t.LineBoxes[j] = rectValues(image.Rect(b[0], b[1], b[2], b[3]).Inset(inset))
	}
	if _, err := t.geometry(p, p.boxes[i]); err != nil {
		return nil, fmt.Errorf("viền %d px vượt khoang hoặc mép ảnh. Giảm viền hoặc bật Cỡ và Tự căn: %w", t.Stroke, err)
	}
	mask := image.NewAlpha(r)
	body := r.Inset(t.Stroke + 2)
	if src.info.Stroke == 0 {
		draw.Draw(mask, body, src.pixels, body.Min, draw.Src)
	} else {
		// White over black gives the fill fraction. Premultiplying by
		// the old alpha recovers the mask before the previous outline.
		mono := src.info
		mono.Color, mono.StrokeColor = "#FFFFFF", "#000000"
		matte, e := src.recolor(mono)
		if e != nil {
			return nil, e
		}
		for y := body.Min.Y; y < body.Max.Y; y++ {
			for x := body.Min.X; x < body.Max.X; x++ {
				c := matte.pixels.NRGBAAt(x, y)
				mask.Pix[mask.PixOffset(x, y)] = byte(min(255, max(0, (int(c.R)*int(c.A)+127)/255)))
			}
		}
	}
	next := *src
	next.info, next.pixels = t, image.NewNRGBA(r)
	face.paint(next.pixels, r, mask, t.Stroke)
	if err := t.checkInk(next.pixels); err != nil {
		return nil, fmt.Errorf("không tách được viền cũ, hãy bật Cỡ và Tự căn: %w", err)
	}
	return &next, nil
}

// Keep unhinted outlines at one scale. Line measurement and drawing then
// use exactly the same bearings, advances, kerning and tracking.
const emUnits = 1024 * 64

func prepareInk(file localFont, t *typeItem) (*inkFace, error) {
	data, err := readLocal(file.path)
	if err != nil {
		return nil, err
	}
	coll, err := sfnt.ParseCollection(data)
	if err != nil {
		return nil, fmt.Errorf("đọc bộ font: %w", err)
	}
	face, err := coll.Font(file.index)
	if err != nil {
		return nil, fmt.Errorf("đọc kiểu chữ: %w", err)
	}
	var b sfnt.Buffer
	name, err := face.Name(&b, sfnt.NameIDPostScript)
	if err != nil || name != file.name {
		return nil, errors.New("font đã thay đổi, hãy nạp lại danh sách")
	}
	t.FontSHA = fmt.Sprintf("%x", sha256.Sum256(data))
	t.ResolvedFont = name
	p := &t.Preset
	if p.ScaleX == 0 {
		p.ScaleX = 100
	}
	if p.ScaleY == 0 {
		p.ScaleY = 100
	}
	if p.AutoLeading == 0 {
		p.AutoLeading = 1.2
	}
	if p.Vertical || p.ScaleX < 10 || p.ScaleX > 500 || p.ScaleY < 10 || p.ScaleY > 500 || p.Tracking < -500 || p.Tracking > 2000 {
		return nil, errors.New("tỉ lệ hoặc khoảng chữ preset không hợp lệ")
	}
	f := &inkFace{glyphs: map[rune]glyphShape{}, kern: map[[2]rune]float64{}, sx: p.ScaleX / 100, sy: p.ScaleY / 100, tracking: p.Tracking / 1000}
	if p.Italic {
		f.shear = .21
	}
	if colorErr := f.setColors(t); colorErr != nil {
		return nil, colorErr
	}
	var previous rune
	var segments int
	for _, c := range " " + t.Text {
		g, ok := f.glyphs[c]
		if !ok {
			g.idx, err = face.GlyphIndex(&b, c)
			if err != nil || g.idx == 0 {
				return nil, fmt.Errorf("%s thiếu ký tự “%c”. Chọn font khác", name, c)
			}
			step, e := face.GlyphAdvance(&b, g.idx, emUnits, font.HintingNone)
			if e != nil {
				return nil, fmt.Errorf("đo ký tự %c: %w", c, e)
			}
			g.advance = float64(step) / emUnits
			path, e := face.LoadGlyph(&b, g.idx, emUnits, nil)
			if e != nil {
				return nil, fmt.Errorf("đọc nét %c: %w", c, e)
			}
			if len(path) == 0 && c != ' ' {
				return nil, fmt.Errorf("%s không có nét cho ký tự %c", name, c)
			}
			g.outline = slices.Clone(path)
			f.glyphs[c] = g
		}
		segments += len(g.outline)
		if segments > 400000 {
			return nil, errors.New("quá nhiều nét chữ trong một vùng")
		}
		if previous != 0 {
			key := [2]rune{previous, c}
			if _, seen := f.kern[key]; !seen {
				k, e := face.Kern(&b, f.glyphs[previous].idx, g.idx, emUnits, font.HintingNone)
				if e != nil && !errors.Is(e, sfnt.ErrNotFound) {
					return nil, fmt.Errorf("đo khoảng chữ: %w", e)
				}
				f.kern[key] = float64(k) / emUnits
			}
		}
		previous = c
	}
	return f, nil
}

func (f *inkFace) walk(line string, visit func(sfnt.Segments, float64)) float64 {
	var pen float64
	var prev rune
	for _, c := range line {
		if prev != 0 {
			pen += f.tracking + f.kern[[2]rune{prev, c}]
		}
		g := f.glyphs[c]
		if visit != nil {
			visit(g.outline, pen)
		}
		pen += g.advance
		prev = c
	}
	return pen * f.sx
}

func (f *inkFace) renderLine(text string, t *typeItem) (*image.Alpha, error) {
	px := t.SizePX
	point := func(p fixed.Point26_6, x float64) (float64, float64) {
		y := float64(p.Y) / emUnits
		return (x + float64(p.X)/emUnits - y*f.shear) * px * f.sx, y * px * f.sy
	}
	var rect image.Rectangle
	f.walk(text, func(path sfnt.Segments, x float64) {
		if len(path) == 0 {
			return
		}
		b := path.Bounds()
		x0, y1 := point(fixed.Point26_6{X: b.Min.X, Y: b.Max.Y}, x)
		x1, y0 := point(fixed.Point26_6{X: b.Max.X, Y: b.Min.Y}, x)
		rect = rect.Union(image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1)), int(math.Ceil(y1))))
	})
	rect = rect.Inset(-2 - t.Stroke)
	if rect.Empty() || rect.Dx() > 16_000_000/rect.Dy() {
		return nil, errors.New("dòng chữ quá lớn")
	}
	z := vector.NewRasterizer(rect.Dx(), rect.Dy())
	f.walk(text, func(path sfnt.Segments, x float64) {
		to := func(p fixed.Point26_6) (float32, float32) {
			a, b := point(p, x)
			return float32(a - float64(rect.Min.X)), float32(b - float64(rect.Min.Y))
		}
		for _, seg := range path {
			a, b := to(seg.Args[0])
			switch seg.Op {
			case sfnt.SegmentOpMoveTo:
				z.MoveTo(a, b)
			case sfnt.SegmentOpLineTo:
				z.LineTo(a, b)
			case sfnt.SegmentOpQuadTo:
				c, d := to(seg.Args[1])
				z.QuadTo(a, b, c, d)
			case sfnt.SegmentOpCubeTo:
				c, d := to(seg.Args[1])
				e, g := to(seg.Args[2])
				z.CubeTo(a, b, c, d, e, g)
			}
		}
	})
	mask := image.NewAlpha(rect)
	z.Draw(mask, rect, image.Opaque, image.Point{})
	if t.Preset.Bold {
		// A fractional pixel of extra ink keeps counters open on small text.
		grown := outlineMask(mask, 1)
		weight := int(math.Round(min(1., .022*px) * 255))
		for i, a := range mask.Pix {
			coverage := int(a) + (max(0, int(grown.Pix[i])-int(a))*weight+127)/255
			mask.Pix[i] = byte(min(255, max(0, coverage)))
		}
	}
	var ink image.Rectangle
	for i, v := range mask.Pix {
		if v == 0 {
			continue
		}
		switch t.Preset.Antialias {
		case "none":
			if v < 128 {
				v = 0
			} else {
				v = 255
			}
		case "crisp", "strong", "sharp":
			v = byte(max(0, min(255, (int(v)-100)*5/4+110)))
		}
		mask.Pix[i] = v
		if v > 0 {
			x, y := rect.Min.X+i%mask.Stride, rect.Min.Y+i/mask.Stride
			ink = ink.Union(image.Rect(x, y, x+1, y+1))
		}
	}
	if ink.Empty() {
		return nil, errors.New("dòng không có nét nhìn thấy")
	}
	var rule image.Rectangle
	if t.Underline {
		thick := max(1, int(math.Round(.052*px*f.sy)))
		y := max(ink.Max.Y+max(1, thick/2), int(math.Round(.10*px*f.sy)))
		rule = image.Rect(ink.Min.X, y, ink.Max.X, y+thick)
		ink = ink.Union(rule)
	}
	out := image.NewAlpha(ink.Inset(-t.Stroke))
	draw.Draw(out, out.Rect, mask, out.Rect.Min, draw.Src)
	if !rule.Empty() {
		draw.Draw(out, rule, image.Opaque, image.Point{}, draw.Src)
	}
	return out, nil
}

func (f *inkFace) paint(dst *image.NRGBA, r image.Rectangle, m *image.Alpha, stroke int) {
	if stroke > 0 {
		draw.DrawMask(dst, r, image.NewUniform(f.stroke), image.Point{}, outlineMask(m, stroke), m.Rect.Min, draw.Src)
	}
	draw.DrawMask(dst, r, image.NewUniform(f.fill), image.Point{}, m, m.Rect.Min, draw.Over)
}

// Keep the antialias coverage. The binary cleanup mask would thicken the stroke.
func outlineMask(m *image.Alpha, radius int) *image.Alpha {
	out := image.NewAlpha(m.Rect)
	w := m.Stride
	for i, a := range m.Pix {
		if a == 0 || (a == 255 && i > w && i < len(m.Pix)-w-1 && m.Pix[i-1] == 255 && m.Pix[i+1] == 255 && m.Pix[i-w] == 255 && m.Pix[i+w] == 255) {
			continue
		}
		// Both renderLine and repaint pad every side by radius.
		for dy := -radius; dy <= radius; dy++ {
			span := int(math.Sqrt(float64(radius*radius - dy*dy)))
			for x := i + dy*w - span; x <= i+dy*w+span; x++ {
				out.Pix[x] = max(out.Pix[x], a)
			}
		}
	}
	return out
}
