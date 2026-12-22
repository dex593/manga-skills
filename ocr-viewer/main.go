// Command ocr-viewer displays annotated comic pages with the native MyGo UI.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type app struct {
	win                   *mygo.Window
	recoveryRoot          string
	doc                   *ui.Signal[*chapter]
	opening               *ui.Signal[*folderRequest]
	index                 *ui.Signal[int] // Requested page. current stays visible until decoding finishes.
	pageSlot              chan struct{}
	frames, numbers       *ui.Signal[bool]
	showPages, showLayers *ui.Signal[bool]
	flatLayers            *ui.Signal[bool]
	foldedGroups          *ui.Signal[uint16]
	findTarget            *slot
	tool                  *ui.Signal[artTool]
	inlineText            *ui.Signal[bool]
	diameter, wandLimit   *ui.Signal[float64]
	brushColor            *ui.Signal[s.Color]
	problem               *ui.Signal[string]
	list                  *ui.ListElement[*page, int]
	current               *ui.Signal[*sheet]
	batchPage             *ui.Signal[int]
	web                   webSettings
	webLock               sync.Mutex
	chrome                activeChrome
	book                  *ui.Signal[*presetBook]
	fonts                 *ui.Signal[*fontLibrary]
}

func newApp() *app {
	return &app{
		tool: ui.NewSignal(moveTool), inlineText: ui.NewSignal(true), diameter: ui.NewSignal(24.), wandLimit: ui.NewSignal(24.), brushColor: ui.NewSignal(white),
		web: loadWebSettings(), problem: ui.NewSignal(""),
		doc: ui.NewSignal[*chapter](nil), index: ui.NewSignal(0), pageSlot: make(chan struct{}, 1),
		current: ui.NewSignal[*sheet](nil), batchPage: ui.NewSignal(0), opening: ui.NewSignal[*folderRequest](nil),
		frames: ui.NewSignal(true), numbers: ui.NewSignal(true),
		showPages: ui.NewSignal(true), showLayers: ui.NewSignal(true),
		flatLayers: ui.NewSignal(false), foldedGroups: ui.NewSignal(uint16(0)),
		book: ui.NewSignal[*presetBook](nil), fonts: ui.NewSignal[*fontLibrary](nil),
	}
}

func main() {
	a := newApp()
	a.recoveryRoot = filepath.Join(webFolder(), "Recovery")
	a.restorePresets()
	mygo.App.SetName("OCR Viewer")
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(mygo.ThemeDark)
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title: "OCR Viewer", Width: 1320, Height: 850, MinWidth: 960, MinHeight: 600,
			StateKey: "viewer", Content: ui.View(a.view),
		})
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if !a.canLeave() {
				e.PreventDefault()
				return
			}
			if v := a.current.Peek(); v != nil && v.cancel != nil {
				v.cancel()
			}
		})
		if len(os.Args) > 1 {
			a.drop(os.Args[1:])
		} else {
			a.recoverLast()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	// Give the managed Gemini browser time to exit before the process terminates.
	a.webLock.Lock()
	defer a.webLock.Unlock()
	a.doc.Peek().discardWorkspace()
}

func (a *app) canLeave() bool {
	if !a.canSwitchDocument() {
		return false
	}
	c := a.doc.Peek()
	if c == nil {
		return true
	}
	return a.confirmDiscard(c.Pages, c.project, c.projectDirty)
}

func (a *app) canSwitchDocument() bool {
	if v := a.current.Peek(); v != nil && v.typing.Peek() {
		a.problem.Set("Áp dụng chữ bằng Ctrl+Enter hoặc hủy bằng Esc trước khi đóng.")
		return false
	}
	if v := a.current.Peek(); v != nil && (v.drawing() || v.resizing) {
		a.problem.Set("Kết thúc thao tác trên ảnh trước khi đóng chương.")
		return false
	}
	if a.batchPage.Peek() != 0 {
		a.problem.Set("Hãy hủy hoặc chờ tác vụ hoàn tất trước khi đóng chương.")
		return false
	}
	return true
}

