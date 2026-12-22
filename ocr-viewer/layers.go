package main

import (
	"fmt"
	"image"
	"image/draw"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Stack order is bottom to top. Positive IDs address edits, negative IDs
// address imported captions. Neither slice moves when a layer is raised.
type layerUndo struct {
	after, edit    int
	before         patch
	bounds         image.Rectangle // Original layer bounds for a stroke undo.
	order          []int
	removed, moved int
	steps          []int
}

func (p *page) canUndo() bool { return len(p.undoSteps) > 0 || len(p.layerHistory) > 0 }

func (p *page) layerIDs() []int {
	ids := p.allLayerIDs()
	for i, id := range ids {
		if id < 0 && p.letters[-id-1].removed {
			out := make([]int, i, len(ids))
			copy(out, ids[:i])
			for _, other := range ids[i+1:] {
				if other > 0 || !p.letters[-other-1].removed {
					out = append(out, other)
				}
			}
			return out
		}
	}
	return ids
}

func (p *page) allLayerIDs() []int {
	if len(p.order) != 0 {
		return p.order
	}
	return p.appendLayers(make([]int, 0, len(p.edits)+len(p.letters)), nil)
}

func (p *page) syncOrder() {
	if len(p.order) == 0 {
		return
	}
	order := make([]int, 0, len(p.letters)+len(p.edits))
	seen := make(map[int]bool)
	for _, id := range p.order {
		if id <= len(p.edits) && id >= -len(p.letters) {
			order = append(order, id)
			seen[id] = true
		}
	}
	p.order = p.appendLayers(order, seen)
}

// Cleanup samples the artwork without lettering. Keep it below the first
// text layer, leaving existing explicit layer moves and edit IDs intact.
func (p *page) appendLayers(order []int, seen map[int]bool) []int {
	firstText := slices.IndexFunc(order, func(id int) bool { return id < 0 || p.edits[id-1].text != nil })
	for i, e := range p.edits {
		if seen[i+1] {
			continue
		}
		if firstText < 0 && e.text != nil {
			firstText = len(order)
		}
		if firstText >= 0 && e.isCleanup() {
			order = slices.Insert(order, firstText, i+1)
			firstText++
			continue
		}
		order = append(order, i+1)
	}
	for i := range p.letters {
		if !seen[-i-1] {
			order = append(order, -i-1)
		}
	}
	return order
}

func (e patch) isCleanup() bool {
	kind, _, _ := strings.Cut(e.name, " ")
	switch kind {
	case "Redraw", "Clean", "Gemini", "Repair":
		return true
	}
	return false
}

func (p *page) layer(id int) patch {
	if id > 0 {
		return p.edits[id-1]
	}
	c := &p.letters[-id-1]
	e := c.patch
	e.text = &c.info
	return e
}

func (e patch) isSelection() bool { return strings.HasPrefix(e.name, "Selection ") }

func (p *page) markExported(kind outputKind) {
	if kind == outputPNG {
		return
	}
	// Saved masks exist only in .afang. Exporting a PSD must not discard the close warning.
	p.unsaved = kind == outputPSD && p.unsaved && slices.ContainsFunc(p.edits, patch.isSelection)
	p.typeDirty = false
}

func (p *page) psdLayers() []patch {
	layers := make([]patch, 0, len(p.edits)+len(p.letters))
	for _, id := range p.layerIDs() {
		e := p.layer(id)
		if !e.isSelection() {
			layers = append(layers, e)
		}
	}
	return layers
}

func (p *page) render(dst draw.Image, original image.Image, rect image.Rectangle, skip int, text bool) {
	draw.Draw(dst, dst.Bounds(), original, rect.Min, draw.Src)
	for _, id := range p.layerIDs() {
		e := p.layer(id)
		if id == skip || e.hidden || e.isSelection() || (e.text != nil && !text) || (id < 0 && p.hideTranslations) {
			continue
		}
		if part := rect.Intersect(e.pixels.Rect); !part.Empty() {
			draw.Draw(dst, part.Sub(rect.Min).Add(dst.Bounds().Min), e.pixels, part.Min, draw.Over)
		}
	}
}

func (v *sheet) moveLayer(id, delta int) {
	visible := v.layerIDs()
	i := slices.Index(visible, id)
	to := i + delta
	if i < 0 || to < 0 || to >= len(visible) {
		return
	}
	v.redrawLayers(func() {
		v.layerHistory = append(v.layerHistory, layerUndo{after: len(v.edits), order: v.order, moved: id})
		order := slices.Clone(v.allLayerIDs())
		i, to = slices.Index(order, id), slices.Index(order, visible[to])
		order[i], order[to] = order[to], order[i]
		v.order = order
		v.activeLayer.Set(id)
	})
}

func (v *sheet) replaceLayer(id int, e patch) {
	v.layerHistory = append(v.layerHistory, layerUndo{after: len(v.edits), edit: id, before: v.edits[id-1]})
	area := v.edits[id-1].pixels.Rect.Union(e.pixels.Rect)
	v.edits[id-1] = e
	v.unsaved = true
	if e.text == nil {
		v.repaintArt(area)
	} else {
		v.refreshArea(area)
	}
}

func (a *app) arrow(delta image.Point) {
	if v := a.activePage(); v != nil {
		if v.resizing || v.drawing() || v.selecting || v.polygonOpen() || v.typing.Peek() || v.editSlot.Peek() != 0 || v.findOpen.Peek() {
			return
		}
		if id := v.activeLayer.Peek(); v.hasLayer(id) {
			if !v.busy.Peek() && a.batchPage.Peek() == 0 {
				v.translateLayer(id, delta)
			}
			return
		}
		if absInt(delta.Y) == 1 {
			v.choose(v.selected.Peek()+delta.Y, true)
		}
	}
	if absInt(delta.X) == 1 {
		a.goTo(a.index.Peek() + delta.X)
	}
}

func (v *sheet) translateLayer(id int, delta image.Point) {
	e := v.layer(id)
	if e.hidden || id < 0 && v.hideTranslations {
		ui.Current().Toast("Bật hiển thị layer trước khi di chuyển")
		return
	}
	r := e.pixels.Rect
	delta.X = clampInt(delta.X, -r.Min.X, v.Width-r.Max.X)
	delta.Y = clampInt(delta.Y, -r.Min.Y, v.Height-r.Max.Y)
	if delta == (image.Point{}) {
		return
	}
	if id < 0 {
		i := -id - 1
		moved := v.letters[i].moved(delta)
		if err := v.doc.Peek().saveCaptions(captionChanges{{v.page.index, i}: moved}); err != nil {
			v.problem.Set("Không thể di chuyển chữ: " + err.Error())
			return
		}
		v.problem.Set("")
		v.refreshArea(r.Union(moved.pixels.Rect))
		return
	}
	if e.text != nil {
		layer := caption{patch: e, info: *e.text}
		moved := layer.moved(delta)
		e = moved.patch
		e.text = &moved.info
	} else {
		pixels := *e.pixels
		pixels.Rect = r.Add(delta)
		e.pixels = &pixels
		if e.remaining != nil {
			mask := *e.remaining
			mask.Rect = mask.Rect.Add(delta)
			if e.remaining == v.mask.Peek() {
				v.setMask(&mask)
			}
			e.remaining = &mask
		}
	}
	v.problem.Set("")
	v.replaceLayer(id, e)
}

// Manual names and synthetic text IDs in a project refer to the edit slot.
// Keep those slots dense when deleting and undoing a layer.
func (p *page) renumberEdits(from int) {
	for i := from; i < len(p.edits); i++ {
		e := &p.edits[i]
		if !isManualLayer(e.name) {
			continue
		}
		kind, _, _ := strings.Cut(e.name, " ")
		e.name = fmt.Sprintf("%s %d", kind, i+1)
		if e.text != nil {
			info := *e.text
			info.ID = fmt.Sprintf("%04d-01", i+1)
			e.text = &info
		}
	}
}

func (p *page) hasLayer(id int) bool {
	return id > 0 && id <= len(p.edits) || id < 0 && id >= -len(p.letters) && !p.letters[-id-1].removed
}

func (v *sheet) deleteKey() {
	if v.polygonOpen() {
		v.popCorner()
		return
	}
	v.deleteLayer(v.activeLayer.Peek())
}

func (v *sheet) deleteLayer(id int) {
	if !v.hasLayer(id) || v.selecting || v.polygonOpen() || v.activePage() != v {
		return
	}
	v.redrawLayers(func() {
		v.hoverLayer, v.layerPreview = 0, nil
		v.activeLayer.Set(0)
		prev := layerUndo{removed: id, order: v.order, steps: v.undoSteps}
		if id < 0 {
			// Imported captions stay aligned with the OCR source even when removed from the stack.
			i := -id - 1
			v.letters[i].removed = true
			v.marked[i].Set(false)
			v.typeDirty = true
		} else {
			index := id - 1
			prev.before = v.edits[index]
			if prev.before.isSelection() && v.mask.Peek() == prev.before.remaining {
				v.setMask(nil)
			}
			v.edits = slices.Delete(v.edits, index, index+1)
			v.renumberEdits(index)
			v.order = nil
			for _, other := range prev.order {
				if other == id {
					continue
				}
				if other > id {
					other--
				}
				v.order = append(v.order, other)
			}
			v.undoSteps = nil
			for _, start := range prev.steps {
				if start > index {
					start--
				}
				if start < len(v.edits) && (len(v.undoSteps) == 0 || start > v.undoSteps[len(v.undoSteps)-1]) {
					v.undoSteps = append(v.undoSteps, start)
				}
			}
		}
		prev.after = len(v.edits)
		v.layerHistory = append(v.layerHistory, prev)
		ui.Current().Toast("Đã xóa layer · Ctrl+Z để hoàn tác")
	})
}

func (v *sheet) restoreDeleted(prev layerUndo) {
	id := prev.removed
	if id < 0 {
		v.letters[-id-1].removed = false
		v.typeDirty = true
	} else {
		v.edits = slices.Insert(v.edits, id-1, prev.before)
		v.renumberEdits(id - 1)
		v.order, v.undoSteps = prev.order, prev.steps
	}
	v.activeLayer.Set(id)
}
