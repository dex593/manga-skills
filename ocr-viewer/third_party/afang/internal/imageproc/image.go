package imageproc

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	stddraw "image/draw"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const MaxPixels = 16 << 20
const MaxFile = 64 << 20

type Rect struct{ Left, Top, Right, Bottom int }

func (r Rect) Box() image.Rectangle {
	return image.Rectangle{Min: image.Pt(r.Left, r.Top), Max: image.Pt(r.Right, r.Bottom)}
}
func ValidSize(w, h int) bool {
	return w > 0 && h > 0 && w <= 32768 && h <= 32768 && int64(w)*int64(h) <= MaxPixels
}

type Source struct {
	DocumentID, LayerID              int
	Session, Name, Mode              string
	Width, Height, Components        int
	Context, Pixels, Selection, Mask Rect
}

func (s Source) Validate() error {
	canvas := image.Rect(0, 0, s.Width, s.Height)
	box := s.Context.Box()
	p := s.Pixels.Box()
	if s.DocumentID <= 0 || s.Session == "" || len(s.Session) > 100 || len(s.Name) > 512 || s.Width <= 0 || s.Height <= 0 || s.Width > 300000 || s.Height > 300000 || !ValidSize(box.Dx(), box.Dy()) || !box.In(canvas) || p.Empty() || !p.In(box) || (s.Components != 3 && s.Components != 4) {
		return errors.New("invalid source dimensions or document")
	}
	switch s.Mode {
	case "selection", "visible-selection", "page-selection":
		b, m := s.Selection.Box(), s.Mask.Box()
		if b.Empty() || m.Empty() || !b.In(box) || !m.In(box) {
			return errors.New("selection mask or bounds are missing")
		}
		if s.Mode == "page-selection" && box != canvas {
			return errors.New("mask cần khớp với toàn bộ trang truyện")
		}
	case "layer", "document", "visible":
		if s.Mask != (Rect{}) || s.Selection != (Rect{}) {
			return errors.New("unexpected selection")
		}
	default:
		return errors.New("unknown source mode")
	}
	return nil
}
func ReadHeader(r io.Reader, v any) error {
	var n uint32
	if e := binary.Read(r, binary.BigEndian, &n); e != nil {
		return e
	}
	if n == 0 || n > 16<<10 {
		return errors.New("invalid metadata length")
	}
	buf := make([]byte, n)
	if _, e := io.ReadFull(r, buf); e != nil {
		return e
	}
	return json.Unmarshal(buf, v)
}
func WriteHeader(w io.Writer, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	if e = binary.Write(w, binary.BigEndian, uint32(len(b))); e != nil {
		return e
	}
	_, e = w.Write(b)
	return e
}

