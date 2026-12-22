package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Only the private recovery journal holds local paths. Portable projects contain their sources.
type projectState struct {
	Version                                  int
	Page, Selected, Anchor                   int
	Zoom, X, Y                               float32
	Tool                                     int  // Version 1 tool IDs 1 and 2 are retired.
	Stack                                    bool `json:",omitempty"`
	ActiveLayer                              int  `json:",omitempty"`
	Frames, Numbers, PagesPanel, LayersPanel bool
	HasTypeset, HideTranslations             bool
	Marked                                   []int
	Pages                                    []projectPage
}

type projectPage struct {
	Layers             []projectLayer
	Undo, HiddenText   []int
	RemovedText        []int `json:",omitempty"`
	Order              []int `json:",omitempty"`
	Unsaved, TypeDirty bool
}

type projectLayer struct {
	Name, Blob   string
	Rect         image.Rectangle
	Hidden, Mask bool
	Text         *typeItem `json:",omitempty"`
}

func (v *sheet) snapshot() projectState {
	c, m := v.doc.Peek(), v.cam.Peek()
	state := projectState{
		Version: 1, Page: v.page.index, Selected: v.selected.Peek(), Anchor: v.anchor,
		Zoom: m.zoom, X: m.x, Y: m.y, Frames: v.frames.Peek(), Numbers: v.numbers.Peek(),
		PagesPanel: v.showPages.Peek(), LayersPanel: v.showLayers.Peek(),
		HasTypeset: c.typesetFile != "", HideTranslations: v.hideTranslations, Pages: make([]projectPage, len(c.Pages)),
	}
	if v.tool.Peek() != moveTool || v.stackOpen.Peek() || v.activeLayer.Peek() != 0 {
		state.Version = max(state.Version, 2)
		state.Stack, state.ActiveLayer, state.Tool = v.stackOpen.Peek(), v.activeLayer.Peek(), int(v.tool.Peek())
	}
	for i, mark := range v.marked {
		if mark.Peek() {
			state.Marked = append(state.Marked, i)
		}
	}
	for i, p := range c.Pages {
		q := &state.Pages[i]
		q.Undo = slices.Clone(p.undoSteps)
		q.Order = slices.Clone(p.order)
		if len(q.Order) > 0 {
			state.Version = max(state.Version, 2)
		}
		q.Unsaved, q.TypeDirty = p.unsaved, p.typeDirty
		for j, e := range p.edits {
			if e.text != nil || isManualLayer(e.name) {
				state.Version = max(state.Version, 2)
			}
			q.Layers = append(q.Layers, projectLayer{Name: e.name, Text: e.text, Blob: fmt.Sprintf("layer-%d-%d", i, j), Rect: e.pixels.Rect, Hidden: e.hidden, Mask: e.remaining != nil})
		}
		for j := range p.letters {
			if p.letters[j].removed {
				state.Version = 3
				q.RemovedText = append(q.RemovedText, j)
			}
			if p.letters[j].hidden {
				q.HiddenText = append(q.HiddenText, j)
			}
		}
	}
	return state
}

func (c *chapter) documentPath() string {
	if c.project != "" {
		return c.project
	}
	return c.file
}

func (c *chapter) regionSource() ([]byte, error) {
	if c.folder || isImageFile(c.file) {
		data, err := json.Marshal(c)
		if err != nil {
			return nil, fmt.Errorf("đóng gói danh sách ảnh: %w", err)
		}
		return data, nil
	}
	return c.regionData()
}

func layerBytes(e patch) ([]byte, error) {
	r := e.pixels.Rect
	if len(e.pixels.Pix) != 4*r.Dx()*r.Dy() {
		return nil, errors.New("kích thước layer không hợp lệ")
	}
	if e.remaining == nil {
		return e.pixels.Pix, nil
	}
	if e.remaining.Rect != r || len(e.remaining.Pix) != r.Dx()*r.Dy() {
		return nil, errors.New("mặt nạ layer không khớp")
	}
	return slices.Concat(e.pixels.Pix, e.remaining.Pix), nil
}

