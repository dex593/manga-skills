package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type outputKind string

const (
	outputProject outputKind = "dự án"
	outputPSD     outputKind = "PSD"
	outputPNG     outputKind = "PNG"
)

func (c *chapter) baseName() string {
	if c.folder {
		return c.Chapter
	}
	path := c.documentPath()
	return strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), "_regions")
}

func (c *chapter) outputName(p *page, kind outputKind) string {
	name := p.Page
	if !c.folder && !isImageFile(c.documentPath()) {
		name = c.baseName() + "_" + name
	}
	suffix := "_clean."
	if len(p.letters) > 0 || slices.ContainsFunc(p.edits, func(e patch) bool { return e.text != nil }) {
		suffix = "_typeset."
	}
	return name + suffix + strings.ToLower(string(kind))
}

func (v *sheet) saveProject() {
	if v.busy.Peek() || v.resizing || v.drawing() {
		return
	}
	c := v.doc.Peek()
	if c.project == "" {
		v.saveProjectAs()
		return
	}
	info, err := os.Stat(c.project)
	if errors.Is(err, os.ErrNotExist) {
		v.saveProjectAs()
		return
	}
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if info.ModTime().UnixNano() != c.projectModified {
		v.problem.Set("Dự án đã thay đổi bên ngoài. Dùng Ctrl+Shift+S để lưu thành tệp khác hoặc F5 để tải lại.")
		return
	}
	v.startOutput(c.project, outputProject)
}

func (v *sheet) saveProjectAs() {
	if v.busy.Peek() || v.resizing || v.drawing() {
		return
	}
	c := v.doc.Peek()
	path := c.project
	if path == "" {
		path = filepath.Join(filepath.Dir(c.file), c.baseName()+".afang")
	}
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: v.win, Title: "Lưu thành dự án .afang", DefaultPath: path, Filters: []mygo.FileFilter{{Name: "Dự án Afang", Extensions: []string{"afang"}}}})
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if path == "" {
		return
	}
	if !strings.EqualFold(filepath.Ext(path), ".afang") {
		path += ".afang"
		if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
			v.problem.Set("Chọn trực tiếp tệp .afang cần thay thế hoặc dùng tên khác.")
			return
		}
	}
	v.startOutput(path, outputProject)
}

func (v *sheet) saveAllPSD() { v.saveAll(outputPSD) }
func (v *sheet) saveAllPNG() { v.saveAll(outputPNG) }

func (v *sheet) saveAll(kind outputKind) {
	if v.busy.Peek() || v.resizing || v.drawing() {
		return
	}
	dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: v.win, Directory: true, Title: fmt.Sprintf("Chọn thư mục lưu %s hàng loạt", kind), DefaultPath: filepath.Dir(v.doc.Peek().documentPath())})
	if err != nil {
		v.problem.Set(err.Error())
		return
	}
	if len(dirs) > 0 {
		v.startOutput(dirs[0], kind)
	}
}