// Source planes are placed at the actual bounds returned by Photoshop. Imaging may trim transparent borders.
func ReadPlanes(r io.Reader, s Source) (*image.NRGBA, []byte, error) {
	if err := s.Validate(); err != nil {
		return nil, nil, err
	}
	box, p := s.Context.Box(), s.Pixels.Box()
	out := image.NewNRGBA(box.Sub(box.Min))
	row := make([]byte, p.Dx()*s.Components)
	for y := p.Min.Y; y < p.Max.Y; y++ {
		if _, err := io.ReadFull(r, row); err != nil {
			return nil, nil, err
		}
		i := out.PixOffset(p.Min.X-box.Min.X, y-box.Min.Y)
		if s.Components == 4 {
			copy(out.Pix[i:], row)
			continue
		}
		for x := 0; x < len(row); x += 3 {
			copy(out.Pix[i:i+3], row[x:x+3])
			out.Pix[i+3] = 255
			i += 4
		}
	}
	var mask []byte
	if m := s.Mask.Box(); !m.Empty() {
		mask = make([]byte, box.Dx()*box.Dy())
		for y := m.Min.Y; y < m.Max.Y; y++ {
			off := (y-box.Min.Y)*box.Dx() + m.Min.X - box.Min.X
			if _, err := io.ReadFull(r, mask[off:off+m.Dx()]); err != nil {
				return nil, nil, err
			}
		}
	}
	var extra [1]byte
	if n, e := io.ReadFull(r, extra[:]); n != 0 || e != io.EOF {
		return nil, nil, errors.New("invalid trailing data")
	}
	return out, mask, nil
}
func Decode(r io.ReadSeeker) (image.Image, string, error) {
	cfg, format, e := image.DecodeConfig(r)
	if e != nil {
		return nil, "", e
	}
	if !ValidSize(cfg.Width, cfg.Height) {
		return nil, "", errors.New("image exceeds decoded size limit")
	}
	if _, e = r.Seek(0, io.SeekStart); e != nil {
		return nil, "", e
	}
	img, _, e := image.Decode(r)
	return img, format, e
}
func Align(src image.Image, w, h int, mode string) (*image.NRGBA, error) {
	if !ValidSize(w, h) {
		return nil, errors.New("invalid target size")
	}
	b := src.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	sx, sy := float64(w)/sw, float64(h)/sh
	target := image.Rect(0, 0, w, h)
	dst := image.NewNRGBA(target)
	switch mode {
	case "", "auto":
		if math.Abs(sx/sy-1) > .01 {
			return nil, errors.New("aspect ratio differs by over 1%. Preview the result and choose Fit, Fill or Stretch")
		}
	case "fit", "fill", "center":
		scale := math.Min(sx, sy)
		switch mode {
		case "fill":
			scale = math.Max(sx, sy)
		case "center":
			scale = 1
		}
		// Crop the source first for fill to avoid allocating an enormous intermediate.
		if mode == "fill" {
			nw := min(b.Dx(), max(1, int(math.Round(float64(w)/scale))))
			nh := min(b.Dy(), max(1, int(math.Round(float64(h)/scale))))
			origin := b.Min.Add(image.Pt((b.Dx()-nw)/2, (b.Dy()-nh)/2))
			b = image.Rectangle{Min: origin, Max: origin.Add(image.Pt(nw, nh))}
		} else {
			nw, nh := max(1, int(math.Round(sw*scale))), max(1, int(math.Round(sh*scale)))
			origin := image.Pt((w-nw)/2, (h-nh)/2)
			target = image.Rectangle{Min: origin, Max: origin.Add(image.Pt(nw, nh))}
		}
	case "stretch":
	default:
		return nil, errors.New("unknown alignment")
	}
	if target.Size() == b.Size() {
		stddraw.Draw(dst, target, src, b.Min, stddraw.Src)
	} else {
		draw.ApproxBiLinear.Scale(dst, target, src, b, draw.Src, nil)
	}
	return dst, nil
}
func Protect(img *image.NRGBA, mask []byte, threshold int) error {
	if len(mask) != len(img.Pix)/4 || threshold < 0 || threshold > 255 {
		return errors.New("mask dimensions or threshold invalid")
	}
	for i, v := range mask {
		if threshold > 0 {
			if int(v) >= threshold {
				v = 255
			} else {
				v = 0
			}
			mask[i] = v
		}
		// Photoshop applies the independent grayscale mask once. Clear transparent exterior defensively.
		if v == 0 {
			clear(img.Pix[i*4 : i*4+4])
		}
	}
	return nil
}
func Thumbnail(w io.Writer, src image.Image) error {
	b := src.Bounds()
	scale := math.Min(1, 192/float64(max(b.Dx(), b.Dy())))
	out, e := Align(src, max(1, int(scale*float64(b.Dx()))), max(1, int(scale*float64(b.Dy()))), "stretch")
	if e != nil {
		return e
	}
	return png.Encode(w, out)
}
func GrayMask(mask []byte, w, h int) image.Image {
	return &image.Gray{Pix: mask, Stride: w, Rect: image.Rect(0, 0, w, h)}
}
