package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (v *sheet) classify(i int) (regionClass, error) {
	if cached, ok := v.classes[i]; ok {
		return cached, nil
	}
	if i < 0 || i >= len(v.boxes) {
		return regionClass{}, fmt.Errorf("vùng %d không tồn tại", i+1)
	}
	b := v.boxes[i]
	// Re-detecting a half-cleaned box can turn the remaining artwork into text.
	var plain *patch
	var gemini bool
	for j := range v.edits {
		change := &v.edits[j]
		if change.hidden || change.pixels.Rect != b.rect {
			continue
		}
		switch change.name {
		case "Clean " + b.id:
			plain = change
		case "Gemini " + b.id:
			gemini = true
		}
	}
	if plain != nil {
		residual := regionClass{Kind: regionBlank}
		if !gemini && plain.remaining != nil {
			residual.Kind, residual.art = regionComplex, plain.remaining
		}
		v.classes[i] = residual
		return residual, nil
	}
	classified, err := classifyRegion(v.pic.img, b.rect, v.boxes...)
	if err != nil {
		return regionClass{}, err
	}
	v.classes[i] = classified
	return classified, nil
}

func (v *sheet) refreshPixels() {
	v.refreshArea(v.pic.img.Rect)
}

func (v *sheet) refreshArea(area image.Rectangle) {
	if c := v.doc.Peek(); c != nil && c.project != "" {
		c.projectDirty = true
	}
	clear(v.classes)
	v.pic.repaint(v.page, area)
	v.revision.Set(v.revision.Peek() + 1)
	v.stage.Repaint()
}

func (v *sheet) applyChange(change patch) {
	v.applyChanges([]patch{change})
	ui.Current().Toast("Đã xóa chữ · Ctrl+Z để hoàn tác · Lưu PSD để giữ ảnh")
}

func (p *page) addLayers(changes []patch) {
	p.undoSteps = append(p.undoSteps, len(p.edits))
	p.edits = append(p.edits, changes...)
	p.syncOrder()
	p.unsaved = true
}

func (v *sheet) applyChanges(changes []patch) {
	v.addLayers(changes)
	var area image.Rectangle
	art := false
	for _, change := range changes {
		area = area.Union(change.pixels.Rect)
		art = art || change.text == nil
	}
	if art {
		v.repaintArt(area)
	} else {
		v.refreshArea(area)
	}
}

func (v *sheet) repaintArt(area image.Rectangle) {
	if dst, ok := v.pic.img.SubImage(area).(draw.Image); ok {
		v.render(dst, v.pic.original, area, 0, false)
	}
	v.refreshArea(area)
}

func (v *sheet) redrawLayers(edit func()) {
	if v.busy.Peek() || v.resizing || v.drawing() {
		return
	}
	edit()
	v.unsaved = len(v.edits) > 0 || len(v.order) > 0
	v.pic.img = v.composite(v.pic.original)
	v.refreshPixels()
}

func (v *sheet) undo() {
	if v.polygonOpen() {
		v.popCorner()
		return
	}
	if !v.canUndo() {
		return
	}
	v.redrawLayers(func() {
		v.hoverLayer, v.layerPreview = 0, nil
		v.activeLayer.Set(0)
		if n := len(v.layerHistory); n > 0 && v.layerHistory[n-1].after == len(v.edits) {
			prev := v.layerHistory[n-1]
			v.layerHistory[n-1] = layerUndo{}
			v.layerHistory = v.layerHistory[:n-1]
			switch {
			case prev.removed != 0:
				v.restoreDeleted(prev)
			case !prev.bounds.Empty():
				e := &v.edits[prev.edit-1]
				e.pixels = copyPixels(e.pixels, prev.bounds)
				r := prev.before.pixels.Rect
				draw.Draw(e.pixels, r, prev.before.pixels, r.Min, draw.Src)
				e.blob = ""
				v.activeLayer.Set(prev.edit)
			case prev.edit > 0:
				if mask := v.edits[prev.edit-1].remaining; mask != nil && mask == v.mask.Peek() {
					v.setMask(prev.before.remaining)
				}
				v.edits[prev.edit-1] = prev.before
				v.activeLayer.Set(prev.edit)
			default:
				v.order = prev.order
				v.activeLayer.Set(prev.moved)
			}
			return
		}
		last := len(v.undoSteps) - 1
		start := v.undoSteps[last]
		clear(v.edits[start:])
		v.edits = v.edits[:start]
		v.undoSteps = v.undoSteps[:last]
		v.syncOrder()
	})
}

func (v *sheet) toggleLayer(index int) {
	v.redrawLayers(func() {
		v.edits[index].hidden = !v.edits[index].hidden
	})
}

func (class regionClass) plainLayer(b region) patch {
	return patch{name: "Clean " + b.id, pixels: class.paint, remaining: class.art}
}

func (v *sheet) removeSelected() {
	start := time.Now()
	i := v.selected.Peek()
	class, err := v.classify(i)
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if class.paint == nil {
		v.problem.Set("Vùng chưa đủ điều kiện xóa nền trơn. Ảnh vẫn được giữ nguyên.")
		return
	}
	v.applyChanges([]patch{class.plainLayer(v.boxes[i])})
	ui.Current().Toast(fmt.Sprintf("Đã xóa vùng %s trong %d ms · Ctrl+Z để hoàn tác", v.boxes[i].id, time.Since(start).Milliseconds()))
}

