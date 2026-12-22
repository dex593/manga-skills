package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/unicode/norm"
)

type typeDocument struct {
	Version              int
	Chapter, Coordinates string
	RegionsSHA           string `json:"regions_sha256"`
	TranslationSHA       string `json:"translation_sha256"`
	TplSHA               string `json:"tpl_sha256"`
	PlanSHA              string `json:"plan_sha256"`
	Items                []typeItem
}

type fontPreset struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Font        string  `json:"font"`
	Family      string  `json:"family"`
	Style       string  `json:"style"`
	Vertical    bool    `json:"vertical"`
	Bold        bool    `json:"bold"`
	Italic      bool    `json:"italic"`
	Tracking    float64 `json:"tracking"`
	ScaleX      float64 `json:"scale_x"`
	ScaleY      float64 `json:"scale_y"`
	Antialias   string  `json:"antialias"`
	AutoLeading float64 `json:"auto_leading"`
}

type typeItem struct {
	ID           string     `json:"id"`
	Page         string     `json:"page"`
	Text         string     `json:"text"`
	Shape        string     `json:"shape"`
	Wrap         string     `json:"viewer_wrap,omitempty"`
	Rows         int        `json:"viewer_rows,omitempty"`
	Fixed        bool       `json:"viewer_fixed_pt,omitempty"`
	Offset       []int      `json:"viewer_offset,omitempty"`
	Outset       int        `json:"viewer_outset_px,omitempty"`
	Underline    bool       `json:"underline,omitempty"`
	Align        string     `json:"align"`
	Color        string     `json:"color"`
	Kind         string     `json:"kind,omitempty"`
	Double       string     `json:"double_balloon,omitempty"`
	Keep         []string   `json:"keep_together,omitempty"`
	Lines        []string   `json:"lines"`
	Source       []int      `json:"source_bbox"`
	Safe         []int      `json:"safe_bbox"`
	Box          []int      `json:"type_bbox"`
	LineBoxes    [][]int    `json:"line_boxes"`
	PresetID     int        `json:"preset_id"`
	Preset       fontPreset `json:"preset"`
	FontSHA      string     `json:"font_sha256,omitempty"`
	Optical      []float64  `json:"optical_center,omitempty"`
	ResolvedFont string     `json:"resolved_font"`
	Baseline     *int       `json:"baseline_y"`
	StrokeColor  string     `json:"stroke_color"`
	SizePT       float64    `json:"size_pt"`
	SizePX       float64    `json:"size_px"`
	PPI          float64    `json:"ppi"`
	Leading      int        `json:"leading_px"`
	Stroke       int        `json:"stroke_px"`
	Padding      int        `json:"padding"`
	PNG          []byte     `json:"png"`
}

type caption struct {
	patch
	removed  bool
	info     typeItem
	outlines *inkFace // Kept only for the live text preview.
}

// OCR rectangles describe cleanup on the source image, not obstacles for type.
// Only painted pixels (including outlines) of two lettering layers can collide.
func inkOverlaps(a, b *image.NRGBA) bool {
	r := a.Rect.Intersect(b.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		i, j := a.PixOffset(r.Min.X, y)+3, b.PixOffset(r.Min.X, y)+3
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.Pix[i] != 0 && b.Pix[j] != 0 {
				return true
			}
			i, j = i+4, j+4
		}
	}
	return false
}

func typeRect(coords []int, bounds image.Rectangle) (image.Rectangle, bool) {
	if len(coords) != 4 {
		return image.Rectangle{}, false
	}
	r := image.Rectangle{Min: image.Pt(coords[0], coords[1]), Max: image.Pt(coords[2], coords[3])}
	return r, !r.Empty() && r.In(bounds)
}

// A manual move translates the lettering chamber without moving the OCR mask.
func (t *typeItem) chamber(bounds image.Rectangle) (image.Rectangle, bool) {
	safe, ok := typeRect(t.Safe, bounds)
	if !ok || t.Outset < 0 || t.Outset > max(bounds.Dx(), bounds.Dy()) {
		return image.Rectangle{}, false
	}
	safe = safe.Inset(-t.Outset)
	if len(t.Offset) == 0 {
		return safe, true
	}
	if len(t.Offset) != 2 || t.Offset[0] < -bounds.Dx() || t.Offset[0] > bounds.Dx() || t.Offset[1] < -bounds.Dy() || t.Offset[1] > bounds.Dy() {
		return image.Rectangle{}, false
	}
	return safe.Add(image.Pt(t.Offset[0], t.Offset[1])), true
}

