package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"slices"
	"strings"
)

type slot struct{ page, index int }
type captionChanges map[slot]*caption

type editRequest struct {
	text                     string
	frame                    image.Rectangle
	preset                   fontPreset
	group                    *captionGroup
	color, strokeColor, wrap string
	setSize, setWrap         bool
	sizePT                   float64
	stepPT                   int
	stroke, rows             int
	// Zero keeps each layer's style, +1 enables it and -1 clears it.
	bold, italic, underline int
}

func (r editRequest) hasStyle() bool { return r.bold != 0 || r.italic != 0 || r.underline != 0 }

func (r editRequest) emptyBatch() bool {
	return r.group != nil && !r.setSize && !r.setWrap && r.color == "" && r.strokeColor == "" && r.preset.ID == 0 && !r.hasStyle()
}

type captionGroup struct{ slots []slot }

const (
	markedScope  = "Vùng đã chọn"
	pageScope    = "Trang này"
	presetScope  = "Cùng preset trong chương"
	chapterScope = "Cả chương"
)

func captionGroups(pages []*page, target slot, marked []bool) map[string]*captionGroup {
	groups := map[string]*captionGroup{markedScope: {}, pageScope: {}, presetScope: {}, chapterScope: {}}
	base := pages[target.page].letters[target.index].info.Preset
	for j, p := range pages {
		for i := range p.letters {
			if p.letters[i].removed {
				continue
			}
			at := slot{j, i}
			add := func(scope string) { g := groups[scope]; g.slots = append(g.slots, at) }
			add(chapterScope)
			if j == target.page {
				add(pageScope)
				if i < len(marked) && marked[i] {
					add(markedScope)
				}
			}
			if samePreset(base, p.letters[i].info.Preset) {
				add(presetScope)
			}
		}
	}
	return groups
}

func samePreset(a, b fontPreset) bool { return a.ID == b.ID && a.Font == b.Font && a.Name == b.Name }

func (layer caption) moved(delta image.Point) *caption {
	img := *layer.pixels
	img.Rect = img.Rect.Add(delta)
	layer.pixels = &img
	t := &layer.info
	t.Box = rectValues(img.Rect)
	t.LineBoxes = slices.Clone(t.LineBoxes)
	for j, b := range t.LineBoxes {
		t.LineBoxes[j] = []int{b[0] + delta.X, b[1] + delta.Y, b[2] + delta.X, b[3] + delta.Y}
	}
	if t.Baseline != nil {
		y := *t.Baseline + delta.Y
		t.Baseline = &y
	}
	if len(t.Optical) == 2 {
		t.Optical = []float64{t.Optical[0] + float64(delta.X), t.Optical[1] + float64(delta.Y)}
	}
	if len(t.Offset) == 2 {
		delta = delta.Add(image.Pt(t.Offset[0], t.Offset[1]))
	}
	t.Offset = nil
	if delta != (image.Point{}) {
		t.Offset = []int{delta.X, delta.Y}
	}
	return &layer
}

func copyPages(c *chapter) []*page {
	pages := make([]*page, len(c.Pages))
	for j, p := range c.Pages {
		frozen := *p
		frozen.letters = slices.Clone(p.letters)
		pages[j] = &frozen
	}
	return pages
}

