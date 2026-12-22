package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFindRegions(t *testing.T) {
	c, _ := editableChapter(t, testLibrary(t))
	c.Pages[0].letters[0].info.Text = "Đừng\n   đi!"
	c.Pages[0].letters[0].hidden = true
	c.Pages[0].boxes[0].text += "が"
	if len(c.findRegions("か")) != 0 {
		t.Fatal("Japanese voicing mark lost")
	}
	for query, count := range map[string]int{
		"dung di": 1, "ĐỪNG ĐI": 1, "xin  CHAO": 3, "行こう": 1,
		"가자": 2, "出发": 1, " ": 0, "": 0, "nothing": 0,
	} {
		if got := c.findRegions(query); len(got) != count {
			t.Errorf("%q returned %v, want %d", query, got, count)
		}
	}
}

func TestFindAcrossPages(t *testing.T) {
	c, _ := editableChapter(t, testLibrary(t))
	a := newApp()
	tt := ui.NewTester(a.view, 960, 600)
	defer tt.Close()
	a.doc.Set(c)
	waitText(t, tt, "1 / 3")
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err, tt.Texts())
		}
	}
	click("Tìm kiếm · Ctrl+F")
	waitText(t, tt, "Tìm trong chương")
	tt.Type("xyz")
	waitText(t, tt, "Không tìm thấy vùng chữ")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if a.current.Peek().findOpen.Peek() || a.index.Peek() != 0 {
		t.Fatal("empty search navigated or Escape failed")
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("xin chao")
	waitText(t, tt, "4 kết quả")
	first := a.current.Peek()
	before := first.cam.Peek()
	click("Trang 1 · Vùng 2.1")
	if first.selected.Peek() != 1 || first.cam.Peek() != before || tt.Clipboard() != "" {
		t.Fatal("failed to reveal local match", first.snapshot(), tt.Clipboard())
	}
	tt.Key(0, ui.KeyF6)
	tt.Key(0, ui.KeyF7)
	tt.Key(0, ui.Key1)
	tt.Key(0, ui.KeyEqual)
	zoom := first.cam.Peek().zoom
	a.pageSlot <- struct{}{}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("xin")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if a.current.Peek() != first || a.index.Peek() != 1 || a.findTarget == nil {
		t.Fatal("wrong pending match", a.index.Peek(), tt.Texts())
	}
	<-a.pageSlot
	waitText(t, tt, "2 / 3")
	tt.Frame()
	second := a.current.Peek()
	r := second.stage.Bounds()
	b := second.cam.Peek().project(second.page, r.W, r.H, 1).box(second.displayRect(1))
	if second.selected.Peek() != 1 || second.cam.Peek().zoom != zoom || b.Y < 0 || b.Y+b.H > r.H || a.findTarget != nil {
		t.Fatal("match outside viewport", b, r, second.snapshot())
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("가자")
	click("Trang 2 · Vùng 2.2")
	b = second.cam.Peek().project(second.page, r.W, r.H, 1).box(second.displayRect(0))
	if second.selected.Peek() != 0 || second.cam.Peek().zoom != zoom || b.Y < 0 || b.Y+b.H > r.H {
		t.Fatal("local match should pan without zooming", b, second.cam.Peek())
	}
	tt.Key(0, ui.KeyRight)
	waitText(t, tt, "3 / 3")
	blank := a.current.Peek()
	r = blank.stage.Bounds()
	scale := blank.cam.Peek().project(blank.page, r.W, r.H, 1).k
	click("Chỉnh sửa")
	click("Tìm kiếm…")
	tt.Type("行こう")
	waitText(t, tt, "1 kết quả")
	tt.Key(0, ui.KeyEnter)
	waitText(t, tt, "1 / 3")
	first = a.current.Peek()
	r = first.stage.Bounds()
	if first.selected.Peek() != 0 || first.cam.Peek().project(first.page, r.W, r.H, 1).k != scale {
		t.Fatal("search from a blank page changed the displayed scale", first.cam.Peek(), scale)
	}
	if u := tt.Untracked(); len(u) != 0 {
		t.Fatal(u)
	}
}
