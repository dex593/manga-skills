package main

import (
	"fmt"
	"image"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type regionMatch struct {
	slot
	text string
}

func (c *chapter) findRegions(query string) []regionMatch {
	key := func(text string) string { return searchKey(strings.Join(strings.Fields(text), " ")) }
	q := key(query)
	if q == "" {
		return nil
	}
	var found []regionMatch
	for j, p := range c.Pages {
		for i, box := range p.boxes {
			text := box.text
			if p.hasLayer(-i-1) && strings.Contains(key(p.letters[i].info.Text), q) {
				text = p.letters[i].info.Text
			} else if !strings.Contains(key(text), q) {
				continue
			}
			found = append(found, regionMatch{slot{j, i}, text})
		}
		for i, e := range p.edits {
			if e.text != nil && strings.Contains(key(e.text.Text), q) {
				found = append(found, regionMatch{slot{j, -i - 1}, e.text.Text})
			}
		}
	}
	return found
}

func (v *sheet) openFind() {
	if v.activePage() == v && !v.busy.Peek() && !v.resizing && !v.selecting && !v.drawing() {
		v.findOpen.Set(true)
	}
}

func (v *sheet) revealMatch(i int) {
	v.switchTool(moveTool)
	var target image.Rectangle
	if i < 0 {
		v.stackOpen.Set(true)
		v.selectLayer(-i)
		target = v.layer(-i).pixels.Rect
	} else {
		v.stackOpen.Set(false)
		v.selectRegion(i, false, false)
		target = v.displayRect(i)
	}
	t := v.transform()
	b, r := t.box(target), v.stage.Bounds()
	if b.X < 0 || b.Y < 0 || b.X+b.W > r.W || b.Y+b.H > r.H {
		v.focusRect(target, t.k)
	}
}

func (v *sheet) findDialog(dialog ui.Element) {
	c := v.doc.Peek()
	query := ui.NewSignal("")
	results := ui.NewMemoFunc(func() []regionMatch { return c.findRegions(query.Get()) }, nil)
	selected := ui.NewSignal(0)
	pick := func(at slot) {
		if v.activePage() != v || v.busy.Peek() {
			return
		}
		v.findOpen.Set(false)
		if at.page == v.page.index {
			v.revealMatch(at.index)
			return
		}
		v.goTo(at.page)
		v.findTarget = &at
	}
	var list *ui.ListElement[regionMatch, slot]
	dialog.Label("Tìm trong chương").Style(s.Width(540), s.MaxWidth(540), s.Padding(14), s.Gap(9), s.Background(panel), s.Radius(5))
	ui.Row().Style(s.Gap(8), s.Height(26)).Children(func() {
		icon(searchIcon, 17)
		ui.Text("Tìm trong chương").Style(titleStyle)
		ui.Spacer()
		action(closeIcon, "Đóng tìm kiếm", func() { v.findOpen.Set(false) })
	})
	ui.TextInput(query).Placeholder("Nhập lời gốc hoặc bản dịch…").OnSubmit(func() {
		if matches, i := results.Peek(), selected.Peek(); i < len(matches) {
			pick(matches[i].slot)
		}
	}).OnTextKey(func(k ui.TextKey) bool {
		if k.Mods != 0 || (k.Key != ui.KeyDown && k.Key != ui.KeyUp) {
			return false
		}
		if n := len(results.Peek()); n > 0 {
			d := 1
			if k.Key == ui.KeyUp {
				d = -1
			}
			selected.Set((selected.Peek() + d + n) % n)
			list.ScrollTo(selected.Peek(), 0)
		}
		return true
	}).Label("Tìm lời gốc hoặc bản dịch").Style(s.Height(34), s.Width(s.Fill), s.FontSize(14)).AutoFocus()
	ui.Row().Style(small).Children(func() {
		ui.Text(func() string {
			if strings.TrimSpace(query.Get()) == "" {
				return "Có thể gõ tiếng Việt không dấu"
			}
			if n := len(results.Get()); n > 0 {
				return fmt.Sprintf("%d kết quả", n)
			}
			return "Không tìm thấy vùng chữ"
		}).Role(ui.RoleStatus)
		ui.Spacer()
		ui.Text("↑ ↓  Chọn     Enter  Đến vùng     Esc  Đóng")
	})
	list = ui.List(results, func(m regionMatch) slot { return m.slot }, func(m regionMatch, row ui.ListRow) {
		p := c.Pages[m.page]
		label := fmt.Sprintf("Trang %d · Chữ %d", m.page+1, -m.index)
		if m.index >= 0 {
			label = fmt.Sprintf("Trang %d · Vùng %s", m.page+1, p.boxes[m.index].id)
		}
		active := func() bool { return selected.Get() == row.Index() }
		ui.Row().Label(label).Tooltip(p.Image+"\n"+m.text).OnClick(func() { pick(m.slot) }).
			Style(s.Height(42), s.Padding(0, 10), s.Gap(12), s.Cursor(s.CursorPointer), s.Hover(s.Background(field)), s.When(active, s.Background(lightBlue))).Children(func() {
			ui.Text(label).Style(small, s.MinWidth(132), s.NoWrap(true), s.When(active, s.TextColor(blue)))
			ui.Text(strings.Join(strings.Fields(m.text), " ")).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		})
	}).RowHeight(42).KeepFocus()
	list.Label("Kết quả tìm kiếm").Style(s.Height(252), s.Background(paper), s.Radius(3))
	ui.Watch(query.Get, func(_, _ string) {
		selected.Set(0)
		list.ScrollTo(0, s.Start)
	})
}
