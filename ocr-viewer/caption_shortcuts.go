package main

import (
	"context"
	"fmt"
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
	if add && len(v.letters) > 0 {
		if v.anchor != 0 && v.anchor != i+1 {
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
		if overlap(area, t.box(v.displayRect(i))) {
			v.marked[i].Set(true)
			if first < 0 {
				first = i
			}
		}
	}
	if first >= 0 {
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

func (v *sheet) stepSize(step int) {
	if len(v.letters) == 0 || v.editSlot.Peek() != 0 || v.resizing || v.selecting || v.batchPage.Peek() != 0 {
		return
	}
	if v.hideTranslations {
		ui.Current().Toast("Bật lại bản dịch để chỉnh cỡ chữ")
		return
	}
	group := &captionGroup{}
	for i, mark := range v.marked {
		if mark.Peek() {
			group.slots = append(group.slots, slot{v.page.index, i})
		}
	}
	if len(group.slots) == 0 {
		group.slots = []slot{{v.page.index, v.selected.Peek()}}
	}
	if v.busy.Peek() {
		if v.sizeGroup != nil && slices.Equal(v.sizeGroup.slots, group.slots) {
			v.pendingPT += step
		}
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	v.cancel, v.sizeGroup = cancel, group
	v.busy.Set(true)
	v.problem.Set("")
	v.resizeLetters(ctx, group, step)
}

// Resolve fonts on demand, including the first shortcut before opening F2.
// Repeated keys accumulate for the same selection while its preview is fitting.
func (v *sheet) resizeLetters(ctx context.Context, group *captionGroup, step int) {
	host, c := ui.Current(), v.doc.Peek()
	lib, pages := v.fonts.Peek(), copyPages(c)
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
			changes, err = refit(ctx, lib, pages, group.slots[0], editRequest{group: group, setSize: true, stepPT: step})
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
			if err == nil {
				err = c.saveCaptions(changes)
			}
			if err == nil {
				v.refreshPixels()
				if next != 0 {
					v.resizeLetters(ctx, group, next)
					return
				}
			}
			v.cancel()
			v.cancel, v.sizeGroup = nil, nil
			v.busy.Set(false)
			if err != nil {
				v.problem.Set("Không đổi cỡ chữ: " + err.Error())
				return
			}
			note := ""
			for _, layer := range changes {
				if layer.info.Outset > 0 {
					note = " · Đã nới khoang, kiểm tra viền bóng"
					break
				}
			}
			if len(group.slots) == 1 {
				t := changes[group.slots[0]].info
				host.Toast(fmt.Sprintf("Vùng %s · %g pt", v.boxes[group.slots[0].index].id, t.SizePT) + note)
			} else {
				host.Toast(fmt.Sprintf("Đã căn lại %d vùng · %+d pt", len(group.slots), step) + note)
			}
		})
	}()
}
