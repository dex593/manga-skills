package main

import (
	"context"
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const batchLabel = "Xóa đơn sắc cả danh sách"

func (a *app) batchControls(c *chapter) {
	ui.DynamicOn(func() bool { return a.batchPage.Get() > 0 }, func(active bool) {
		if !active {
			if c.total > 0 {
				ui.Button(batchLabel).Label(batchLabel).Tooltip("Xóa chữ trên nền trơn của tất cả ảnh, không gửi Gemini").DimDisabled(false).
					Style(secondary, s.Width(s.Fill), s.Height(30), s.FontSize(12), s.Padding(4), s.Margin(4, 0, 0, 0)).
					Disabled(a.pageUnavailable).
					OnClick(a.pageAction(func(v *sheet) { v.removeList(c) }))
			}
			export := func(label, tip string, save func(*sheet)) {
				ui.Button(label).Label(label).Tooltip(tip).
					Style(secondary, s.Width(s.Fill), s.Height(29), s.FontSize(12), s.Padding(4)).
					Disabled(a.pageUnavailable).OnClick(a.pageAction(save))
			}
			export("Lưu PSD hàng loạt", "Xuất mỗi trang thành một tệp PSD · Ctrl+Alt+S", (*sheet).saveAllPSD)
			export("Xuất PNG hàng loạt", "Ghép các layer đang hiện, giữ kích thước ảnh gốc", (*sheet).saveAllPNG)
			return
		}
		v := a.current.Peek()
		label, stop := "Đang xóa", "Hủy xóa danh sách"
		if v.outputLabel != "" {
			label, stop = v.outputLabel, "Hủy lưu"
		}
		ui.Row().Style(s.Height(36), s.Gap(4)).Children(func() {
			ui.Text(func() string {
				return fmt.Sprintf("%s %d/%d", label, a.batchPage.Get(), len(c.Pages))
			}).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(blue))
			ui.Spacer()
			ui.Button("Hủy").Label(stop).Style(control, s.Background(paper)).OnClick(func() {
				if v.outputLabel != "" {
					v.cancel()
					return
				}
				v.endBatch()
				ui.Current().Toast("Đã hủy · Giữ nguyên tất cả ảnh")
			})
		})
	})
}

func (v *sheet) endBatch() {
	v.cancel()
	v.cancel = nil
	v.outputLabel = ""
	v.batchPage.Set(0)
	v.busy.Set(false)
}

func (v *sheet) removeList(c *chapter) {
	if v == nil || v.busy.Peek() || v.resizing || v.drawing() || v.doc.Peek() != c {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	v.cancel = cancel
	v.problem.Set("")
	v.busy.Set(true)
	v.batchPage.Set(1)
	host := ui.Current()

	// A canceled worker may still be decoding when editing resumes.
	pages := make([]page, len(c.Pages))
	for i, p := range c.Pages {
		pages[i] = *p
		pages[i].boxes = slices.Clone(p.boxes)
		pages[i].edits = slices.Clone(p.edits)
	}
	go func() {
		changes := make([][]patch, len(pages))
		var failed int
		var firstErr error
		for i := range pages {
			if ctx.Err() != nil {
				return
			}
			host.Post(func() {
				if ctx.Err() == nil {
					v.batchPage.Set(i + 1)
				}
			})
			p := &pages[i]
			if len(p.boxes) == 0 {
				continue
			}
			img, err := p.decode(c.dir)
			if err == nil && ctx.Err() == nil {
				work := sheet{page: p, pic: &picture{img: p.composite(img)}, classes: make(map[int]regionClass)}
				changes[i], err = work.plainChanges(ctx)
			}
			if err != nil {
				failed++
				if firstErr == nil {
					firstErr = err
				}
			}
		}
		// Commit only once on the UI thread. Cancel leaves every page intact.
		host.Post(func() {
			if ctx.Err() != nil {
				return
			}
			total, count := 0, 0
			for i, layers := range changes {
				if len(layers) == 0 {
					continue
				}
				total += len(layers)
				count++
				c.Pages[i].addLayers(layers)
			}
			if current := changes[v.page.index]; len(current) > 0 {
				v.repaintArt(v.pic.img.Rect)
			} else if total > 0 {
				c.projectDirty = c.project != ""
				v.revision.Set(v.revision.Peek() + 1)
			}
			v.endBatch()
			if firstErr != nil {
				v.problem.Set(fmt.Sprintf("%d ảnh gặp lỗi. %v", failed, firstErr))
			}
			if total == 0 {
				host.Toast("Không có vùng nền trơn mới để xóa.")
				return
			}
			host.Toast(fmt.Sprintf("Đã xóa %d vùng trên %d/%d ảnh · Ctrl+Z theo trang", total, count, len(pages)))
		})
	}()
}