func (t *typeItem) geometry(p *page, b region) (image.Rectangle, error) {
	bounds := image.Rect(0, 0, p.Width, p.Height)
	src, valid := typeRect(t.Source, bounds)
	if !valid || t.Page != p.Page || t.ID != fmt.Sprintf("%04d-%02d", b.unit+1, b.box+1) {
		return image.Rectangle{}, errors.New("sai trang, ID hoặc tọa độ OCR")
	}
	safe, valid := typeRect(t.Safe, bounds)
	if !valid || !safe.Overlaps(src) || (t.Shape != "rect" && t.Shape != "ellipse") || t.Padding < 2 || t.Padding > min(safe.Dx(), safe.Dy())/2 {
		return image.Rectangle{}, errors.New("vùng an toàn không hợp lệ")
	}
	safe, valid = t.chamber(bounds)
	if !valid {
		return image.Rectangle{}, errors.New("độ dịch khung chữ không hợp lệ")
	}
	if t.Stroke < 0 || t.Stroke > 32 {
		return image.Rectangle{}, errors.New("độ dày viền không hợp lệ")
	}
	// A stroke may use the padding. Only the transparent PNG rim can leave the chamber.
	r, valid := typeRect(t.Box, safe.Inset(-min(2, t.Stroke)))
	if !valid || !r.In(bounds) || r.Dx() <= 4 || r.Dy() <= 4 || r.Dx() > 16_000_000/r.Dy() || len(t.Lines) == 0 || len(t.Lines) != len(t.LineBoxes) ||
		strings.TrimSpace(t.Text) == "" || strings.Join(t.Lines, " ") != norm.NFC.String(t.Text) {
		return image.Rectangle{}, errors.New("sai khung chữ hoặc ngắt dòng")
	}
	area := safe.Inset(t.Padding)
	last := area.Min.Y - 1
	for i, box := range t.LineBoxes {
		line, ok := typeRect(box, safe)
		body := line.Inset(t.Stroke)
		if !ok || !line.In(r.Inset(2)) || body.Empty() || !body.In(area) || body.Min.Y <= last || strings.TrimSpace(t.Lines[i]) == "" {
			return image.Rectangle{}, errors.New("dòng chữ vượt lề hoặc chồng dòng")
		}
		last = body.Max.Y
		if t.Shape == "ellipse" && (!inOval(body, area) || !inOval(line, safe)) {
			return image.Rectangle{}, errors.New("dòng chữ vượt khoang elip")
		}
	}
	if t.PresetID <= 0 || t.Preset.ID != t.PresetID || t.Preset.Vertical || strings.TrimSpace(t.Preset.Name) == "" || strings.TrimSpace(t.Preset.Font) == "" ||
		t.SizePT <= 0 || t.SizePX <= 0 || t.SizePX > 1024 || t.PPI < 1 || t.PPI > 2400 || math.Abs(t.SizePT*t.PPI/72-t.SizePX) > .005 ||
		t.Leading < 1 || !slices.Contains([]string{"center", "left", "right"}, t.Align) {
		return image.Rectangle{}, errors.New("sai preset, cỡ chữ hoặc thông số dàn chữ")
	}
	return r, nil
}

func inOval(line, area image.Rectangle) bool {
	dx := max(area.Max.X+area.Min.X-2*line.Min.X, 2*line.Max.X-area.Min.X-area.Max.X)
	dy := max(area.Max.Y+area.Min.Y-2*line.Min.Y, 2*line.Max.Y-area.Min.Y-area.Max.Y)
	return math.Hypot(float64(dx)/float64(area.Dx()), float64(dy)/float64(area.Dy())) <= 1.000001
}

// Keep the verified raster intact. No dependency on local fonts or line wrapping.
func (t *typeItem) decodeLayer(r image.Rectangle, id string) (caption, error) {
	cfg, err := png.DecodeConfig(bytes.NewReader(t.PNG))
	if err != nil || cfg.Width != r.Dx() || cfg.Height != r.Dy() {
		return caption{}, errors.New("PNG chữ sai kích thước")
	}
	decoded, err := png.Decode(bytes.NewReader(t.PNG))
	if err != nil {
		return caption{}, fmt.Errorf("đọc PNG chữ: %w", err)
	}
	im := imageNRGBA(decoded)
	im.Rect = r
	if err := t.checkInk(im); err != nil {
		return caption{}, err
	}
	t.PNG = nil
	return caption{patch: patch{name: "Type " + id, pixels: im}, info: *t}, nil
}

