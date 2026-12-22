package main

import (
	"context"
	"fmt"
	"image"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func emphasisButton(name string, value *ui.Signal[int], batch bool, base func() bool) {
	enabled := func() bool { return value.Get() > 0 || (!batch && value.Get() == 0 && base()) }
	hint := name
	if batch {
		hint = "Bấm để đổi lần lượt giữa giữ nguyên, bật và tắt cho tất cả vùng"
	}
	ui.Button("").Label(name).Tooltip(hint).Style(control, s.Height(31), s.Padding(5, 10), s.FontSize(13), s.Background(paper), s.When(enabled, s.Background(lightBlue), s.TextColor(blue), s.FontWeight(s.Semibold)), s.When(func() bool { return batch && value.Get() < 0 }, s.TextColor(orange))).OnClick(func() {
		switch {
		case batch && value.Peek() < 0:
			value.Set(0)
		case enabled():
			value.Set(-1)
		default:
			value.Set(1)
		}
	}).Children(func() {
		ui.Text(func() string {
			if batch {
				return name + " · " + map[int]string{0: "Giữ", 1: "Bật", -1: "Tắt"}[value.Get()]
			}
			if enabled() {
				return "✓ " + name
			}
			return name
		})
	})
}

// Keep reading order and include partners automatically adjusted by the 2 pt rule.
func galleryRows(pages []*page, r *captionPreview, cols int) [][]slot {
	selected := r.group.slots
	if r.changes != nil && len(r.changes) > len(selected) {
		selected = nil
		for j, p := range pages {
			for i := range p.letters {
				at := slot{j, i}
				if r.changes[at] != nil {
					selected = append(selected, at)
				}
			}
		}
	}
	var rows [][]slot
	for len(selected) > 0 {
		n := min(cols, len(selected))
		for selected[n-1].page != selected[0].page {
			n--
		}
		rows = append(rows, selected[:n])
		selected = selected[n:]
	}
	return rows
}

// Only visible rows allocate proof bitmaps. Read other pages on demand when
// showing backgrounds, without changing the main viewer's page or camera.
func (v *sheet) batchGallery(pages []*page, result *captionPreview, onImage, large bool) {
	height, cols := float32(134), 4
	if large {
		height = 214
		if max(len(result.group.slots), len(result.changes)) <= 4 {
			cols = 2
		}
	}
	rows := galleryRows(pages, result, cols)
	if large && len(rows) == 1 {
		height = 420
	}
	dir := v.doc.Peek().dir
	ui.List(rows, func(row []slot) slot { return row[0] }, func(row []slot, _ ui.ListRow) {
		p := pages[row[0].page]
		show := func(src *image.NRGBA) {
			ui.Row().Style(s.Height(s.Px(height-5)), s.Align(s.Stretch), s.Gap(6), s.Padding(0, 6, 0, 0)).Children(func() {
				for _, at := range row {
					layer := result.changes[at]
					if layer == nil {
						layer = &p.letters[at.index]
					}
					t := &layer.info
					label := fmt.Sprintf("%s · #%s", p.Page, p.boxes[at.index].id)
					if len(result.changes) > len(result.group.slots) && !slices.Contains(result.group.slots, at) {
						label += " · đôi"
					}
					hint := fmt.Sprintf("%s\n%s\n%s · %g pt · Giãn dòng %d px", label, strings.Join(t.Lines, "\n"), t.Preset.Font, t.SizePT, t.Leading)
					ui.Column().Label("Xem vùng "+t.ID).Tooltip(hint).Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
						captionProof(layer, src, onImage, true)
						ui.Textf("%s · %g pt", label, t.SizePT).Style(s.FontSize(11), s.SingleLine(true), s.TextAlign(s.Center), s.TextColor(muted))
					})
				}
			})
		}
		if !onImage || p.index == v.page.index {
			show(v.pic.img)
			return
		}
		data := ui.NewAsync(func() *page { return p }, func(ctx context.Context, page *page) (*image.NRGBA, error) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case thumbSlot <- struct{}{}:
			}
			defer func() { <-thumbSlot }()
			img, err := page.decode(dir)
			if err != nil {
				return nil, err
			}
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return page.composite(img), nil
		})
		ui.Errored(func(err error, _ func()) { ui.Text(err.Error()).Style(small, s.TextColor(orange)) }, func() {
			ui.Loading(func() { ui.Text("Đang mở " + p.Image + "…").Style(small) }, func() { ui.DynamicOn(data.Get, show) })
		})
	}).RowHeight(height).Overscan(0).Label("Xem trước hàng loạt").Style(s.Grow(1), s.MinHeight(0))
}