// Build every requested change against a frozen chapter before the single save.
func refit(ctx context.Context, lib *fontLibrary, pages []*page, target slot, req editRequest) (captionChanges, error) {
	targets := []slot{target}
	if req.group != nil {
		targets = req.group.slots
		if len(targets) == 0 || !slices.Contains(targets, target) {
			return nil, errors.New("chọn vùng cần sửa")
		}
		if req.emptyBatch() {
			return nil, errors.New("chọn thuộc tính muốn áp dụng cho các vùng")
		}
	}
	changes := captionChanges{}
	get := func(at slot) *caption {
		if changed := changes[at]; changed != nil {
			return changed
		}
		return &pages[at.page].letters[at.index]
	}
	fit := func(at slot, t typeItem, ceiling float64) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		p := pages[at.page]
		var avoid []*image.NRGBA
		for i := range p.letters {
			if i != at.index {
				avoid = append(avoid, get(slot{at.page, i}).pixels)
			}
		}
		layer, err := fitCaption(ctx, lib, p, at.index, t, ceiling, avoid)
		if err != nil {
			return fmt.Errorf("%s · vùng %s: %w", p.Page, p.boxes[at.index].id, err)
		}
		if req.frame.Empty() {
			layer.outlines = nil
		}
		changes[at] = layer
		return nil
	}
	keepSize := req.group != nil && !req.setSize
	paintOnly := keepSize && req.preset.ID == 0 && !req.setWrap && !req.hasStyle()
	groups := map[string][]slot{}
	for _, at := range targets {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		src := get(at)
		t := src.info
		if !req.frame.Empty() {
			t.Source, t.Safe = rectValues(req.frame), rectValues(req.frame)
			t.Offset, t.Outset = nil, 0
		}
		if req.group == nil {
			t.Text = req.text
		}
		if req.preset.ID > 0 {
			t.Preset = req.preset
			t.Preset.Vertical = false // Use the face from a vertical TPL tool for horizontal Vietnamese.
		}
		if req.bold != 0 || req.italic != 0 {
			bold, italic := t.Preset.emphasis()
			if req.bold != 0 {
				bold = req.bold > 0
			}
			if req.italic != 0 {
				italic = req.italic > 0
			}
			if err := lib.styleFace(&t.Preset, bold, italic); err != nil {
				return nil, fmt.Errorf("%s · vùng %s: %w", t.Page, t.ID, err)
			}
		}
		if req.underline != 0 {
			t.Underline = req.underline > 0
		}
		if req.color != "" {
			t.Color = req.color
		}
		if req.strokeColor != "" {
			t.Stroke, t.StrokeColor = req.stroke, req.strokeColor
		}
		if req.setWrap {
			t.Wrap, t.Rows = req.wrap, req.rows
		}
		if req.stepPT != 0 {
			t.Fixed, t.Rows, t.Outset = true, 0, 0
			t.SizePT += float64(req.stepPT)
			if t.SizePT <= 0 {
				return nil, fmt.Errorf("vùng %s: cỡ chữ phải lớn hơn 0 pt", t.ID)
			}
		} else if req.setSize {
			t.Fixed = req.sizePT != 0
			if t.Fixed {
				t.SizePT = req.sizePT
			} else {
				t.Outset = 0
			}
		}
		if paintOnly {
			p := pages[at.page]
			painted, err := src.repaint(t, p, at.index)
			if err != nil {
				return nil, fmt.Errorf("%s · vùng %s: %w", p.Page, p.boxes[at.index].id, err)
			}
			changes[at] = painted
			continue
		}
		t.Fixed = t.Fixed || keepSize
		err := fit(at, t, math.Inf(1))
		if req.stepPT != 0 && errors.Is(err, errCaptionFit) {
			// A manual size step may need more room than the original auto-fit.
			// Keep the center and allow only the requested growth plus rounding.
			box := src.pixels.Rect
			growth := float64(max(box.Dx(), box.Dy())) * float64(max(0, req.stepPT)) / (2 * src.info.SizePT)
			limit := int(min(float64(max(pages[at.page].Width, pages[at.page].Height)), float64(src.info.Outset+2)+math.Ceil(growth)))
			for extra := 1; ; extra *= 2 {
				t.Outset = min(extra, limit)
				err = fit(at, t, math.Inf(1))
				if !errors.Is(err, errCaptionFit) || t.Outset == limit {
					break
				}
			}
		}
		if err != nil {
			if keepSize && errors.Is(err, errCaptionFit) {
				return nil, fmt.Errorf("%w. Có thể tích Cỡ và Tự căn", err)
			}
			return nil, err
		}
		if keepSize {
			changes[at].info.Fixed = src.info.Fixed
		}
		if t.Double != "" {
			groups[t.Double] = nil
		}
	}
	// Compare the final outlines: one neighbor can shrink while the other grows.
	if paintOnly && req.strokeColor != "" {
		for _, at := range targets {
			p := pages[at.page]
			if req.stroke <= p.letters[at.index].info.Stroke {
				continue
			}
			for i := range p.letters {
				if i != at.index && inkOverlaps(changes[at].pixels, get(slot{at.page, i}).pixels) {
					return nil, fmt.Errorf("%s · viền vùng %s chạm chữ vùng %s. Giảm viền hoặc di chuyển vùng", p.Page, p.boxes[at.index].id, p.boxes[i].id)
				}
			}
		}
	}
	if len(groups) == 0 {
		return changes, nil
	}
	for j, p := range pages {
		for i := range p.letters {
			label := p.letters[i].info.Double
			if _, ok := groups[label]; ok {
				groups[label] = append(groups[label], slot{j, i})
			}
		}
	}
	for _, members := range groups {
		// An explicitly chosen size is binding. Move an automatic partner up
		// to the nearest legal size when increasing a single chamber.
		var floor float64
		for _, at := range members {
			if t := get(at).info; t.Fixed {
				floor = max(floor, t.SizePT-2)
			}
		}
		for _, at := range members {
			t := get(at).info
			if t.SizePT < floor-.00001 {
				if t.Fixed {
					return nil, fmt.Errorf("bóng đôi %s có hai cỡ cố định lệch quá 2 pt", t.Double)
				}
				t.SizePT, t.Fixed = floor, true
				if err := fit(at, t, math.Inf(1)); err != nil {
					return nil, fmt.Errorf("không cân được bóng đôi trong 2 pt: %w", err)
				}
				changes[at].info.Fixed = false
			}
		}
		for pass := 0; ; pass++ {
			if pass >= 32 {
				return nil, errors.New("không cân được hai khoang trong giới hạn 2 pt")
			}
			smallest := math.Inf(1)
			for _, at := range members {
				smallest = min(smallest, get(at).info.SizePT)
			}
			changed := false
			for _, at := range members {
				t := get(at).info
				if t.SizePT > smallest+2.00001 {
					if t.Fixed {
						return nil, fmt.Errorf("cỡ đã chọn làm bóng đôi %s lệch quá 2 pt", t.Double)
					}
					if err := fit(at, t, smallest+2); err != nil {
						return nil, fmt.Errorf("không thể cân bóng đôi: %w", err)
					}
					changed = true
				}
			}
			if !changed {
				break
			}
		}
	}
	return changes, nil
}