func (c *chapter) writeProject(ctx context.Context, path string, state projectState, progress func(int)) error {
	return writeOutput(path, true, func(f *os.File) error {
		z := zip.NewWriter(f)
		put := func(name string, data []byte, method uint16) error {
			if stopErr := ctx.Err(); stopErr != nil {
				return stopErr
			}
			w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: method})
			if err == nil {
				_, err = w.Write(data)
			}
			if err != nil {
				return fmt.Errorf("ghi %s: %w", name, err)
			}
			return nil
		}
		regions, err := c.regionSource()
		if err != nil {
			return err
		}
		if writeErr := put("regions.json", regions, zip.Deflate); writeErr != nil {
			return writeErr
		}
		if state.HasTypeset {
			data, readErr := readLocal(c.typesetFile)
			if readErr != nil {
				return readErr
			}
			if sha256.Sum256(data) != c.layoutHash {
				return errors.New("bản dịch đã thay đổi bên ngoài, hãy tải lại")
			}
			if writeErr := put("typeset.json", data, zip.Deflate); writeErr != nil {
				return writeErr
			}
		}
		pixels := 0
		for i, p := range c.Pages {
			if stopErr := ctx.Err(); stopErr != nil {
				return stopErr
			}
			progress(i + 1)
			src, readErr := p.data(c.dir)
			if readErr != nil {
				return readErr
			}
			if writeErr := put(fmt.Sprintf("images/%d", i), src, zip.Store); writeErr != nil {
				return writeErr
			}
			q := &state.Pages[i]
			q.Unsaved, q.TypeDirty = false, false
			for j, e := range p.edits {
				pixels += e.pixels.Rect.Dx() * e.pixels.Rect.Dy()
				if pixels > maxLayerPixels {
					return errors.New("tổng layer xóa vượt giới hạn dự án")
				}
				data, encodeErr := layerBytes(e)
				if encodeErr != nil {
					return encodeErr
				}
				if writeErr := put(q.Layers[j].Blob, data, zip.Deflate); writeErr != nil {
					return writeErr
				}
			}
		}
		data, err := json.Marshal(state)
		if err != nil {
			return fmt.Errorf("mã hóa dự án: %w", err)
		}
		if len(data) > maxManifest {
			return errors.New("danh sách layer quá lớn")
		}
		if writeErr := put("project.json", data, zip.Deflate); writeErr != nil {
			return writeErr
		}
		if err = z.Close(); err != nil {
			return fmt.Errorf("đóng gói dự án: %w", err)
		}
		return ctx.Err()
	})
}

const (
	maxManifest    = 32 << 20
	maxLayerPixels = 4 * maxPixels
)

