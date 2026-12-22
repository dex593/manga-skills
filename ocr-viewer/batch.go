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
			ui.Button(batchLabel).Label(batchLabel).Tooltip("Xóa chữ trên nền trơn của tất cả ảnh, không gửi Gemini").DimDisabled(false).
				Style(solid, s.Width(s.Fill), s.Height(36), s.FontSize(13), s.Padding(6)).
				Disabled(func() bool { v := a.current.Get(); return v == nil || v.busy.Get() }).
				OnClick(func() { a.current.Peek().removeList(c) })
			return
		}
		ui.Row().Style(s.Height(36), s.Gap(4)).Children(func() {
			ui.Text(func() string {
				return fmt.Sprintf("Đang xóa %d/%d", a.batchPage.Get(), len(c.Pages))
			}).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(blue))
			ui.Spacer()
			ui.Button("Hủy").Label("Hủy xóa danh sách").Style(control, s.Background(paper)).OnClick(func() {
				a.current.Peek().endBatch()
				ui.Current().Toast("Đã hủy · Giữ nguyên tất cả ảnh")
			})
		})
	})
}

func (v *sheet) endBatch() {
	v.cancel()
	v.cancel = nil
	v.batchPage.Set(0)
	v.busy.Set(false)
}

func (v *sheet) removeList(c *chapter) {
	if v == nil || v.busy.Peek() || v.resizing || v.doc.Peek() != c {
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
				for _, layer := range current {
					layer.apply(v.pic.img)
				}
				v.refreshPixels()
			} else if total > 0 {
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