func updatedItem(raw json.RawMessage, layer *caption, moving bool) (json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("đọc thuộc tính vùng: %w", err)
	}
	item := layer.info
	if !moving {
		var buf bytes.Buffer
		if err := png.Encode(&buf, layer.pixels); err != nil {
			return nil, fmt.Errorf("kết xuất chữ: %w", err)
		}
		item.PNG = buf.Bytes()
	}
	patchBytes, err := json.Marshal(&item)
	if err != nil {
		return nil, fmt.Errorf("mã hóa layer: %w", err)
	}
	var patchFields map[string]json.RawMessage
	if err = json.Unmarshal(patchBytes, &patchFields); err != nil {
		return nil, fmt.Errorf("đọc bố cục mới: %w", err)
	}
	if moving {
		// A drag changes geometry only. Keep the original PNG and style metadata.
		for key := range patchFields {
			switch key {
			case "type_bbox", "line_boxes", "baseline_y", "optical_center", "viewer_offset":
			default:
				delete(patchFields, key)
			}
		}
	}
	// Keep TPL-specific metadata when only the words or the size changed.
	if data := fields["preset"]; !moving && data != nil {
		var existing fontPreset
		if err = json.Unmarshal(data, &existing); err != nil {
			return nil, fmt.Errorf("đọc preset cũ: %w", err)
		}
		if existing == item.Preset {
			patchFields["preset"] = data
		}
	}
	for key := range fields {
		k := strings.ToLower(key)
		switch {
		case k == "viewer_offset" || patchFields[k] != nil:
			delete(fields, key)
		case moving:
			continue
		case k == "part":
			fields[key] = patchFields["text"]
		case slices.Contains([]string{"keep_together", "size", "faux_bold", "viewer_wrap", "viewer_rows", "viewer_fixed_pt", "viewer_outset_px", "underline"}, k):
			delete(fields, key)
		}
	}
	for key, v := range patchFields {
		fields[key] = v
	}
	fields["viewer_edited"] = json.RawMessage("true")
	data, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("mã hóa vùng: %w", err)
	}
	return data, nil
}

