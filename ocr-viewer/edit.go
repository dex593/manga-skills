package main

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type regionKind string

const (
	regionSimple  regionKind = "simple"
	regionComplex regionKind = "complex"
	regionMixed   regionKind = "mixed"
	regionBlank   regionKind = "blank"
)

type regionClass struct {
	Kind           regionKind
	Background     color.NRGBA
	BorderDominant float64
	EdgeDensity    float64
	paint          *image.NRGBA
	art            *image.Alpha
}

func imageNRGBA(src image.Image) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

func classifyRegion(src *image.NRGBA, rect image.Rectangle, boxes ...region) (regionClass, error) {
	b := src.Bounds()
	if !rect.In(b) || rect.Empty() {
		return regionClass{}, errors.New("vùng chữ nằm ngoài ảnh")
	}
	if rect.Dx()*rect.Dy() > 16_000_000 {
		return regionClass{}, errors.New("vùng chữ vượt 16 triệu pixel")
	}
	var counts [4096]int
	var background color.NRGBA
	peak, samples := 0, 0
	add := func(x, y int) {
		c := src.NRGBAAt(x, y)
		key := uint16(c.R>>4)<<8 | uint16(c.G>>4)<<4 | uint16(c.B>>4)
		counts[key]++
		if counts[key] > peak {
			peak, background = counts[key], c
		}
		samples++
	}
	for x := rect.Min.X; x < rect.Max.X; x++ {
		add(x, rect.Min.Y)
		add(x, rect.Max.Y-1)
	}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		add(rect.Min.X, y)
		add(rect.Max.X-1, y)
	}
	edges := 0
	comparisons := 0
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			at := src.NRGBAAt(x, y)
			if x+1 < rect.Max.X {
				right := src.NRGBAAt(x+1, y)
				if colorDistance(at, right) > 32 {
					edges++
				}
				comparisons++
			}
			if y+1 < rect.Max.Y {
				down := src.NRGBAAt(x, y+1)
				if colorDistance(at, down) > 32 {
					edges++
				}
				comparisons++
			}
		}
	}
	dominant := float64(peak) / float64(samples)
	edgeDensity := 0.0
	if comparisons > 0 {
		edgeDensity = float64(edges) / float64(comparisons)
	}
	result := regionClass{Kind: regionComplex, Background: background, BorderDominant: dominant, EdgeDensity: edgeDensity}
	// The 56% test is only for extracting strokes, never permission to erase.
	if edgeDensity >= .30 || rect.Dx()*rect.Dy() > 2_000_000 {
		return result, nil
	}
	seed := result
	if dominant > .56 {
		seed.Kind = regionSimple
	}
	mask, err := letterMask(src, rect, seed)
	if errors.Is(err, errNoInk) {
		result.Kind = regionBlank
		return result, nil
	}
	if err != nil {
		return result, err
	}
	result.paint, result.art = plainParts(src, mask, boxes)
	if result.paint != nil {
		result.Kind = regionSimple
		if result.art != nil {
			result.Kind = regionMixed
		}
	}
	return result, nil
}

func colorDistance(a, b color.NRGBA) int {
	return max(absInt(int(a.R)-int(b.R)), max(absInt(int(a.G)-int(b.G)), absInt(int(a.B)-int(b.B))))
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func writeAtomic(path string, data []byte) error {
	return writeOutput(path, true, func(f *os.File) error {
		_, err := f.Write(data)
		return err
	})
}

func writeOutput(path string, replace bool, write func(*os.File) error) (err error) {
	// Keep creation, replacement and failure cleanup in the selected directory.
	dir, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("mở thư mục đích: %w", err)
	}
	defer func() {
		if closeErr := dir.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("đóng thư mục đích: %w", closeErr))
		}
	}()
	tmpName := ".ocr-viewer-" + rand.Text() + ".tmp"
	tmp, err := dir.OpenFile(tmpName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("tạo file tạm: %w", err)
	}
	defer func() {
		if err != nil {
			if cleanupErr := dir.Remove(tmpName); cleanupErr != nil && !errors.Is(cleanupErr, os.ErrNotExist) {
				err = errors.Join(err, fmt.Errorf("xóa file tạm: %w", cleanupErr))
			}
		}
	}()
	writeErr := write(tmp)
	if writeErr == nil {
		writeErr = tmp.Sync()
	}
	if err = errors.Join(writeErr, tmp.Close()); err != nil {
		return fmt.Errorf("ghi file tạm: %w", err)
	}
	if !replace {
		// Publishing a complete file with Link cannot overwrite an existing export.
		if err = dir.Link(tmpName, filepath.Base(path)); err != nil {
			return fmt.Errorf("tạo tệp đích: %w", err)
		}
		if err = dir.Remove(tmpName); err != nil {
			return fmt.Errorf("dọn tệp tạm: %w", err)
		}
		return nil
	}
	if err = dir.Rename(tmpName, filepath.Base(path)); err != nil {
		return fmt.Errorf("thay tệp đích: %w", err)
	}
	return nil
}

