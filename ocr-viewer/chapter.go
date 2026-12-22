package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	// Register image codecs without applying EXIF transforms.
	_ "image/jpeg"
	_ "image/png"

	// Register additional original image formats.
	_ "github.com/oov/psd"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const maxPixels = 100_000_000

// Keep exported fields in skill order to verify older Viewer coordinate edits.
type chapter struct {
	Version          int       `json:"version"`
	Chapter          string    `json:"chapter"`
	Coordinates      string    `json:"coordinates"`
	OCRSHA           string    `json:"ocr_sha256,omitempty"`
	Pages            []*page   `json:"pages"`
	Units            []ocrUnit `json:"units"`
	file, dir        string
	folder           bool
	project, workDir string
	journalBlobs     map[string]bool
	projectDirty     bool
	projectModified  int64
	lock             *os.File
	resume           *projectState
	typesetFile      string
	layoutHash       [sha256.Size]byte
	total            int
	jsonHash         [sha256.Size]byte
}

type ocrUnit struct {
	Page  string   `json:"page"`
	Line  int      `json:"line"`
	Text  string   `json:"text"`
	Boxes []ocrBox `json:"boxes"`
}

type ocrBox struct {
	Page string `json:"page"`
	BBox []int  `json:"bbox"`
}

type page struct {
	Page             string `json:"page"`
	Image            string `json:"image"`
	Width            int    `json:"width"`
	Height           int    `json:"height"`
	SHA256           string `json:"sha256"`
	index            int
	boxes            []region
	edits            []patch
	order            []int
	layerHistory     []layerUndo
	letters          []caption
	hideTranslations bool
	typeDirty        bool
	undoSteps        []int
	unsaved          bool
	lastWeb          webProgress
}

type region struct {
	id, text          string
	rect              image.Rectangle
	part, parts, line int
	unit, box         int
	source            string
}

func readChapter(path string) (*chapter, error) {
	f, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil, fmt.Errorf("mở JSON: %w", err)
	}
	data, readErr := io.ReadAll(io.LimitReader(f, 64<<20+1))
	if err = errors.Join(readErr, f.Close()); err != nil {
		return nil, fmt.Errorf("đọc JSON: %w", err)
	}
	if len(data) > 64<<20 {
		return nil, errors.New("tệp JSON lớn hơn 64 MB")
	}
	c, err := parseChapter(path, data)
	if err != nil {
		return nil, err
	}
	c.jsonHash = sha256.Sum256(data)
	return c, nil
}