func (a *app) confirmDiscard(pages []*page, project string, dirty bool) bool {
	var pending []string
	for _, p := range pages {
		if p.unsaved || p.typeDirty {
			pending = append(pending, p.Image)
		}
	}
	if len(pending) == 0 && !dirty {
		return true
	}
	detail := strings.Join(pending, ", ") + "\nDùng Ctrl+S để giữ các layer trong dự án .afang."
	if project != "" {
		detail = "Dự án " + filepath.Base(project) + " chưa được cập nhật. Dùng Ctrl+S để lưu trước khi đóng."
	}
	result, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.win, Type: mygo.MessageWarning, Title: "Ảnh chưa lưu",
		Message: "Bỏ các thay đổi chưa lưu?",
		Detail:  detail,
		Buttons: []string{"Quay lại", "Bỏ thay đổi"}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
	})
	if err != nil {
		a.problem.Set(err.Error())
		return false
	}
	return result.Button == 1
}

func isImageFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".psd", ".png", ".jpg", ".jpeg", ".bmp", ".webp", ".tiff", ".tif":
		return true
	}
	return false
}

func (a *app) pick(folder bool, initial string) string {
	opts := mygo.OpenDialogOptions{Parent: a.win, Title: "Mở dự án .afang, JSON tọa độ OCR, ảnh hoặc PSD", DefaultPath: initial, Directory: folder}
	if folder {
		opts.Title = "Chọn thư mục ảnh"
	} else {
		opts.Filters = []mygo.FileFilter{{Name: "Dự án Afang, tọa độ OCR, ảnh hoặc Photoshop", Extensions: []string{"afang", "json", "psd", "png", "jpg", "jpeg", "bmp", "webp", "tiff", "tif"}}}
	}
	paths, err := mygo.Dialog.Open(opts)
	if err != nil {
		a.problem.Set(fmt.Sprintf("Không mở được hộp chọn tệp. %v", err))
		return ""
	}
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

func (a *app) open() {
	if file := a.pick(false, ""); file != "" {
		a.drop([]string{file})
	}
}

func (c *chapter) externalOCR() bool {
	return c.project == "" && !c.folder && !isImageFile(c.file)
}

func (a *app) relinkImages() {
	if c := a.doc.Peek(); c != nil && c.externalOCR() {
		if dir := a.pick(true, c.dir); dir != "" {
			a.loadDocument(c.file, dir, a.index.Peek(), c.typesetFile)
		}
	}
}

func (a *app) drop(paths []string) {
	var file, single, dir, layout, tpl string
	for _, input := range paths {
		path, err := filepath.Abs(input)
		if err != nil {
			a.problem.Set(err.Error())
			return
		}
		if info, statErr := os.Stat(path); statErr == nil && info.IsDir() { //nolint:gosec // Classify the user's own dropped path, never a name from archive or OCR data.
			dir = path
			continue
		}
		switch {
		case strings.EqualFold(filepath.Ext(path), ".afang"):
			a.loadProject(path)
			return
		case strings.EqualFold(filepath.Ext(path), ".tpl"):
			tpl = path
		case strings.HasSuffix(strings.ToLower(path), "_typeset.json"):
			layout = path
		case strings.EqualFold(filepath.Ext(path), ".json"):
			file = path
		case isImageFile(path):
			single = path
		}
	}
	if tpl != "" {
		if err := a.attachPresets(tpl); err != nil {
			a.problem.Set(err.Error())
			return
		}
		if file == "" && dir == "" && layout == "" && single == "" {
			if v := a.current.Peek(); v != nil && a.win != nil {
				ui.Current().Toast(fmt.Sprintf("Đã nạp %d preset · %s", len(a.book.Peek().presets), filepath.Base(tpl)))
			}
			return
		}
	}
	if layout != "" && file == "" {
		if v := a.activePage(); v != nil && v.doc.Peek().total > 0 {
			v.loadTypeset(layout)
		} else {
			a.problem.Set("Mở *_regions.json trước hoặc kéo cả hai tệp JSON cùng lúc.")
		}
		return
	}
	if file == "" && single != "" {
		a.loadImage(single)
		return
	}
	if file != "" {
		a.loadDocument(file, dir, 0, layout)
		return
	}
	if dir != "" {
		if c := a.doc.Peek(); c != nil && c.externalOCR() && dir != c.dir && c.matches(dir) {
			a.loadDocument(c.file, dir, a.index.Peek(), c.typesetFile)
			return
		}
		a.loadFolder(dir, "")
		return
	}
	a.problem.Set("Kéo thư mục ảnh, ảnh, PSD, tệp .afang hoặc *_regions.json vào cửa sổ.")
}

func (a *app) loadDocument(path, dir string, i int, layout string) {
	c, err := readChapter(path)
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	if dir == "" {
		dir = c.locate()
	}
	if dir == "" {
		dir = a.pick(true, filepath.Dir(path))
		if dir == "" {
			return
		}
	}
	c.dir = dir
	if layout != "" {
		if err = c.attachLayout(layout); err != nil {
			a.problem.Set(err.Error())
			return
		}
	}
	if !c.matches(dir) {
		a.problem.Set("Thư mục không có đúng ảnh gốc " + c.Pages[0].Image + ". Hãy chọn lại thư mục ảnh.")
		return
	}
	if !a.canLeave() {
		return
	}
	a.replaceDocument(c, min(i, len(c.Pages)-1))
}

func (a *app) loadImage(path string) {
	c, err := readStandaloneImage(path)
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	if !a.canLeave() {
		return
	}
	a.replaceDocument(c, 0)
}

func (a *app) refresh() {
	if c := a.doc.Peek(); c != nil {
		switch {
		case c.project != "":
			a.loadProject(c.project)
		case c.folder:
			a.loadFolder(c.dir, c.Pages[a.index.Peek()].Image)
		case isImageFile(c.file):
			a.loadImage(c.file)
		default:
			a.loadDocument(c.file, c.dir, a.index.Peek(), c.typesetFile)
		}
	}
}

func (c *chapter) closeLabel() string {
	if c.folder || isImageFile(c.file) {
		return "Đóng ảnh"
	}
	return "Đóng tài liệu"
}

func (a *app) closeAll() {
	if a.canLeave() {
		a.replaceDocument(nil, 0)
	}
}

func (a *app) closeCurrent() {
	c := a.doc.Peek()
	if c == nil || !c.folder || len(c.Pages) == 1 {
		a.closeAll()
		return
	}
	i := a.index.Peek()
	if v := a.current.Peek(); v != nil && v.page.index != i {
		return
	}
	if !a.canSwitchDocument() || !a.confirmDiscard(c.Pages[i:i+1], "", false) {
		return
	}
	// Keep the surviving pages' layer blobs and session lock with the new list.
	next := *c
	c.workDir, c.lock = "", nil
	next.Pages = slices.Delete(copyPages(c), i, i+1)
	for j := i; j < len(next.Pages); j++ {
		next.Pages[j].index = j
	}
	a.replaceDocument(&next, min(i, len(next.Pages)-1))
}

func (a *app) activePage() *sheet {
	v := a.current.Peek()
	if v == nil || v.page.index != a.index.Peek() {
		return nil
	}
	return v
}

func (a *app) goTo(i int) {
	if a.batchPage.Peek() != 0 {
		return
	}
	if v := a.current.Peek(); v != nil && (v.resizing || v.drawing()) {
		return
	}
	if c := a.doc.Peek(); c != nil && i >= 0 && i < len(c.Pages) && i != a.index.Peek() {
		if v := a.current.Peek(); v != nil && v.cancel != nil {
			// The old image can remain visible while the next one loads, but its job must stop now.
			v.cancel()
			v.cancel, v.sizeGroup, v.pendingPT = nil, nil, 0
			v.progress.Set(webProgress{})
			v.busy.Set(false)
		}
		a.findTarget = nil
		a.index.Set(i)
		if a.list != nil {
			a.list.ScrollTo(i, 0)
		}
	}
}