// Evaluate all boxes before painting. A hidden layer is an explicit user choice.
func (v *sheet) plainChanges(ctx context.Context) ([]patch, error) {
	var changes []patch
	var firstErr error
	hidden := make(map[string]bool)
	for _, change := range v.edits {
		if change.hidden {
			hidden[change.name] = true
		}
	}
	for i, b := range v.boxes {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if hidden["Clean "+b.id] || hidden["Gemini "+b.id] {
			continue
		}
		class, err := v.classify(i)
		if err != nil && firstErr == nil {
			firstErr = fmt.Errorf("%s, vùng %s: %w", v.Image, b.id, err)
		}
		if class.paint != nil {
			changes = append(changes, class.plainLayer(b))
		}
	}
	return changes, firstErr
}

func (v *sheet) removePage() {
	start := time.Now()
	if v.busy.Peek() {
		return
	}
	changes, err := v.plainChanges(context.Background())
	if err != nil {
		v.problem.Set(err.Error())
	}
	if len(changes) == 0 {
		ui.Current().Toast("Không có chữ trên nền trơn để xóa.")
		return
	}
	v.applyChanges(changes)
	ui.Current().Toast(fmt.Sprintf("Đã xóa %d vùng trong %d ms · Bỏ qua %d · Ctrl+Z để hoàn tác", len(changes), time.Since(start).Milliseconds(), len(v.boxes)-len(changes)))
}

func (v *sheet) cleanupSelection() (*cleanup, error) {
	i := v.selected.Peek()
	class, err := v.classify(i)
	if err != nil {
		return nil, err
	}
	return prepareCleanup(v.pic.img, v.boxes[i], class)
}

func (v *sheet) importResult() {
	job, err := v.cleanupSelection()
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: v.win, Title: "Nhập ảnh Gemini đã xóa chữ cho vùng " + job.id, Filters: []mygo.FileFilter{{Name: "Ảnh kết quả", Extensions: []string{"png", "jpg", "jpeg", "webp"}}}})
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if len(paths) == 0 {
		return
	}
	f, err := os.OpenInRoot(filepath.Dir(paths[0]), filepath.Base(paths[0]))
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	data, readErr := io.ReadAll(io.LimitReader(f, 32<<20+1))
	if err = errors.Join(readErr, f.Close()); err != nil {
		v.problem.Set(err.Error())
		return
	}
	if len(data) > 32<<20 {
		v.problem.Set("Ảnh kết quả vượt 32 MiB")
		return
	}
	change, err := job.result(data)
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	v.applyChange(change)
}

func (v *sheet) geminiSelected() { v.sendGemini(false) }
func (v *sheet) geminiPage()     { v.sendGemini(true) }

func (v *sheet) sendGemini(pageMode bool) {
	if v.busy.Peek() {
		return
	}
	job, err := v.webJob(pageMode)
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	v.runGemini(job, false)
}

func (v *sheet) runGemini(job *webJob, manual bool) {
	start := time.Now()
	v.problem.Set("")
	if job == nil {
		ui.Current().Toast("Không còn vùng phức tạp cần gửi.")
		return
	}
	v.progress.Set(webProgress{started: start, now: time.Now(), status: fmt.Sprintf("Đang ghép %d vùng…", len(job.parts))})
	v.busy.Set(true)
	host := ui.Current()
	ctx, cancel := context.WithCancel(context.Background())
	v.cancel = cancel
	send := v.webSender(v.web, v.trackWeb(ctx))
	go func() {
		changes, genErr := job.clearWeb(ctx, send)
		if ctx.Err() != nil {
			return
		}
		host.Post(func() {
			if ctx.Err() != nil {
				return
			}
			if genErr != nil {
				v.finishWeb("Xóa chữ chưa thành công")
				v.problem.Set(genErr.Error())
				return
			}
			if manual {
				v.addManual("Repair", changes[0].pixels, nil)
			} else {
				v.applyChanges(changes)
			}
			v.finishWeb("")
			host.Toast(fmt.Sprintf("Đã ghép lại %d vùng · Ctrl+Z để hoàn tác · Lưu PSD để giữ ảnh", len(changes)))
		})
	}()
}

func (v *sheet) stopGemini() {
	v.finishWeb("Đã hủy")
}

func (v *sheet) finishWeb(message string) {
	if v.cancel != nil {
		v.cancel()
		v.cancel = nil
	}
	info := v.progress.Peek()
	info.status = message
	info.now = time.Now()
	info.done = true
	if message == "" {
		info = webProgress{}
	}
	v.lastWeb = info
	v.progress.Set(info)
	v.busy.Set(false)
}

func (v *sheet) savePSD() {
	if v.busy.Peek() || v.resizing || v.drawing() {
		return
	}
	c := v.doc.Peek()
	base := c.outputName(v.page, outputPSD)
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: v.win, Title: "Lưu ảnh hiện tại dạng PSD", DefaultPath: filepath.Join(filepath.Dir(c.documentPath()), base), Filters: []mygo.FileFilter{{Name: "Photoshop PSD", Extensions: []string{"psd"}}}})
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if path == "" {
		return
	}
	if !strings.EqualFold(filepath.Ext(path), ".psd") {
		path += ".psd"
	}
	if dst, statErr := os.Stat(path); statErr == nil {
		for _, p := range c.Pages {
			if src, srcErr := os.Stat(filepath.Join(c.dir, p.Image)); srcErr == nil && os.SameFile(src, dst) {
				v.problem.Set("Chọn tên khác để giữ nguyên ảnh gốc.")
				return
			}
		}
	}
	original, err := v.decode(c.dir)
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if err = writePSD(path, original, v.psdLayers()...); err != nil {
		v.problem.Set("Không lưu được PSD: " + err.Error())
		return
	}
	v.markExported(outputPSD)
	v.revision.Set(v.revision.Peek() + 1)
	ui.Current().Toast("Đã lưu " + path)
}