func (v *sheet) startOutput(path string, kind outputKind) {
	project := kind == outputProject
	c := v.doc.Peek()
	if v.busy.Peek() || v.resizing || v.drawing() || v.current.Peek() != v {
		return
	}
	if v.recoveryRoot != "" {
		if rel, err := filepath.Rel(v.recoveryRoot, path); err == nil && filepath.IsLocal(rel) {
			v.problem.Set("Chọn nơi lưu bên ngoài thư mục khôi phục tạm.")
			return
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	v.cancel = cancel
	v.outputLabel = "Lưu " + string(kind)
	v.problem.Set("")
	v.busy.Set(true)
	v.batchPage.Set(1)
	host := ui.Current()
	progress := func(n int) {
		host.Post(func() {
			if ctx.Err() == nil {
				v.batchPage.Set(n)
			}
		})
	}
	state := v.snapshot()
	frozen := *c
	frozen.Pages = copyPages(c)
	for _, p := range frozen.Pages {
		p.edits = slices.Clone(p.edits)
	}
	go func() {
		saved := make([]bool, len(frozen.Pages))
		var err error
		var opened *chapter
		var modified int64
		if project {
			err = frozen.writeProject(ctx, path, state, progress)
			if err == nil && frozen.project == "" {
				// Switch away from external JSON as soon as the first project is saved.
				opened, err = v.openProject(path)
				if err != nil {
					err = fmt.Errorf("đã ghi %s nhưng không chuyển được sang bản mới: %w", path, err)
				}
			} else if err == nil {
				var info os.FileInfo
				info, err = os.Stat(path)
				if err == nil {
					modified = info.ModTime().UnixNano()
				}
			}
		} else {
			err = frozen.exportPages(ctx, path, kind, saved, progress)
		}
		host.Post(func() {
			v.endBatch()
			if opened != nil {
				// The first Save As switches to the embedded sources within the same editing session.
				for i, p := range opened.Pages {
					p.layerHistory = frozen.Pages[i].layerHistory
				}
				v.replaceDocument(opened, 0)
				host.Toast("Đã lưu " + path)
				return
			}
			count := 0
			for i, ok := range saved {
				if ok || (project && err == nil) {
					c.Pages[i].markExported(kind)
					count++
				}
			}
			if project && err == nil {
				c.project, c.projectModified = path, modified
				c.projectDirty = false
			}
			v.revision.Set(v.revision.Peek() + 1)
			switch {
			case errors.Is(err, context.Canceled):
				if project {
					host.Toast("Đã hủy lưu dự án")
				} else {
					host.Toast(fmt.Sprintf("Đã hủy · Giữ %d %s đã lưu", count, kind))
				}
			case err != nil:
				if project {
					v.problem.Set("Lỗi dự án. " + err.Error())
				} else {
					v.problem.Set(fmt.Sprintf("Đã lưu %d/%d %s. %v", count, len(saved), kind, err))
				}
			case project:
				host.Toast("Đã lưu " + path)
			default:
				host.Toast(fmt.Sprintf("Đã lưu %d %s vào %s", count, kind, path))
			}
		})
	}()
}

func (c *chapter) exportPages(ctx context.Context, dir string, kind outputKind, saved []bool, progress func(int)) error {
	var firstErr error
	for i, p := range c.Pages {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		progress(i + 1)
		err := p.exportPage(ctx, c.dir, dir, c.outputName(p, kind), kind)
		saved[i] = err == nil
		if err != nil && firstErr == nil {
			firstErr = fmt.Errorf("%s: %w", p.Image, err)
		}
	}
	return firstErr
}

func (p *page) exportPage(ctx context.Context, source, dir, name string, kind outputKind) error {
	if !filepath.IsLocal(name) || filepath.Base(name) != name {
		return errors.New("tên tệp xuất không hợp lệ")
	}
	img, err := p.decode(source)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	ext := filepath.Ext(name)
	for n := 1; ; n++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		file := name
		if n > 1 {
			file = fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), n, ext)
		}
		dst := filepath.Join(dir, file)
		if _, statErr := os.Lstat(dst); statErr == nil {
			continue
		}
		err = writeOutput(dst, false, func(f *os.File) error {
			if kind == outputPNG {
				flat := image.NewNRGBA(image.Rect(0, 0, p.Width, p.Height))
				p.render(flat, img, flat.Rect, 0, true)
				if encodeErr := png.Encode(f, flat); encodeErr != nil {
					return fmt.Errorf("mã hóa PNG: %w", encodeErr)
				}
			} else {
				data, encodeErr := encodePSD(img, p.psdLayers())
				if encodeErr != nil {
					return encodeErr
				}
				if _, writeErr := f.Write(data); writeErr != nil {
					return writeErr
				}
			}
			return ctx.Err()
		})
		if !errors.Is(err, os.ErrExist) {
			return err
		}
	}
}
