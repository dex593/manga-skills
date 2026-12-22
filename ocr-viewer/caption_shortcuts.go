package main

import (
	"context"
	"fmt"
	"image"
	"slices"

	"github.com/egoist/mygo/ui"
)

// Prefer a visible glyph over another layer's transparent margins.
func (v *sheet) hitRegion(pt ui.Point, labels bool) int {
	pos := v.transform().pixel(pt.X, pt.Y)
	hit := -1
	for i := range v.boxes {
		b := v.labels[i]
		if labels && v.numbers.Peek() && pt.X >= b.X && pt.X < b.X+b.W && pt.Y >= b.Y && pt.Y < b.Y+b.H {
			return i
		}
		if !pos.In(v.displayRect(i)) {
			continue
		}
		if v.showsCaption(i) && v.letters[i].pixels.NRGBAAt(pos.X, pos.Y).A != 0 {
			return i
		}
		if hit < 0 || v.showsCaption(i) {
			hit = i
		}
	}
	return hit
}

func (v *sheet) selectRegion(i int, reveal, add bool) {
	v.activeLayer.Set(0)
	if add && v.hasLayer(-i-1) {
		if v.anchor != 0 && v.anchor != i+1 && v.hasLayer(-v.anchor) {
			v.marked[v.anchor-1].Set(true)
		}
		v.anchor = 0
		toggle(v.marked[i])
	} else {
		v.clearMarks()
		v.anchor = i + 1
	}
	v.choose(i, reveal)
}

func (v *sheet) selectionRect() ui.Rect {
	a, b := v.start, v.prev
	x, y := min(a.X, b.X), min(a.Y, b.Y)
	return ui.Rect{X: x, Y: y, W: max(a.X, b.X) - x, H: max(a.Y, b.Y) - y}
}

func (v *sheet) selectArea() {
	t, area := v.transform(), v.selectionRect()
	v.anchor = 0
	first := -1
	for i := range v.letters {
		if !v.letters[i].removed && overlap(area, t.box(v.displayRect(i))) {
			v.marked[i].Set(true)
			if first < 0 {
				first = i
			}
		}
	}
	if first >= 0 {
		v.activeLayer.Set(0)
		v.choose(first, false)
	}
}

func (v *sheet) toggleTranslations() {
	if v.resizing || v.busy.Peek() {
		return
	}
	hide := !v.hideTranslations
	for _, p := range v.doc.Peek().Pages {
		p.hideTranslations = hide
	}
	v.refreshPixels()
}

var sizeKeys = map[ui.Key]int{
	ui.KeyLeft: -1, ui.KeyDown: -1, ui.KeyComma: -1,
	ui.KeyRight: 1, ui.KeyUp: 1, ui.KeyPeriod: 1,
}

func sizeShortcuts(step func(int)) {
	for key, delta := range sizeKeys {
		ui.Shortcut(ui.Ctrl|ui.Shift, key, func() { step(delta) })
	}
}

func (v *sheet) stepSize(step int) {
	if v.editSlot.Peek() != 0 || v.resizing || v.selecting || v.drawing() || v.batchPage.Peek() != 0 {
		return
	}
	active := v.activeLayer.Peek()
	group := &captionGroup{}
	switch {
	case active > 0:
		if !v.hasLayer(active) || v.layer(active).text == nil {
			return
		}
		group.slots = []slot{{v.page.index, -active}}
	case v.hideTranslations:
		ui.Current().Toast("Bật lại bản dịch để chỉnh cỡ chữ")
		return
	case active < 0 && v.stackOpen.Peek() && v.hasLayer(active):
		group.slots = []slot{{v.page.index, -active - 1}}
	default:
		for i, mark := range v.marked {
			if mark.Peek() && v.hasLayer(-i-1) {
				group.slots = append(group.slots, slot{v.page.index, i})
			}
		}
	}
	if len(group.slots) == 0 {
		if !v.hasLayer(-v.selected.Peek() - 1) {
			return
		}
		group.slots = []slot{{v.page.index, v.selected.Peek()}}
	}
	if v.busy.Peek() {
		if v.sizeGroup != nil && slices.Equal(v.sizeGroup.slots, group.slots) {
			v.pendingPT += step
		}
		return
	}
	v.beginTextResize(group, step, image.Rectangle{})
}

func (v *sheet) beginTextResize(group *captionGroup, step int, frame image.Rectangle) {
	ctx, cancel := context.WithCancel(context.Background())
	v.cancel, v.sizeGroup = cancel, group
	v.busy.Set(true)
	v.problem.Set("")
	v.resizeLetters(ctx, group, step, frame)
}

// Resolve fonts on demand, including the first shortcut before opening F2.
// Repeated keys accumulate for the same selection while its preview is fitting.
func (v *sheet) resizeLetters(ctx context.Context, group *captionGroup, step int, frame image.Rectangle) {
	host, c := ui.Current(), v.doc.Peek()
	lib := v.fonts.Peek()
	var pages []*page
	req := editRequest{group: group, setSize: true, stepPT: step, frame: frame}
	manual := -group.slots[0].index
	if manual > 0 {
		pages = []*page{v.textDraft(manual, image.Rectangle{})}
		req.group = &captionGroup{slots: []slot{{}}}
		if t := pages[0].letters[0].info; !frame.Empty() && t.Fixed {
			req.sizePT = t.SizePT
		}
	} else {
		pages = copyPages(c)
	}
	if lib == nil {
		host.Toast("Đang đọc font trên máy…")
	}
	go func() {
		var err error
		if lib == nil {
			lib, err = listFonts(ctx, systemFontDirs())
		}
		var changes captionChanges
		if err == nil {
			changes, err = refit(ctx, lib, pages, req.group.slots[0], req)
		}
		host.Post(func() {
			if ctx.Err() != nil || v.current.Peek() != v || v.doc.Peek() != c {
				return
			}
			next := v.pendingPT
			v.pendingPT = 0
			if lib != nil {
				v.fonts.Set(lib)
			}
			if err == nil && manual > 0 {
				v.updateFreeText(manual, changes[slot{}])
			} else if err == nil {
				err = c.saveCaptions(changes)
				if err == nil {
					v.refreshPixels()
				}
			}
			if err == nil && next != 0 {
				v.resizeLetters(ctx, group, next, image.Rectangle{})
				return
			}
			v.cancel()
			v.cancel, v.sizeGroup = nil, nil
			v.busy.Set(false)
			if err != nil {
				if !frame.Empty() {
					v.problem.Set("Không đổi được khung chữ: " + err.Error())
				} else {
					v.problem.Set("Không đổi cỡ chữ: " + err.Error())
				}
				return
			}
			note := ""
			for _, layer := range changes {
				if layer.info.Outset > 0 {
					note = " · Đã nới khoang, kiểm tra viền bóng"
					break
				}
			}
			switch {
			case manual > 0:
				host.Toast(fmt.Sprintf("Chữ tự do · %g pt", changes[slot{}].info.SizePT) + note)
			case len(group.slots) == 1:
				t := changes[group.slots[0]].info
				host.Toast(fmt.Sprintf("Vùng %s · %g pt", v.boxes[group.slots[0].index].id, t.SizePT) + note)
			default:
				host.Toast(fmt.Sprintf("Đã căn lại %d vùng · %+d pt", len(group.slots), step) + note)
			}
		})
	}()
}
