package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

type folderRequest struct{ dir, focus string }

type folderResult struct {
	request        *folderRequest
	doc            *chapter
	index, skipped int
	err            error
}

func scanFolder(ctx context.Context, req *folderRequest) *folderResult {
	result := &folderResult{request: req}
	files, err := os.ReadDir(req.dir)
	if err != nil {
		result.err = fmt.Errorf("không đọc được thư mục ảnh: %w", err)
		return result
	}
	sorter := collate.New(language.Und, collate.Numeric, collate.IgnoreCase)
	slices.SortStableFunc(files, func(a, b os.DirEntry) int {
		return sorter.CompareString(a.Name(), b.Name())
	})
	c := &chapter{Version: 1, Chapter: filepath.Base(req.dir), Coordinates: "original_px_xyxy_half_open", Units: []ocrUnit{}, file: req.dir, dir: req.dir, folder: true}
	for _, file := range files {
		if ctx.Err() != nil {
			result.err = ctx.Err()
			return result
		}
		if !file.Type().IsRegular() || !isImageFile(file.Name()) {
			continue
		}
		p, readErr := readImagePage(req.dir, file.Name())
		if readErr != nil {
			result.skipped++
			if result.err == nil {
				result.err = readErr
			}
			continue
		}
		p.index = len(c.Pages)
		if p.Image == req.focus {
			result.index = p.index
		}
		c.Pages = append(c.Pages, p)
	}
	if len(c.Pages) == 0 {
		if result.err == nil {
			result.err = errors.New("thư mục không có ảnh PNG, JPEG, WebP, BMP, TIFF hoặc PSD")
		}
		return result
	}
	result.doc = c
	return result
}

func (a *app) openFolder() {
	var initial string
	if c := a.doc.Peek(); c != nil {
		initial = c.dir
		if c.project != "" {
			initial = filepath.Dir(c.project)
		}
	}
	if dir := a.pick(true, initial); dir != "" {
		a.loadFolder(dir, "")
	}
}

func (a *app) loadFolder(dir, focus string) {
	a.problem.Set("")
	a.opening.Set(&folderRequest{dir: dir, focus: focus})
}

func (a *app) folderLoader() {
	scan := ui.NewAsync(a.opening.Get, func(ctx context.Context, req *folderRequest) (*folderResult, error) {
		if req == nil {
			return nil, nil
		}
		return scanFolder(ctx, req), nil
	})
	ui.Watch(scan.Get, func(result, _ *folderResult) {
		if result == nil || result.request != a.opening.Peek() {
			return
		}
		a.opening.Set(nil)
		if result.doc == nil {
			a.problem.Set(result.err.Error())
			return
		}
		if !a.canLeave() {
			return
		}
		a.replaceDocument(result.doc, result.index)
		if result.skipped != 0 {
			a.problem.Set(fmt.Sprintf("Đã mở %d ảnh, bỏ qua %d tệp lỗi. %v", len(result.doc.Pages), result.skipped, result.err))
		}
	})
	ui.DynamicOn(a.opening.Get, func(req *folderRequest) {
		if req == nil {
			return
		}
		ui.Row().Style(rail, style.Padding(0, 12)).Children(func() {
			icon(folderIcon, 16)
			ui.Text("Đang đọc thư mục · "+req.dir).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true))
			ui.Button("Hủy").Label("Hủy mở thư mục").Style(secondary).OnClick(func() { a.opening.Set(nil) })
		})
	})
}
