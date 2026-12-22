package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type journal struct {
	State                      projectState
	File, Dir, Layout, Project string
	RegionsHash, LayoutHash    [32]byte
	Dirty                      bool
	ImageSHA                   string          `json:",omitempty"`
	Folder                     json.RawMessage `json:",omitempty"`
	ProjectModified            int64
}

func (a *app) newWorkspace() (string, error) {
	if a.recoveryRoot != "" {
		if err := os.MkdirAll(a.recoveryRoot, 0o700); err != nil {
			return "", fmt.Errorf("tạo thư mục khôi phục: %w", err)
		}
	}
	dir, err := os.MkdirTemp(a.recoveryRoot, "session-")
	if err != nil {
		return "", fmt.Errorf("tạo phiên: %w", err)
	}
	return dir, nil
}

func (c *chapter) discardWorkspace() {
	if c == nil || c.workDir == "" {
		return
	}
	if c.lock != nil {
		if err := c.lock.Close(); err != nil {
			log.Printf("Đóng khóa phiên: %v", err)
		}
		c.lock = nil
	}
	base := filepath.Base(c.workDir)
	if !strings.HasPrefix(base, "session-") {
		return
	}
	parent, err := os.OpenRoot(filepath.Dir(c.workDir))
	if err == nil {
		err = errors.Join(parent.RemoveAll(base), parent.Close())
	}
	if err != nil {
		log.Printf("Không dọn được phiên: %q", err.Error()) //nolint:gosec // %q escapes all control characters in the error path.
	}
	c.workDir = ""
}

func (v *sheet) writeJournal() error {
	c := v.doc.Peek()
	state := v.snapshot()
	live := make(map[string]bool)
	if c.journalBlobs == nil {
		c.journalBlobs = make(map[string]bool)
	}
	pixels := 0
	for i, p := range c.Pages {
		for j := range p.edits {
			e := &p.edits[j]
			pixels += e.pixels.Rect.Dx() * e.pixels.Rect.Dy()
			if pixels > maxLayerPixels {
				return errors.New("quá nhiều pixel layer xóa")
			}
			if !c.journalBlobs[e.blob] {
				data, err := layerBytes(*e)
				if err != nil {
					return err
				}
				id := "layer-" + rand.Text()
				if err := writeAtomic(filepath.Join(c.workDir, id), data); err != nil {
					return err
				}
				e.blob = id
				c.journalBlobs[id] = true
			}
			live[e.blob] = true
			state.Pages[i].Layers[j].Blob = e.blob
		}
	}
	j := journal{State: state, File: c.file, Dir: c.dir, Layout: c.typesetFile, Project: c.project,
		RegionsHash: c.jsonHash, LayoutHash: c.layoutHash, Dirty: c.projectDirty, ProjectModified: c.projectModified}
	if c.folder {
		// Restore the exact open set even if images are added to the directory.
		data, err := c.regionSource()
		if err != nil {
			return err
		}
		j.Folder = data
	} else if isImageFile(c.file) {
		j.ImageSHA = c.Pages[0].SHA256
	}
	raw, err := json.Marshal(j)
	if err != nil {
		return fmt.Errorf("mã hóa phiên: %w", err)
	}
	if len(raw) > maxManifest {
		return errors.New("danh sách layer quá lớn")
	}
	if err := writeAtomic(filepath.Join(c.workDir, "session.json"), raw); err != nil {
		return err
	}
	// A stroke replaces a whole layer file. Retire the old one only after the journal is durable.
	for id := range c.journalBlobs {
		if !live[id] {
			if err := os.Remove(filepath.Join(c.workDir, id)); err != nil && !errors.Is(err, os.ErrNotExist) {
				log.Printf("Không dọn được layer tạm: %q", err.Error())
			}
		}
	}
	c.journalBlobs = live
	return nil
}