func readEntry(src fs.FS, name string, limit int) ([]byte, error) {
	f, err := src.Open(name)
	if err != nil {
		return nil, fmt.Errorf("mở %s: %w", name, err)
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < 0 || info.Size() > int64(limit) {
		return nil, errors.Join(fmt.Errorf("mục %s không hợp lệ hoặc quá lớn", name), err, f.Close())
	}
	data, readErr := io.ReadAll(io.LimitReader(f, info.Size()+1))
	if err = errors.Join(readErr, f.Close()); err != nil {
		return nil, fmt.Errorf("đọc %s: %w", name, err)
	}
	if int64(len(data)) != info.Size() {
		return nil, fmt.Errorf("sai kích thước %s", name)
	}
	return data, nil
}

func (s *projectState) restore(c *chapter, src fs.FS) error {
	if (s.Version < 1 || s.Version > 3) || len(s.Pages) != len(c.Pages) || s.Page < 0 || s.Page >= len(c.Pages) ||
		s.Tool < 0 || (s.Version == 1 && s.Tool > 2) || s.Tool >= len(artTools) || (s.Zoom < 0 && s.Zoom != -1) || s.Zoom > 1e5 || (s.Zoom > 0 && s.Zoom < 1e-9) ||
		s.X < -1e11 || s.X > 1e11 || s.Y < -1e11 || s.Y > 1e11 || s.HasTypeset != (c.typesetFile != "") {
		return errors.New("phiên bản hoặc trạng thái dự án không hợp lệ")
	}
	if s.Version >= 2 && (s.ActiveLayer > len(s.Pages[s.Page].Layers) || s.ActiveLayer < -len(c.Pages[s.Page].letters)) {
		return errors.New("layer đã chọn không hợp lệ")
	}
	n := len(c.Pages[s.Page].boxes)
	if s.Selected < 0 || s.Selected >= max(1, n) || s.Anchor < 0 || s.Anchor > n {
		return errors.New("vùng chọn không hợp lệ")
	}
	for _, i := range s.Marked {
		if i < 0 || i >= n {
			return errors.New("nhóm vùng chọn không hợp lệ")
		}
	}
	remaining := maxLayerPixels
	for i := range s.Pages {
		q := &s.Pages[i]
		p := c.Pages[i]
		p.hideTranslations = s.HideTranslations
		p.unsaved, p.typeDirty = q.Unsaved, q.TypeDirty
		for _, j := range q.RemovedText {
			if s.Version < 3 || j < 0 || j >= len(p.letters) || p.letters[j].removed || (s.Page == i && s.ActiveLayer == -j-1) {
				return errors.New("layer chữ đã xóa không hợp lệ")
			}
			p.letters[j].removed = true
		}
		for _, j := range q.HiddenText {
			if j < 0 || j >= len(p.letters) {
				return errors.New("layer chữ bị ẩn không tồn tại")
			}
			p.letters[j].hidden = true
		}
		if len(q.Layers) > 0 && (len(q.Undo) == 0 || q.Undo[0] != 0) {
			return errors.New("thiếu lịch sử hoàn tác")
		}
		for j, k := range q.Undo {
			if k < 0 || k >= len(q.Layers) || (j > 0 && q.Undo[j-1] >= k) {
				return errors.New("lịch sử hoàn tác không hợp lệ")
			}
		}
		p.undoSteps = q.Undo
		ids := make(map[string]bool, len(p.boxes))
		for _, b := range p.boxes {
			ids[b.id] = true
		}
		for j, l := range q.Layers {
			kind, id, _ := strings.Cut(l.Name, " ")
			r := l.Rect
			known := (kind == "Clean" || kind == "Gemini") && ids[id]
			if s.Version >= 2 && isManualLayer(l.Name) && id == fmt.Sprint(j+1) {
				known = true
			}
			if !known || (l.Text != nil) != (kind == "Text") || (kind == "Selection" && !l.Mask) || r.Empty() || !r.In(image.Rect(0, 0, p.Width, p.Height)) ||
				!strings.HasPrefix(l.Blob, "layer-") || strings.ContainsAny(l.Blob, "/\\:") || !filepath.IsLocal(l.Blob) {
				return fmt.Errorf("layer không hợp lệ ở trang %d", i+1)
			}
			area := r.Dx() * r.Dy()
			remaining -= area
			if remaining < 0 {
				return errors.New("tổng layer xóa vượt giới hạn dự án")
			}
			size := area * 4
			if l.Mask {
				size += area
			}
			data, err := readEntry(src, l.Blob, size)
			if err != nil {
				return err
			}
			if len(data) != size {
				return fmt.Errorf("sai kích thước layer %s", l.Name)
			}
			e := patch{name: l.Name, hidden: l.Hidden, pixels: &image.NRGBA{Pix: data[: area*4 : area*4], Stride: 4 * r.Dx(), Rect: r}}
			if l.Mask {
				e.remaining = &image.Alpha{Pix: data[area*4:], Stride: r.Dx(), Rect: r}
			}
			if l.Text != nil {
				box, err := l.Text.geometry(p, region{unit: j})
				if err != nil || box != r || len(l.Text.PNG) != 0 || l.Text.checkInk(e.pixels) != nil {
					return fmt.Errorf("layer chữ tự do không hợp lệ ở trang %d", i+1)
				}
				e.text = l.Text
			}
			p.edits = append(p.edits, e)
		}
		if len(q.Order) != 0 {
			if s.Version < 2 || len(q.Order) != len(p.edits)+len(p.letters) {
				return errors.New("số layer không khớp thứ tự")
			}
			seen := make(map[int]bool)
			for _, id := range q.Order {
				if id == 0 || id < -len(p.letters) || id > len(p.edits) || seen[id] {
					return errors.New("thứ tự layer không hợp lệ")
				}
				seen[id] = true
			}
			p.order = slices.Clone(q.Order)
		}
	}
	c.resume = s
	return nil
}

func readProject(path, dir string) (result *chapter, err error) {
	f, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil, fmt.Errorf("mở dự án: %w", err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("kiểm tra dự án: %w", err)
	}
	z, err := zip.NewReader(f, info.Size())
	if err != nil {
		return nil, fmt.Errorf("đọc gói dự án: %w", err)
	}
	names := make(map[string]bool, len(z.File))
	for _, entry := range z.File {
		if names[entry.Name] || !fs.ValidPath(entry.Name) || strings.ContainsAny(entry.Name, "\\:") || (strings.HasPrefix(entry.Name, "images/") && entry.Method != zip.Store) {
			return nil, errors.New("danh mục dự án không hợp lệ")
		}
		names[entry.Name] = true
	}
	manifest, err := readEntry(z, "project.json", maxManifest)
	if err != nil {
		return nil, err
	}
	var state projectState
	if err = json.Unmarshal(manifest, &state); err != nil {
		return nil, fmt.Errorf("đọc dự án: %w", err)
	}
	if state.Version < 1 || state.Version > 3 {
		return nil, errors.New("phiên bản .afang chưa được hỗ trợ")
	}
	regions, err := readEntry(z, "regions.json", 64<<20)
	if err != nil {
		return nil, err
	}
	file := filepath.Join(dir, "regions.json")
	if loadErr := writeAtomic(file, regions); loadErr != nil {
		return nil, loadErr
	}
	c, err := readChapter(file)
	if err != nil {
		return nil, err
	}
	c.projectModified = info.ModTime().UnixNano()
	c.workDir, c.project, c.dir = dir, path, filepath.Join(dir, "images")
	if err = os.Mkdir(c.dir, 0o700); err != nil {
		return nil, fmt.Errorf("tạo thư mục ảnh: %w", err)
	}
	if state.HasTypeset {
		data, readErr := readEntry(z, "typeset.json", 128<<20)
		if readErr != nil {
			return nil, readErr
		}
		layout := filepath.Join(dir, "project_typeset.json")
		if loadErr := writeAtomic(layout, data); loadErr != nil {
			return nil, loadErr
		}
		if loadErr := c.attachLayout(layout); loadErr != nil {
			return nil, loadErr
		}
	}
	if loadErr := state.restore(c, z); loadErr != nil {
		return nil, loadErr
	}
	// Only verified, flat image names are written. Archive paths are never extracted.
	for i, p := range c.Pages {
		data, readErr := readEntry(z, fmt.Sprintf("images/%d", i), 160<<20)
		if readErr != nil {
			return nil, readErr
		}
		if !strings.EqualFold(fmt.Sprintf("%x", sha256.Sum256(data)), p.SHA256) {
			return nil, fmt.Errorf("ảnh %s trong dự án đã thay đổi", p.Image)
		}
		if loadErr := writeOutput(filepath.Join(c.dir, p.Image), false, func(f *os.File) error { _, e := f.Write(data); return e }); loadErr != nil {
			return nil, loadErr
		}
	}
	return c, nil
}

func (c *chapter) attachLayout(path string) error {
	letters, err := c.readTypeset(path)
	if err != nil {
		return err
	}
	for i, p := range c.Pages {
		p.letters = letters[i]
	}
	c.typesetFile = path
	return nil
}
