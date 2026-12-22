package main

import (
	"fmt"
	"image"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type layerHit struct {
	id     int
	region string
}

// Prefer the top visible paint or text. A cleaned OCR patch is usually
// transparent between glyphs, so use its region when no pixels were hit.
func (p *page) hitLayer(pos image.Point, order []int) layerHit {
	if !pos.In(image.Rect(0, 0, p.Width, p.Height)) {
		return layerHit{}
	}
	var fallback layerHit
	for i := len(order) - 1; i >= 0; i-- {
		id := order[i]
		if !p.hasLayer(id) || id < 0 && p.hideTranslations {
			continue
		}
		e := p.layer(id)
		if e.hidden || e.isSelection() || !pos.In(e.pixels.Rect) {
			continue
		}
		if e.text != nil || e.pixels.NRGBAAt(pos.X, pos.Y).A != 0 {
			return layerHit{id, p.layerRegion(id)}
		}
		if fallback.id == 0 {
			if region := p.layerRegion(id); region != "" {
				fallback = layerHit{id, region}
			}
		}
	}
	if fallback.id == 0 {
		for _, b := range p.boxes {
			if pos.In(b.rect) {
				return layerHit{region: b.id}
			}
		}
	}
	return fallback
}

// The folders are a view of the stack. No group operation reorders the page.
var layerGroups = [...]struct {
	kind, title string
	tint        s.Color
}{
	{"Type", "Bản dịch", s.Hex("#76dfc7")},
	{"Text", "Chữ tự do", s.Hex("#84bcff")},
	{"Clean", "Xóa đơn sắc", s.Hex("#f2bd72")},
	{"Gemini", "Gemini", s.Hex("#c9a1ff")},
	{"Redraw", "Xóa thoại", s.Hex("#ff9985")},
	{"Paint", "Cọ & Clone Stamp", s.Hex("#ecabff")},
	{"Brush", "Cọ", s.Hex("#fa97c4")},
	{"Clone", "Clone Stamp", s.Hex("#70d2ee")},
	{"Fill", "Tô màu", s.Hex("#b9db77")},
	{"Selection", "Vùng chọn", s.Hex("#b7c2d5")},
}

func (p *page) layerGroup(id int) int {
	if id < 0 {
		return 0
	}
	kind, _, _ := strings.Cut(p.edits[id-1].name, " ")
	if kind == "Repair" {
		kind = "Gemini"
	}
	for i := range layerGroups {
		if layerGroups[i].kind == kind {
			return i
		}
	}
	return len(layerGroups) - 1
}

type layerEntry struct {
	id, group, rank int // id 0 is a heading, rank is then its member count.
}

func (p *page) stackEntries(ids []int, flat bool, folded uint16) []layerEntry {
	var groups [len(layerGroups)][]layerEntry
	rows := make([]layerEntry, 0, len(ids)+len(groups))
	for i := len(ids) - 1; i >= 0; i-- {
		id := ids[i]
		g := p.layerGroup(id)
		item := layerEntry{id, g, i}
		if flat {
			rows = append(rows, item)
		} else {
			groups[g] = append(groups[g], item)
		}
	}
	for g, items := range groups {
		if len(items) == 0 {
			continue
		}
		rows = append(rows, layerEntry{group: g, rank: len(items)})
		if folded&(1<<g) == 0 {
			rows = append(rows, items...)
		}
	}
	return rows
}

func (v *sheet) layerList() {
	scroll := ui.NewScrollState()
	ui.DynamicOn(v.revision.Get, func(_ int) {
		ids := v.layerIDs()
		if len(ids) == 0 {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.TextColor(muted)).Children(func() { icon(layersIcon, 22); ui.Text("Chưa có layer trên trang") })
			return
		}
		rows := ui.NewMemoFunc(func() []layerEntry {
			return v.stackEntries(ids, v.flatLayers.Get(), v.foldedGroups.Get())
		}, nil)
		list := ui.List(rows, func(e layerEntry) [2]int { return [2]int{e.group, e.id} }, func(e layerEntry, _ ui.ListRow) {
			if e.id == 0 {
				v.groupHeading(e)
				return
			}
			v.stackItem(e, len(ids))
		}).RowHeight(36)
		list.Label("Thứ tự layer").Style(s.Grow(1), s.MinHeight(0))
		list.TrackScroll(scroll)
		reveal := func(id int) {
			if !v.hasLayer(id) {
				return
			}
			g := v.layerGroup(id)
			for i, entry := range rows.Peek() {
				if entry.id == id || (entry.id == 0 && entry.group == g && v.foldedGroups.Peek()&(1<<g) != 0) {
					list.ScrollTo(i, 0)
					return
				}
			}
		}
		ui.Watch(v.activeLayer.Get, func(id, _ int) { reveal(id) })
		ui.Watch(v.canvasHit.Get, func(hit, _ layerHit) { reveal(hit.id) })
	})
}

