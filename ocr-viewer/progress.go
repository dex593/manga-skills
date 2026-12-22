package main

import (
	"context"
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type webProgress struct {
	status, email string
	started, now  time.Time
	done          bool
	chromeVisible bool
}

type webUpdate struct {
	status, email string
	chromeVisible *bool
}

type webReport func(webUpdate)

func (report webReport) status(message string) { report(webUpdate{status: message}) }

func (opts webSettings) label() string {
	profile := "OCR Viewer"
	if opts.Afang {
		profile = "Afang"
	}
	provider := "Gemini Web"
	if opts.Provider == "gemini-api" {
		provider += " API"
	}
	return provider + " · " + profile
}

func (p webProgress) account() string {
	email := p.email
	if email == "" {
		email = "Đang kiểm tra tài khoản…"
		if p.done {
			email = "Chưa đọc được email"
		}
	}
	return email
}

func (p webProgress) timing() string {
	return fmt.Sprintf("%d giây", max(0, p.now.Sub(p.started)/time.Second))
}

func (p *webProgress) update(change webUpdate, now time.Time) {
	p.now = now
	if change.status != "" {
		p.status = change.status
	}
	if change.email != "" {
		p.email = change.email
	}
	if change.chromeVisible != nil {
		p.chromeVisible = *change.chromeVisible
	}
}

// Only the UI thread changes the panel. Late events cannot overwrite the next job.
func (v *sheet) trackWeb(ctx context.Context) webReport {
	host := ui.Current()
	report := func(change webUpdate) {
		if ctx.Err() != nil {
			return
		}
		host.Post(func() {
			if ctx.Err() != nil {
				return
			}
			p := v.progress.Peek()
			p.update(change, time.Now())
			v.progress.Set(p)
		})
	}
	go func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				report(webUpdate{})
			}
		}
	}()
	return report
}

func (v *sheet) progressPanel() {
	ui.Show(func() bool { return !v.progress.Get().started.IsZero() }, func() {
		ui.Column().Style(s.Background(lightBlue), s.Padding(8, 14), s.Gap(4), s.MinWidth(0), s.NoShrink(true)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(func() string { return v.progress.Get().status }).Style(s.Grow(1), s.MinWidth(0), s.FontSize(13), s.FontWeight(s.Semibold), s.MaxLines(3))
				ui.Text(func() string { return v.progress.Get().timing() }).Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(blue), s.NoWrap(true))
				ui.DynamicOn(func() bool { return !v.progress.Get().done }, func(active bool) {
					if active {
						ui.Button(func() string {
							if v.progress.Get().chromeVisible {
								return "Ẩn Chrome"
							}
							return "Hiện Chrome"
						}).Style(control, s.FontSize(12), s.Background(panel), s.TextColor(blue)).OnClick(func() { v.setJobChrome(!v.progress.Peek().chromeVisible) })
						ui.Button("Hủy").Style(control, s.FontSize(12), s.Background(panel)).OnClick(v.stopGemini)
						return
					}
					action(closeIcon, "Đóng tiến trình", func() { v.lastWeb = webProgress{}; v.progress.Set(v.lastWeb) })
				})
			})
			ui.Text(func() string { return v.progress.Get().account() }).Style(s.FontSize(13), s.TextColor(blue), s.MaxLines(2))
		})
	})
}
