// Command ocr-viewer displays annotated comic pages with the native MyGo UI.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type app struct {
	win             *mygo.Window
	doc             *ui.Signal[*chapter]
	index           *ui.Signal[int]
	frames, numbers *ui.Signal[bool]
	problem         *ui.Signal[string]
	list            *ui.ListElement[*page, int]
	current         *ui.Signal[*sheet]
	batchPage       *ui.Signal[int]
	web             webSettings
	webLock         sync.Mutex
	chrome          activeChrome
	book            *ui.Signal[*presetBook]
	fonts           *ui.Signal[*fontLibrary]
}

func newApp() *app {
	return &app{web: loadWebSettings(), doc: ui.NewSignal[*chapter](nil), index: ui.NewSignal(0), frames: ui.NewSignal(true), numbers: ui.NewSignal(true), problem: ui.NewSignal(""),
		current: ui.NewSignal[*sheet](nil), batchPage: ui.NewSignal(0),
		book: ui.NewSignal[*presetBook](nil), fonts: ui.NewSignal[*fontLibrary](nil)}
}

func main() {
	a := newApp()
	a.restorePresets()
	mygo.App.SetName("OCR Viewer")
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(mygo.ThemeLight)
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title: "OCR Viewer", Width: 1320, Height: 850, MinWidth: 960, MinHeight: 600,
			StateKey: "viewer", Content: ui.View(a.view),
		})
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if !a.canLeave() {
				e.PreventDefault()
			}
		})
		if len(os.Args) > 1 {
			a.drop(os.Args[1:])
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *app) canLeave() bool {
	if a.batchPage.Peek() != 0 {
		a.problem.Set("Hãy hủy hoặc chờ xóa đơn sắc xong trước khi đóng chương.")
		return false
	}
	c := a.doc.Peek()
	if c == nil {
		return true
	}
	var pending []string
	for _, p := range c.Pages {
		if p.unsaved || p.typeDirty {
			pending = append(pending, p.Image)
		}
	}
	if len(pending) == 0 {
		return true
	}
	result, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent: a.win, Type: mygo.MessageWarning, Title: "Ảnh chưa lưu",
		Message: "Bỏ thay đổi layer chưa lưu PSD?",
		Detail:  strings.Join(pending, ", ") + "\nTọa độ đã tự lưu trong JSON.",
		Buttons: []string{"Quay lại", "Bỏ thay đổi"}, DefaultButton: 0, CancelButton: 0, DestructiveButtons: []int{1},
	})
	if err != nil {
		a.problem.Set(err.Error())
		return false
	}
	return result.Button == 1
}

func (a *app) pick(folder bool, initial string) string {
	opts := mygo.OpenDialogOptions{Parent: a.win, Title: "Mở JSON tọa độ OCR hoặc PSD", DefaultPath: initial, Directory: folder}
	if folder {
		opts.Title = "Chọn thư mục ảnh gốc"
	} else {
		opts.Filters = []mygo.FileFilter{{Name: "Tọa độ OCR hoặc Photoshop", Extensions: []string{"json", "psd"}}}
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

func (a *app) folder() {
	if c := a.doc.Peek(); c != nil {
		if strings.EqualFold(filepath.Ext(c.file), ".psd") {
			return
		}
		if dir := a.pick(true, c.dir); dir != "" {
			a.loadDocument(c.file, dir, a.index.Peek(), c.typesetFile)
		}
	}
}

func (a *app) drop(paths []string) {
	var file, psd, dir, layout, tpl string
	for _, path := range paths {
		switch {
		case strings.EqualFold(filepath.Ext(path), ".tpl"):
			tpl = path
		case strings.HasSuffix(strings.ToLower(path), "_typeset.json"):
			layout = path
		case strings.EqualFold(filepath.Ext(path), ".json"):
			file = path
		case strings.EqualFold(filepath.Ext(path), ".psd"):
			psd = path
		default:
			dir = path
		}
	}
	if tpl != "" {
		if err := a.attachPresets(tpl); err != nil {
			a.problem.Set(err.Error())
			return
		}
		if file == "" && dir == "" && layout == "" && psd == "" {
			if v := a.current.Peek(); v != nil && a.win != nil {
				ui.Current().Toast(fmt.Sprintf("Đã nạp %d preset · %s", len(a.book.Peek().presets), filepath.Base(tpl)))
			}
			return
		}
	}
	if layout != "" && file == "" {
		if v := a.current.Peek(); v != nil && v.doc.Peek().total > 0 {
			v.loadTypeset(layout)
		} else {
			a.problem.Set("Mở *_regions.json trước hoặc kéo cả hai tệp JSON cùng lúc.")
		}
		return
	}
	if file == "" && psd != "" {
		a.loadImage(psd)
		return
	}
	if file != "" {
		a.loadDocument(file, dir, 0, layout)
		return
	}
	if c := a.doc.Peek(); dir != "" && c != nil {
		a.loadDocument(c.file, dir, a.index.Peek(), c.typesetFile)
		return
	}
	a.problem.Set("Kéo tệp *_regions.json hoặc PSD vào cửa sổ. Có thể kéo kèm thư mục ảnh.")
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
		letters, loadErr := c.readTypeset(layout)
		if loadErr != nil {
			a.problem.Set(loadErr.Error())
			return
		}
		for n, p := range c.Pages {
			p.letters = letters[n]
		}
		c.typesetFile = layout
	}
	if !c.matches(dir) {
		a.problem.Set("Thư mục không có đúng ảnh gốc " + c.Pages[0].Image + ". Hãy chọn lại thư mục ảnh.")
		return
	}
	if !a.canLeave() {
		return
	}
	a.problem.Set("")
	a.index.Set(min(i, len(c.Pages)-1))
	a.doc.Set(c)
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
	a.problem.Set("")
	a.index.Set(0)
	a.doc.Set(c)
}

func (a *app) refresh() {
	if c := a.doc.Peek(); c != nil {
		if strings.EqualFold(filepath.Ext(c.file), ".psd") {
			a.loadImage(c.file)
		} else {
			a.loadDocument(c.file, c.dir, a.index.Peek(), c.typesetFile)
		}
	}
}

func (a *app) goTo(i int) {
	if a.batchPage.Peek() != 0 {
		return
	}
	if c := a.doc.Peek(); c != nil && i >= 0 && i < len(c.Pages) {
		a.index.Set(i)
		if a.list != nil {
			a.list.ScrollTo(i, 0)
		}
	}
}
