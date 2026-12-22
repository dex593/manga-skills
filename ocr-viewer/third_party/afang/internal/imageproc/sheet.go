package imageproc

import (
	"errors"
	"image"
	"image/color"
	"math"

	"geminibridge/internal/notice"

	"golang.org/x/image/draw"
)

// SheetLayout is reconstructed from the immutable selection on upload and import.
type SheetLayout struct {
	page             image.Rectangle
	step, cols, edge int
	owners           []int
	crops, slots     []image.Rectangle
}

func ClearSheet(mask []byte, w, h int) (*SheetLayout, error) {
	if !ValidSize(w, h) || len(mask) != w*h {
		return nil, errors.New("invalid clear-text selection")
	}
	s := &SheetLayout{page: image.Rect(0, 0, w, h)}
	// Group nearby strokes. For a very fragmented selection, use coarser cells
	// until each crop can still occupy a useful part of one generated image.
	for step := 16; ; step *= 2 {
		s.step, s.cols = step, (w+step-1)/step
		s.owners = make([]int, s.cols*((h+step-1)/step))
		s.crops = nil
		for i, v := range mask {
			if v != 0 {
				s.owners[(i/w/step)*s.cols+i%w/step] = -1
			}
		}
		for i, owner := range s.owners {
			if owner != -1 {
				continue
			}
			id := len(s.crops) + 1
			queue := []int{i}
			s.owners[i] = id
			var crop image.Rectangle
			for len(queue) > 0 {
				last := len(queue) - 1
				k := queue[last]
				queue = queue[:last]
				x, y := k%s.cols, k/s.cols
				crop = crop.Union(image.Rect(x*step, y*step, (x+1)*step, (y+1)*step))
				for yy := max(0, y-1); yy <= min(len(s.owners)/s.cols-1, y+1); yy++ {
					for xx := max(0, x-1); xx <= min(s.cols-1, x+1); xx++ {
						n := yy*s.cols + xx
						if s.owners[n] == -1 {
							s.owners[n] = id
							queue = append(queue, n)
						}
					}
				}
			}
			s.crops = append(s.crops, crop.Inset(-24).Intersect(s.page))
		}
		if len(s.crops) <= 16 {
			break
		}
	}
	if len(s.crops) == 0 {
		return nil, errors.New("empty clear-text selection")
	}
	s.edge = 1024
	if len(s.crops) > 1 || max(w, h) > 1024 {
		s.edge = 2048
	}
	// Choose the grid that gives the crops the most actual picture area.
	var best int
	for cols := 1; cols <= len(s.crops); cols++ {
		rows := (len(s.crops) + cols - 1) / cols
		cw, ch := s.edge/cols, s.edge/rows
		slots := make([]image.Rectangle, len(s.crops))
		area := 0
		for i, r := range s.crops {
			scale := math.Min(float64(cw-16)/float64(r.Dx()), float64(ch-16)/float64(r.Dy()))
			width, height := max(1, int(float64(r.Dx())*scale)), max(1, int(float64(r.Dy())*scale))
			x, y := (i%cols)*cw+(cw-width)/2, (i/cols)*ch+(ch-height)/2
			slots[i] = image.Rect(x, y, x+width, y+height)
			area += width * height
		}
		if area > best {
			s.slots, best = slots, area
		}
	}
	return s, nil
}

func (s *SheetLayout) Render(page image.Image) image.Image {
	out := image.NewRGBA(image.Rect(0, 0, s.edge, s.edge))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.Gray{Y: 128}), image.Point{}, draw.Src)
	for i, r := range s.crops {
		draw.ApproxBiLinear.Scale(out, s.slots[i], page, r, draw.Over, nil)
	}
	return out
}

func (s *SheetLayout) Restore(result image.Image, mask []byte) (*image.NRGBA, error) {
	b := result.Bounds()
	if math.Abs(float64(b.Dx())/float64(b.Dy())-1) > .02 {
		return nil, notice.Message("Gemini đã đổi khổ ảnh ghép. Hãy tạo lại ảnh vuông giữ nguyên bố cục.")
	}
	sheet, e := Align(result, s.edge, s.edge, "stretch")
	if e != nil {
		return nil, e
	}
	out := image.NewNRGBA(s.page)
	for i, r := range s.crops {
		tile := image.NewNRGBA(r)
		draw.ApproxBiLinear.Scale(tile, r, sheet, s.slots[i], draw.Src, nil)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				n := y*s.page.Dx() + x
				if mask[n] == 0 || s.owners[(y/s.step)*s.cols+x/s.step] != i+1 {
					continue
				}
				p := tile.PixOffset(x, y)
				copy(out.Pix[n*4:n*4+4], tile.Pix[p:p+4])
			}
		}
	}
	return out, nil
}