func (v *sheet) groupHeading(entry layerEntry) {
	g := entry.group
	spec := layerGroups[g]
	bit := uint16(1 << g)
	closed := func() bool { return v.foldedGroups.Get()&bit != 0 }
	hit := func() bool {
		id := v.canvasHit.Get().id
		return closed() && v.hasLayer(id) && v.layerGroup(id) == g
	}
	ui.Row().Label("Nhóm "+spec.title).Style(s.Height(36), s.Gap(7), s.Padding(0, 10), s.Background(bar), s.BorderColor(line), s.BorderWidth(0, 0, 1, 0), s.Cursor(s.CursorPointer), s.Hover(s.Background(field)), s.When(hit, s.Background(bar.Mix(spec.tint, .32)))).OnClick(func() {
		v.foldedGroups.Set(v.foldedGroups.Peek() ^ bit)
	}).Children(func() {
		ui.DynamicOn(closed, func(fold bool) {
			if fold {
				icon(nextIcon, 14)
			} else {
				icon(downIcon, 14)
			}
		})
		ui.Icon(folderIcon).Style(s.Width(17), s.Height(17), s.TextColor(spec.tint))
		ui.Text(func() string {
			if !hit() {
				return spec.title
			}
			target := v.canvasHit.Peek()
			e := v.layer(target.id)
			if e.text == nil {
				return layerLabel(e)
			}
			return strings.TrimSpace(spec.title+" "+target.region) + " · " + e.text.Text
		}).Style(titleStyle, s.TextColor(spec.tint), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.When(hit, s.TextColor(white)))
		count(entry.rank)
	})
}

func (v *sheet) stackItem(item layerEntry, total int) {
	id := item.id
	e := v.layer(id)
	tint := layerGroups[item.group].tint
	active := func() bool { return v.activeLayer.Get() == id }
	hot := func() bool { return v.canvasHit.Get().id == id }
	label := layerLabel(e)
	region := v.layerRegion(id)
	detail := fmt.Sprintf("%s\n%s · Lớp %d/%d\nBấm để chọn · Chuột phải để thao tác", label, v.layerLocation(id), item.rank+1, total)
	var source string
	if region != "" && e.text == nil {
		if i := v.regionIndex(region); i >= 0 {
			source = v.boxes[i].text
		}
	}
	v.layerRow(ui.Row(), id).Style(s.Height(36), s.Gap(4), s.Padding(0, 6, 0, 8), s.Background(panel), s.BorderWidth(0, 0, 0, 3), s.BorderColor(tint), s.Hover(s.Background(field)), s.When(active, s.Background(lightBlue)), s.When(hot, s.Background(panel.Mix(tint, .35)), s.BorderColor(tint), s.BorderWidth(1, 1, 1, 3))).Children(func() {
		if e.isSelection() {
			action(artTools[marqueeTool].icon, "Nạp "+label, func() { v.selectLayer(id) }).Style(s.Background(s.RGBA(0, 0, 0, 0)))
		} else {
			eye, verb := eyeIcon, "Ẩn "
			if e.hidden {
				eye, verb = eyeOffIcon, "Hiện "
			}
			action(eye, verb+e.name, func() { v.toggleStackLayer(id) }).Style(s.Background(s.RGBA(0, 0, 0, 0))).Disabled(v.busy)
		}
		ui.Row().Label("Chọn "+e.name).Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Height(34), s.Cursor(s.CursorPointer)).Tooltip(detail).OnClick(func() { v.selectLayer(id) }).Children(func() {
			if region != "" {
				ui.Text(region).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(tint), s.Background(paper), s.Padding(2, 5), s.Radius(3), s.NoWrap(true))
			}
			fg := ink
			if e.hidden {
				fg = muted
			}
			ui.Text(func() string {
				if source != "" && !v.flatLayers.Get() {
					return source
				}
				return label
			}).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.TextColor(fg), s.When(active, s.TextColor(white)), s.When(hot, s.TextColor(white), s.FontWeight(s.Semibold)))
		})
		ui.Show(func() bool { return active() || v.flatLayers.Get() }, func() {
			compact := s.Of(s.Width(23), s.Height(25), s.Padding(3), s.Background(s.RGBA(0, 0, 0, 0)))
			if e.text != nil {
				action(pencilIcon, "Sửa "+e.name, func() { v.activeLayer.Set(id); v.editSelectedText() }).Style(compact).Disabled(v.busy)
			}
			action(upIcon, "Đưa lên "+e.name, func() { v.moveLayer(id, 1) }).Style(compact).Disabled(func() bool { return v.busy.Get() || item.rank == total-1 })
			action(downIcon, "Đưa xuống "+e.name, func() { v.moveLayer(id, -1) }).Style(compact).Disabled(func() bool { return v.busy.Get() || item.rank == 0 })
		})
	})
}
