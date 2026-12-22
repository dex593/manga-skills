package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestWebProgressTiming(t *testing.T) {
	start := time.Date(2026, 12, 21, 23, 59, 55, 0, time.Local)
	p := webProgress{started: start, now: start}
	p.update(webUpdate{email: "artist@example.com", status: "Đang đính kèm ảnh…"}, start.Add(time.Second))
	p.update(webUpdate{status: "Gemini đang xóa chữ…"}, start.Add(3*time.Second))
	p.update(webUpdate{}, start.Add(65*time.Second))
	if p.account() != "artist@example.com" || p.timing() != "65 giây" {
		t.Fatal(p.account(), p.timing())
	}
	p.update(webUpdate{}, start.Add(68900*time.Millisecond))
	p.done = true
	if got := p.timing(); got != "68 giây" {
		t.Fatal(got)
	}
	p.email = ""
	if !strings.Contains(p.account(), "Chưa đọc được email") {
		t.Fatal("displayed an unverified account")
	}
}

func TestNativeProgressLifecycle(t *testing.T) {
	var v *sheet
	var report webReport
	tt := ui.NewTester(func() {
		v = newSheet(newApp(), &page{}, &picture{})
		v.progressPanel()
		ui.Button("Chạy thử").OnClick(func() {
			ctx, cancel := context.WithCancel(t.Context())
			v.cancel = cancel
			origin := time.Now().Add(-12 * time.Second)
			v.progress.Set(webProgress{started: origin, now: origin, status: "Đang mở Gemini…"})
			v.busy.Set(true)
			report = v.trackWeb(ctx)
			report(webUpdate{email: "artist@example.com", status: "Gemini đang xóa chữ…"})
		})
	}, 450, 240)
	defer tt.Close()
	if err := tt.Click("Chạy thử"); err != nil {
		t.Fatal(err)
	}
	waitText(t, tt, "Gemini đang xóa chữ…")
	if !tt.HasText("artist@example.com") || !tt.HasExactText("12 giây") || tt.HasText("Chờ ảnh") || !tt.HasText("Hiện Chrome") {
		t.Fatal(tt.Texts())
	}
	visible := true
	report(webUpdate{chromeVisible: &visible})
	waitText(t, tt, "Ẩn Chrome")
	report(webUpdate{chromeVisible: new(bool)})
	waitText(t, tt, "Hiện Chrome")
	if !tt.HasText("artist@example.com") || !v.busy.Peek() {
		t.Fatal("visibility toggle interrupted processing")
	}
	if err := tt.Click("Hủy"); err != nil {
		t.Fatal(err)
	}
	report(webUpdate{status: "late result", email: "different@example.com"})
	tt.Frame()
	if !v.lastWeb.done || v.busy.Peek() || v.lastWeb.email != "artist@example.com" || tt.HasText("late result") || !tt.HasText("Đã hủy") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("Đóng tiến trình"); err != nil || tt.HasText("artist@example.com") {
		t.Fatal("progress not dismissed", err, tt.Texts())
	}
	if err := tt.Click("Chạy thử"); err != nil {
		t.Fatal(err)
	}
	waitText(t, tt, "Gemini đang xóa chữ…")
	v.finishWeb("")
	report(webUpdate{status: "late success"})
	tt.Frame()
	if v.cancel != nil || v.busy.Peek() || v.lastWeb != (webProgress{}) || v.progress.Peek() != (webProgress{}) || tt.HasText("Hiện Chrome") || tt.HasText("late success") {
		t.Fatal("completed job still active", tt.Texts())
	}
}