func removeTemp(path string) {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	}
}

func saveChapter(c *chapter) error {
	if !strings.EqualFold(filepath.Ext(c.file), ".json") {
		return errors.New("tài liệu không có JSON tọa độ")
	}
	data, err := c.regionData()
	if err != nil {
		return err
	}
	data, err = c.withBoxes(data, nil)
	if err != nil {
		return err
	}
	if len(data) > 64<<20 {
		return errors.New("JSON sau khi lưu vượt 64 MiB")
	}
	if err := writeAtomic(c.file, data); err != nil {
		return err
	}
	c.jsonHash = sha256.Sum256(data)
	c.projectDirty = c.project != ""
	return nil
}

func (c *chapter) updateRegion(r region, rect image.Rectangle) error {
	if r.unit < 0 || r.unit >= len(c.Units) || r.box < 0 || r.box >= len(c.Units[r.unit].Boxes) {
		return errors.New("không ánh xạ được vùng chữ vào JSON")
	}
	var p *page
	for _, page := range c.Pages {
		if page.Page == c.Units[r.unit].Boxes[r.box].Page {
			p = page
			break
		}
	}
	if p == nil {
		return errors.New("không tìm thấy ảnh của vùng chữ")
	}
	if !rect.In(image.Rect(0, 0, p.Width, p.Height)) || rect.Empty() {
		return errors.New("tọa độ mới nằm ngoài ảnh")
	}
	for _, b := range p.boxes {
		if (b.unit != r.unit || b.box != r.box) && b.rect == rect {
			return fmt.Errorf("tọa độ trùng vùng %s", b.id)
		}
	}
	c.Units[r.unit].Boxes[r.box].BBox = []int{rect.Min.X, rect.Min.Y, rect.Max.X, rect.Max.Y}
	return nil
}

func imageDigest(path string) (string, error) {
	f, err := os.Open(path) //nolint:gosec // path comes from the local PSD/image selected by the user.
	if err != nil {
		return "", fmt.Errorf("mở ảnh: %w", err)
	}
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		if closeErr := f.Close(); closeErr != nil {
			return "", errors.Join(fmt.Errorf("đọc ảnh: %w", err), fmt.Errorf("đóng ảnh: %w", closeErr))
		}
		return "", fmt.Errorf("đọc ảnh: %w", err)
	}
	if err = f.Close(); err != nil {
		return "", fmt.Errorf("đóng ảnh: %w", err)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func readImagePage(dir, name string) (*page, error) {
	f, err := os.OpenInRoot(dir, name)
	if err != nil {
		return nil, fmt.Errorf("mở %s: %w", name, err)
	}
	// Hash the header and the rest of the file in one pass, without decoding pixels.
	src := &io.LimitedReader{R: f, N: 160<<20 + 1}
	hash := sha256.New()
	cfg, _, readErr := image.DecodeConfig(io.TeeReader(src, hash))
	if readErr == nil {
		_, readErr = io.Copy(hash, src)
	}
	if err = errors.Join(readErr, f.Close()); err != nil {
		return nil, fmt.Errorf("đọc %s: %w", name, err)
	}
	if src.N == 0 || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxPixels/cfg.Height {
		return nil, fmt.Errorf("%s vượt giới hạn 160 MB hoặc 100 triệu pixel", name)
	}
	id := strings.TrimSuffix(name, filepath.Ext(name))
	if id == "" {
		return nil, fmt.Errorf("tên ảnh không hợp lệ: %s", name)
	}
	return &page{Page: id, Image: name, SHA256: fmt.Sprintf("%x", hash.Sum(nil)), Width: cfg.Width, Height: cfg.Height}, nil
}

func readStandaloneImage(path string) (*chapter, error) {
	dir := filepath.Dir(path)
	p, err := readImagePage(dir, filepath.Base(path))
	if err != nil {
		return nil, err
	}
	return &chapter{Version: 1, Chapter: p.Page, Coordinates: "original_px_xyxy_half_open", file: path, dir: dir, Units: []ocrUnit{}, Pages: []*page{p}}, nil
}