// Outlines of adjacent lines can share pixels. Every painted pixel must
// belong to a line, and every declared edge must still touch actual ink.
func (t *typeItem) checkInk(im *image.NRGBA) error {
	r := im.Rect
	row := 0
	ink := make([]image.Rectangle, len(t.LineBoxes))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for row < len(t.LineBoxes) && y >= t.LineBoxes[row][3] {
			row++
		}
		for x := r.Min.X; x < r.Max.X; x++ {
			if im.Pix[im.PixOffset(x, y)+3] == 0 {
				continue
			}
			covered := false
			for k := row; k < len(ink) && t.LineBoxes[k][1] <= y; k++ {
				box := t.LineBoxes[k]
				if x >= box[0] && x < box[2] {
					ink[k] = ink[k].Union(image.Rect(x, y, x+1, y+1))
					covered = true
				}
			}
			if !covered {
				return errors.New("mực chữ vượt khung")
			}
		}
	}
	for i, line := range ink {
		expected, _ := typeRect(t.LineBoxes[i], r)
		if line != expected {
			return errors.New("rìa mực khác bố cục đã khai báo")
		}
	}
	return nil
}

func (c *chapter) readTypeset(path string) ([][]caption, error) {
	raw, err := readLocal(path)
	if err != nil {
		return nil, err
	}
	letters, err := c.parseTypeset(path, raw)
	if err == nil {
		c.layoutHash = sha256.Sum256(raw)
	}
	return letters, err
}

func (c *chapter) parseTypeset(path string, raw []byte) ([][]caption, error) {
	var doc typeDocument
	if err := json.Unmarshal(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}), &doc); err != nil {
		return nil, fmt.Errorf("JSON dàn chữ: %w", err)
	}
	if doc.Version != 1 || doc.Chapter != c.Chapter || doc.Coordinates != c.Coordinates ||
		len(doc.Items) != c.total || c.total == 0 {
		return nil, errors.New("bản dịch không khớp chương, hệ tọa độ hoặc số vùng OCR")
	}
	regions, err := c.regionData()
	if err != nil {
		return nil, err
	}
	if !filepath.IsLocal(c.Chapter) || filepath.Base(c.Chapter) != c.Chapter {
		return nil, errors.New("tên chương không hợp lệ")
	}
	for _, digest := range []string{doc.RegionsSHA, doc.TranslationSHA, doc.TplSHA, doc.PlanSHA} {
		if b, e := hex.DecodeString(digest); e != nil || len(b) != sha256.Size {
			return nil, errors.New("thiếu mã băm nguồn dàn chữ")
		}
	}
	plan, err := imageDigest(filepath.Join(filepath.Dir(c.file), c.Chapter+"_type_plan.json"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("kiểm tra kế hoạch dàn chữ: %w", err)
	}
	if err == nil && plan != doc.PlanSHA {
		return nil, errors.New("kế hoạch dàn chữ đã đổi. Hãy kết xuất lại bản dịch")
	}
	// A nearby bilingual file is optional for a portable layout, but must match when present.
	matched, found := false, false
	for _, suffix := range []string{"_trans.txt", "_trans_trau_chuot.txt"} {
		file := filepath.Join(filepath.Dir(path), filepath.Base(c.Chapter)+suffix)
		sum, e := imageDigest(file)
		if errors.Is(e, os.ErrNotExist) {
			continue
		}
		if e != nil {
			return nil, e
		}
		found = true
		if sum == doc.TranslationSHA {
			matched = true
			break
		}
	}
	if found && !matched {
		return nil, errors.New("TXT đã thay đổi. Cần dàn chữ và kiểm lại bản dịch")
	}
	result := make([][]caption, len(c.Pages))
	byID := make(map[string]*typeItem, len(doc.Items))
	for i := range doc.Items {
		item := &doc.Items[i]
		if byID[item.ID] != nil {
			return nil, fmt.Errorf("trùng mã vùng %s", item.ID)
		}
		byID[item.ID] = item
	}
	exact := doc.RegionsSHA == hex.EncodeToString(c.jsonHash[:])
	if !exact {
		if err := c.checkOriginalRegions(regions, byID, doc.RegionsSHA); err != nil {
			return nil, err
		}
	}
	remaining := maxPixels
	for i, p := range c.Pages {
		for _, b := range p.boxes {
			item := byID[fmt.Sprintf("%04d-%02d", b.unit+1, b.box+1)]
			if item == nil {
				return nil, fmt.Errorf("thiếu bản dịch vùng %s", b.id)
			}
			if exact && !slices.Equal(item.Source, c.Units[b.unit].Boxes[b.box].BBox) {
				return nil, fmt.Errorf("tọa độ gốc trong bản dịch sai ở vùng %s", b.id)
			}
			r, e := item.geometry(p, b)
			if e != nil {
				return nil, fmt.Errorf("vùng %s: %w", b.id, e)
			}
			remaining -= r.Dx() * r.Dy()
			if remaining < 0 {
				return nil, errors.New("tổng layer chữ vượt 100 triệu pixel")
			}
			layer, e := item.decodeLayer(r, b.id)
			if e != nil {
				return nil, fmt.Errorf("vùng %s: %w", b.id, e)
			}
			for k := range result[i] {
				if inkOverlaps(layer.pixels, result[i][k].pixels) {
					return nil, fmt.Errorf("nét chữ dịch vùng %s và %s đè lên nhau", b.id, p.boxes[k].id)
				}
			}
			result[i] = append(result[i], layer)
		}
	}
	return result, nil
}