func parseChapter(path string, data []byte) (*chapter, error) {
	c := &chapter{file: path}
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), c); err != nil {
		return nil, fmt.Errorf("đọc cấu trúc JSON: %w", err)
	}
	if c.Version != 1 || c.Coordinates != "original_px_xyxy_half_open" || c.Chapter == "" || len(c.Pages) == 0 || c.Units == nil {
		return nil, errors.New("hãy chọn tệp *_regions.json phiên bản 1 do skill OCR tạo")
	}
	pages := make(map[string]*page)
	for i, p := range c.Pages {
		if p == nil || p.Page == "" || !filepath.IsLocal(p.Image) || strings.ContainsAny(p.Image, `/\:`) || strings.TrimSuffix(p.Image, filepath.Ext(p.Image)) != p.Page {
			return nil, fmt.Errorf("tên ảnh không hợp lệ hoặc trùng ở trang %d", i+1)
		}
		// A folder can contain 01.png and 01.psd. Only OCR units need unique stems.
		key := p.Page
		if len(c.Units) == 0 {
			key = p.Image
		}
		if pages[key] != nil {
			return nil, fmt.Errorf("trùng tên ảnh ở trang %d", i+1)
		}
		digest, e := hex.DecodeString(p.SHA256)
		if e != nil || len(digest) != sha256.Size || p.Width < 1 || p.Height < 1 || p.Width > maxPixels/p.Height {
			return nil, fmt.Errorf("kích thước hoặc SHA-256 không hợp lệ ở %s", p.Image)
		}
		p.index = i
		pages[key] = p
	}
	lines := make(map[string]int)
	type location struct {
		page string
		rect image.Rectangle
	}
	seen := make(map[location]bool)
	last := -1
	for n, u := range c.Units {
		from := pages[u.Page]
		lines[u.Page]++
		if from == nil || from.index < last || u.Line != lines[u.Page] || strings.TrimSpace(u.Text) == "" || len(u.Boxes) == 0 {
			return nil, fmt.Errorf("sai trang, thứ tự hoặc nội dung dòng OCR %d", n+1)
		}
		last = from.index
		prev := last
		for j, b := range u.Boxes {
			p := pages[b.Page]
			v := b.BBox
			if p == nil || p.index < prev || p.index > prev+min(1, j) || len(v) != 4 || v[0] < 0 || v[1] < 0 || v[2] <= v[0] || v[3] <= v[1] || v[2] > p.Width || v[3] > p.Height {
				return nil, fmt.Errorf("vùng %04d-%02d chưa có tọa độ hoặc nằm ngoài ảnh", n+1, j+1)
			}
			rect := image.Rect(v[0], v[1], v[2], v[3])
			key := location{p.Page, rect}
			if seen[key] {
				return nil, fmt.Errorf("trùng tọa độ tại vùng %04d-%02d", n+1, j+1)
			}
			seen[key] = true
			prev = p.index
			id := fmt.Sprint(n + 1)
			if len(u.Boxes) > 1 {
				id = fmt.Sprintf("%d.%d", n+1, j+1)
			}
			p.boxes = append(p.boxes, region{id: id, text: u.Text, rect: rect, part: j + 1, parts: len(u.Boxes), line: u.Line, unit: n, box: j, source: u.Page})
			c.total++
		}
	}
	return c, nil
}

// A sibling folder is a candidate only if its first image is byte-identical.
func (c *chapter) locate() string {
	dir := filepath.Dir(c.file)
	if c.matches(dir) {
		return dir
	}
	if !strings.EqualFold(filepath.Base(dir), "OCR") {
		return ""
	}
	root := filepath.Dir(dir)
	if c.matches(root) {
		return root
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	match := ""
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		sub := filepath.Join(root, entry.Name())
		if sub != dir && c.matches(sub) {
			if match != "" {
				return ""
			}
			match = sub
		}
	}
	return match
}

func (c *chapter) matches(dir string) bool {
	_, err := c.Pages[0].data(dir)
	return err == nil
}

func (p *page) data(dir string) ([]byte, error) {
	f, err := os.OpenInRoot(dir, p.Image)
	if err != nil {
		return nil, fmt.Errorf("mở %s: %w", p.Image, err)
	}
	b, readErr := io.ReadAll(io.LimitReader(f, 160<<20+1))
	if err = errors.Join(readErr, f.Close()); err != nil {
		return nil, fmt.Errorf("đọc %s: %w", p.Image, err)
	}
	if len(b) > 160<<20 {
		return nil, fmt.Errorf("%s lớn hơn 160 MB", p.Image)
	}
	sum := sha256.Sum256(b)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), p.SHA256) {
		return nil, fmt.Errorf("%s khác ảnh gốc trong JSON (SHA-256)", p.Image)
	}
	return b, nil
}

func (p *page) decode(dir string) (image.Image, error) {
	data, err := p.data(dir)
	if err != nil {
		return nil, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("không hỗ trợ hoặc ảnh hỏng %s: %w", p.Image, err)
	}
	if cfg.Width != p.Width || cfg.Height != p.Height {
		return nil, fmt.Errorf("%s không khớp kích thước %d × %d", p.Image, p.Width, p.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("giải mã %s: %w", p.Image, err)
	}
	return img, nil
}