func (v *sheet) autosave(c *chapter) {
	if v.recoveryRoot == "" {
		return
	}
	if c.workDir == "" {
		dir, err := v.newWorkspace()
		if err != nil {
			v.problem.Set(err.Error())
			return
		}
		c.workDir = dir
	}
	firstPage := c.lock == nil
	if firstPage {
		lock, err := lockSession(c.workDir)
		if err != nil {
			v.problem.Set("Không khóa được phiên lưu tạm. " + err.Error())
			return
		}
		c.lock = lock
	}
	host := ui.Current()
	var cancel func()
	save := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		if v.current.Peek() != v || v.doc.Peek() != c {
			return
		}
		if err := v.writeJournal(); err != nil {
			v.problem.Set("Không thể lưu tạm phiên. " + err.Error())
		}
	}
	// Keep disk sync off the page switch. Edits and the first session still save immediately.
	ui.Watch(v.revision.Get, func(revision, _ int) {
		if revision != 0 || firstPage {
			save()
		}
	})
	ui.Effect(func() {
		v.cam.Get()
		v.stackOpen.Get()
		v.activeLayer.Get()
		v.tool.Get()
		v.selected.Get()
		v.frames.Get()
		v.numbers.Get()
		v.showPages.Get()
		v.showLayers.Get()
		for _, mark := range v.marked {
			mark.Get()
		}
		if cancel == nil {
			cancel = host.After(250*time.Millisecond, save)
		}
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
}

func readJournal(dir string) (*chapter, error) {
	src := os.DirFS(dir)
	data, err := readEntry(src, "session.json", maxManifest)
	if err != nil {
		return nil, err
	}
	var j journal
	if err = json.Unmarshal(data, &j); err != nil {
		return nil, fmt.Errorf("đọc phiên: %w", err)
	}
	var c *chapter
	switch {
	case j.Folder != nil:
		c, err = parseChapter(j.File, j.Folder)
		if err == nil {
			c.folder = true
		}
	case isImageFile(j.File):
		c, err = readStandaloneImage(j.File)
	default:
		c, err = readChapter(j.File)
	}
	if err != nil {
		return nil, err
	}
	c.dir, c.project, c.projectDirty, c.workDir = j.Dir, j.Project, j.Dirty, dir
	c.projectModified = j.ProjectModified
	if j.ImageSHA != "" && c.Pages[0].SHA256 != j.ImageSHA {
		return nil, errors.New("ảnh nguồn đã thay đổi từ lúc lưu tạm")
	}
	if c.jsonHash != j.RegionsHash {
		return nil, errors.New("JSON nguồn đã thay đổi từ lúc lưu tạm")
	}
	if j.Layout != "" {
		if loadErr := c.attachLayout(j.Layout); loadErr != nil {
			return nil, loadErr
		}
		if c.layoutHash != j.LayoutHash {
			return nil, errors.New("bản dịch đã thay đổi từ lúc lưu tạm")
		}
	}
	if loadErr := j.State.restore(c, src); loadErr != nil {
		return nil, loadErr
	}
	if _, err = c.Pages[j.State.Page].data(c.dir); err != nil {
		return nil, err
	}
	c.journalBlobs = make(map[string]bool)
	for i, p := range c.Pages {
		for k := range p.edits {
			p.edits[k].blob = j.State.Pages[i].Layers[k].Blob
			c.journalBlobs[p.edits[k].blob] = true
		}
	}
	return c, nil
}

func (a *app) recoverLast() {
	entries, err := os.ReadDir(a.recoveryRoot)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			a.problem.Set("Không đọc được phiên tạm. " + err.Error())
		}
		return
	}
	var last time.Time
	var dir string
	var lock *os.File
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "session-") {
			continue
		}
		d := filepath.Join(a.recoveryRoot, entry.Name())
		info, statErr := os.Stat(filepath.Join(d, "session.json"))
		if statErr != nil || !info.ModTime().After(last) {
			continue
		}
		f, lockErr := lockSession(d)
		if lockErr != nil {
			continue
		}
		if lock != nil {
			releaseSession(lock)
		}
		last, dir, lock = info.ModTime(), d, f
	}
	if lock == nil {
		return
	}
	c, err := readJournal(dir)
	if err != nil {
		releaseSession(lock)
		a.problem.Set("Không khôi phục được phiên. Bản tạm vẫn còn tại " + dir + ". " + err.Error())
		return
	}
	c.lock = lock
	a.replaceDocument(c, 0)
}

func releaseSession(lock *os.File) {
	if err := lock.Close(); err != nil {
		log.Printf("Đóng khóa phiên: %v", err)
	}
}

func (a *app) replaceDocument(c *chapter, i int) {
	old := a.doc.Peek()
	a.opening.Set(nil)
	a.problem.Set("")
	a.tool.Set(moveTool)
	if c != nil && c.resume != nil {
		s := c.resume
		i = s.Page
		if s.Version >= 2 {
			a.tool.Set(artTool(s.Tool))
		}
		a.frames.Set(s.Frames)
		a.numbers.Set(s.Numbers)
		a.showPages.Set(s.PagesPanel)
		a.showLayers.Set(s.LayersPanel)
	}
	a.findTarget = nil
	a.current.Set(nil)
	a.doc.Set(c)
	a.index.Set(i)
	if old != c {
		old.discardWorkspace()
	}
}

func (a *app) openProject(path string) (*chapter, error) {
	dir, err := a.newWorkspace()
	if err != nil {
		return nil, err
	}
	c, err := readProject(path, dir)
	if err != nil {
		(&chapter{workDir: dir}).discardWorkspace()
		return nil, fmt.Errorf("không mở được dự án: %w", err)
	}
	return c, nil
}

func (a *app) loadProject(path string) {
	c, err := a.openProject(path)
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	if !a.canLeave() {
		c.discardWorkspace()
		return
	}
	a.replaceDocument(c, 0)
}