func (v *sheet) pickTypeset() {
	c := v.doc.Peek()
	dir := filepath.Dir(c.documentPath())
	if strings.EqualFold(filepath.Base(dir), "OCR") {
		dir = filepath.Join(filepath.Dir(dir), "BAN_DICH")
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: v.win, Title: "Thêm bản dịch đã dàn chữ", DefaultPath: filepath.Join(dir, filepath.Base(c.Chapter)+"_typeset.json"),
		Filters: []mygo.FileFilter{{Name: "Bố cục bản dịch (*_typeset.json)", Extensions: []string{"json"}}}})
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if len(paths) > 0 {
		v.loadTypeset(paths[0])
	}
}

func (v *sheet) loadTypeset(path string) {
	if v.busy.Peek() || v.resizing || v.drawing() {
		v.problem.Set("Chờ thao tác hiện tại hoàn tất rồi thêm bản dịch.")
		return
	}
	c := v.doc.Peek()
	raw, err := readLocal(path)
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	letters, err := c.parseTypeset(path, raw)
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if c.project != "" {
		path = filepath.Join(c.workDir, "project_typeset.json")
		if err = writeAtomic(path, raw); err != nil {
			v.problem.Set(err.Error())
			return
		}
	}
	c.layoutHash = sha256.Sum256(raw)
	adjusted := 0
	for i, p := range c.Pages {
		p.letters = letters[i]
		if len(p.letters) > 0 {
			ppi := p.letters[0].info.PPI
			for j, e := range p.edits {
				if e.text != nil && e.text.PPI != ppi {
					adjustedText := *e.text
					adjustedText.PPI, adjustedText.SizePT = ppi, e.text.SizePX*72/ppi
					p.edits[j].text = &adjustedText
				}
			}
		}
		p.syncOrder()
		p.layerHistory = nil
		p.hideTranslations = false
		p.typeDirty = false
		for j, b := range p.boxes {
			if !slices.Equal(p.letters[j].info.Source, c.Units[b.unit].Boxes[b.box].BBox) {
				adjusted++
			}
		}
	}
	c.typesetFile = path
	v.clearMarks()
	v.activeLayer.Set(0)
	v.problem.Set("")
	v.refreshPixels()
	if adjusted > 0 {
		ui.Current().Toast(fmt.Sprintf("Đã thêm %d layer chữ · Giữ bố cục ở %d khung OCR đã sửa", c.total, adjusted))
		return
	}
	ui.Current().Toast(fmt.Sprintf("Đã thêm %d layer chữ · Lưu PSD theo trang", c.total))
}

func (v *sheet) removeTypeset() {
	if v.busy.Peek() || v.resizing || v.drawing() {
		return
	}
	c := v.doc.Peek()
	for _, p := range c.Pages {
		p.letters = nil
		p.syncOrder()
		p.layerHistory = nil
		p.hideTranslations = false
		p.typeDirty = false
	}
	c.typesetFile = ""
	v.clearMarks()
	v.activeLayer.Set(0)
	v.refreshPixels()
}

func (p *page) showsCaption(i int) bool {
	return !p.hideTranslations && p.hasLayer(-i-1) && !p.letters[i].hidden
}

func (p *page) displayRect(i int) image.Rectangle {
	if p.showsCaption(i) {
		return p.letters[i].pixels.Rect
	}
	return p.boxes[i].rect
}
