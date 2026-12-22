package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"

	xdraw "golang.org/x/image/draw"
)

type cleanup struct {
	crop image.Rectangle
	mask *image.Alpha
	id   string
}

func prepareCleanup(img *image.NRGBA, r region, class regionClass) (*cleanup, error) {
	b := r.rect
	side := max(128, max(b.Dx(), b.Dy())+2*clampInt(max(b.Dx(), b.Dy())/3, 24, 192))
	bounds := img.Bounds()
	start := func(lo, hi, size int) int { return clampInt(lo+(hi-lo-side)/2, 0, max(0, size-side)) }
	x, y := start(b.Min.X, b.Max.X, bounds.Dx()), start(b.Min.Y, b.Max.Y, bounds.Dy())
	crop := image.Rect(x, y, x+side, y+side).Intersect(bounds)
	if crop.Dx()*crop.Dy() > 4_194_304 {
		return nil, errors.New("ảnh gửi Gemini quá lớn, hãy thu nhỏ khung")
	}
	mask, err := letterMask(img, b, class)
	if err != nil {
		return nil, err
	}
	return &cleanup{crop, mask, r.id}, nil
}

func (j *cleanup) result(data []byte) (patch, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return patch{}, fmt.Errorf("đọc ảnh kết quả: %w", err)
	}
	if (format != "png" && format != "jpeg" && format != "webp") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 24_000_000/cfg.Height {
		return patch{}, errors.New("cần ảnh PNG, JPEG hoặc WebP tối đa 24 triệu pixel")
	}
	a, b := cfg.Width*j.crop.Dy(), cfg.Height*j.crop.Dx()
	if absInt(a-b)*10 > max(a, b) {
		return patch{}, errors.New("ảnh kết quả khác tỷ lệ vùng gửi, đã bỏ qua để tránh lệch nét")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return patch{}, fmt.Errorf("giải mã ảnh kết quả: %w", err)
	}
	scaled := image.NewNRGBA(j.crop)
	xdraw.CatmullRom.Scale(scaled, j.crop, img, img.Bounds(), draw.Src, nil)
	return maskedPatch("Gemini "+j.id, scaled, j.mask.Rect.Min, j.mask), nil
}