// Preserve the source TXT/plan/TPL fingerprints and untouched extension fields.
// Re-run the normal importer before replacing the file or any live layer.
func (c *chapter) saveCaptions(changes captionChanges) error {
	path := c.typesetFile
	raw, err := readLocal(path)
	if err != nil {
		return err
	}
	if sha256.Sum256(raw) != c.layoutHash {
		return errors.New("bản dàn chữ đã thay đổi bên ngoài. Nhấn F5 để tải lại")
	}
	var root map[string]json.RawMessage
	if err = json.Unmarshal(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}), &root); err != nil {
		return fmt.Errorf("đọc JSON: %w", err)
	}
	key := "items"
	if root[key] == nil {
		key = "Items"
	}
	var items []json.RawMessage
	if err = json.Unmarshal(root[key], &items); err != nil {
		return fmt.Errorf("đọc danh sách layer: %w", err)
	}
	pending := map[string]slot{}
	for at, layer := range changes {
		if layer == nil || c.Pages[at.page].letters[at.index].info.ID != layer.info.ID {
			return errors.New("sai vùng đang chỉnh")
		}
		pending[layer.info.ID] = at
	}
	for i, rawItem := range items {
		var id struct{ ID string }
		if err = json.Unmarshal(rawItem, &id); err != nil {
			return fmt.Errorf("đọc ID vùng: %w", err)
		}
		if at, ok := pending[id.ID]; ok {
			layer := changes[at]
			moving := !slices.Equal(layer.info.Offset, c.Pages[at.page].letters[at.index].info.Offset)
			items[i], err = updatedItem(rawItem, layer, moving)
			if err != nil {
				return err
			}
			delete(pending, id.ID)
		}
	}
	if len(pending) != 0 || len(changes) == 0 {
		return errors.New("không tìm thấy vùng đã sửa")
	}
	root[key], err = json.Marshal(items)
	if err != nil {
		return fmt.Errorf("mã hóa danh sách: %w", err)
	}
	data, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return fmt.Errorf("mã hóa bản dịch: %w", err)
	}
	data = append(data, '\n')
	if len(data) > 128<<20 {
		return errors.New("bản dàn chữ vượt 128 MiB")
	}
	verified, err := c.parseTypeset(path, data)
	if err != nil {
		return fmt.Errorf("kiểm tra trước khi lưu: %w", err)
	}
	current, err := imageDigest(path)
	if err != nil {
		return err
	}
	if current != fmt.Sprintf("%x", c.layoutHash) {
		return errors.New("file đã thay đổi trong lúc kiểm tra. Nhấn F5 để tải lại")
	}
	if err := writeAtomic(path, data); err != nil {
		return err
	}
	c.layoutHash = sha256.Sum256(data)
	for at := range changes {
		p := c.Pages[at.page]
		next := verified[at.page][at.index]
		next.removed = p.letters[at.index].removed
		next.hidden = p.letters[at.index].hidden
		p.letters[at.index] = next
	}
	return nil
}
