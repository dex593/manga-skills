package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"geminibridge/internal/browser"
	"geminibridge/internal/chatroute"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type activeChrome = atomic.Pointer[jobChrome]

type jobChrome struct {
	*browser.Tab
	report webReport
}

func (c *jobChrome) setVisible(ctx context.Context, show bool) error {
	var err error
	if show {
		err = c.Navigate(ctx, "focus")
	} else {
		err = c.Watch(ctx, false)
	}
	if err == nil {
		c.report(webUpdate{chromeVisible: &show})
	}
	return err
}

func (opts webSettings) chromeOptions() (dir string, options browser.Options, err error) {
	dir = filepath.Join(webFolder(), "Gemini")
	var config struct{ Browser browser.Options }
	if opts.Afang {
		raw, err := os.ReadFile(filepath.Join(afangFolder(), "config.json"))
		if err != nil {
			return "", options, fmt.Errorf("chưa có hồ sơ Afang. Chọn Hồ sơ riêng OCR Viewer: %w", err)
		}
		if err = json.Unmarshal(raw, &config); err != nil {
			return "", options, fmt.Errorf("đọc cấu hình Afang: %w", err)
		}
		if config.Browser.UserDataDir == "" {
			config.Browser.UserDataDir = filepath.Join(afangFolder(), "chrome-profile")
			config.Browser.ProfileDirectory = "Default"
		}
		dir = filepath.Join(webFolder(), "Afang")
	}
	return dir, config.Browser, nil
}

func (opts webSettings) manager(ctx context.Context) (*browser.Manager, error) {
	dir, options, getErr := opts.chromeOptions()
	if getErr != nil {
		return nil, getErr
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("tạo thư mục Gemini: %w", err)
	}
	m := browser.New(ctx, dir, options, nil)
	if err := m.SwitchProvider(opts.Provider); err != nil { //nolint:contextcheck // Afang uses the context passed to browser.New.
		return nil, fmt.Errorf("chọn nguồn Gemini: %w", err)
	}
	return m, nil
}

func (a *app) openProfile(login bool) {
	if !a.webLock.TryLock() {
		a.problem.Set("Gemini đang bận. Dùng Hiện Chrome để xem phiên đang chạy.")
		return
	}
	defer a.webLock.Unlock()
	m, err := a.web.manager(context.Background())
	if err == nil {
		err = m.OpenWindow(login)
	}
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	a.problem.Set("")
	ui.Current().Toast(a.web.label() + " · Đóng cửa sổ này trước khi gửi ảnh.")
}

func (a *app) showChrome() {
	if a.chrome.Load() == nil {
		a.openProfile(false)
		return
	}
	a.setJobChrome(true)
}

func (a *app) setJobChrome(show bool) {
	tab := a.chrome.Load()
	if tab == nil {
		ui.Current().Toast("Đang chuẩn bị phiên Chrome…")
		return
	}
	host := ui.Current()
	go func() {
		ctx, stop := tab.Request(tab.Ctx, 5*time.Second)
		defer stop()
		if err := tab.setVisible(ctx, show); err != nil {
			host.Post(func() {
				if a.chrome.Load() == tab {
					a.problem.Set("Không thể đổi trạng thái cửa sổ Chrome. " + err.Error())
				}
			})
		}
	}()
}

func (a *app) profileInfo() {
	dir, options, err := a.web.chromeOptions()
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	root, name, err := options.Profile(dir)
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	path := filepath.Join(root, name)
	answer, err := mygo.Dialog.Message(mygo.MessageOptions{Parent: a.win, Title: "Hồ sơ Chrome", Message: a.web.label(), Detail: path, Buttons: []string{"Đóng", "Sao chép đường dẫn"}, DefaultButton: 0, CancelButton: 0})
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	if answer.Button == 1 {
		ui.Current().WriteClipboard(path)
	}
}

func (a *app) geminiMenu(menu *ui.Menu) {
	menu.Item("Hiện Chrome").OnClick(a.showChrome)
	menu.Item("Đăng nhập bằng Chrome").OnClick(func() { a.openProfile(true) })
	menu.Item("Xem hồ sơ Chrome đang dùng").OnClick(a.profileInfo)
	menu.Separator()
	choose := func(label string, next webSettings) {
		menu.Item(label).Radio(next == a.web).Disabled(a.chrome.Load() != nil).OnClick(func() {
			if err := next.save(); err != nil {
				a.problem.Set(err.Error())
				return
			}
			a.web = next
			a.problem.Set("")
			ui.Current().Toast(label)
		})
	}
	choose("Gemini Web API", webSettings{Provider: "gemini-api", Afang: a.web.Afang})
	choose("Gemini Web", webSettings{Provider: "gemini", Afang: a.web.Afang})
	menu.Separator()
	choose("Hồ sơ Afang", webSettings{Provider: a.web.Provider, Afang: true})
	choose("Hồ sơ riêng OCR Viewer", webSettings{Provider: a.web.Provider})
}

func (a *app) webSender(opts webSettings, progress webReport) sendSheet {
	return func(ctx context.Context, data []byte, marker string) ([]byte, error) {
		if !a.webLock.TryLock() {
			return nil, errors.New("đang đóng phiên trước. Hãy đợi vài giây")
		}
		defer a.webLock.Unlock()
		progress.status("Đang kết nối Gemini…")
		manager, err := opts.manager(ctx)
		if err != nil {
			return nil, err
		}
		defer manager.Close()
		tab, err := manager.Get() //nolint:contextcheck // Get uses the manager's job context.
		if err != nil {
			return nil, fmt.Errorf("mở Chrome không thành công. Đóng Chrome dùng cùng hồ sơ hoặc chọn Hồ sơ riêng OCR Viewer: %w", err)
		}
		work, cancel := tab.Request(ctx, 13*time.Minute)
		defer cancel()
		// Afang starts the managed window hidden. Reveal it only on request or for intervention.
		session := &jobChrome{Tab: tab, report: progress}
		a.chrome.Store(session)
		defer a.chrome.Store(nil)
		path, email, err := readyChat(work, session)
		if err != nil {
			return nil, err
		}
		progress(webUpdate{status: "Đang tạo chat mới…", email: email})
		file, err := os.CreateTemp("", "ocr-clean-*.png")
		if err != nil {
			return nil, fmt.Errorf("tạo ảnh tạm: %w", err)
		}
		defer removeTemp(file.Name())
		_, writeErr := file.Write(data)
		if err = errors.Join(writeErr, file.Close()); err != nil {
			return nil, fmt.Errorf("ghi ảnh tạm: %w", err)
		}
		home, err := a.attachSheet(work, tab, path, file.Name(), &email, progress)
		if err != nil {
			return nil, err
		}
		progress.status("Đang gửi yêu cầu…")
		if err = tab.SendPrompt(work, home, marker+" [sheet-v1]\n"+sheetPrompt, "", "image"); err != nil {
			return nil, fmt.Errorf("gửi Gemini: %w", err)
		}
		progress.status("Gemini đang xóa chữ…")
		return receiveSheet(work, session, marker, home, email)
	}
}

func readyChat(ctx context.Context, tab *jobChrome) (path, email string, err error) {
	progress := tab.report
	wait, stop := context.WithTimeout(ctx, 5*time.Minute)
	defer stop()
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	limit := time.Now().Add(50 * time.Second)
	var notice string
	var signingIn bool
	var readySince time.Time
	for {
		state, readErr := tab.Studio(wait)
		if readErr == nil {
			if state.SignedOut || tab.PageState() == "signin" {
				if !signingIn {
					signingIn = true
					progress.status("Đăng nhập Gemini trong Chrome để tiếp tục…")
					if focusErr := tab.setVisible(wait, true); focusErr != nil {
						return "", "", fmt.Errorf("mở màn hình đăng nhập: %w", focusErr)
					}
				}
			} else if state.Ready && chatroute.Home(state.Path) != "" {
				if state.Email != "" && state.Email != email {
					email = state.Email
					progress(webUpdate{email: email})
				}
				if state.Busy || state.ImagePending || state.HasDraft {
					return "", "", errors.New("chat đang bận hoặc còn bản nháp. Chọn Gemini → Hiện Chrome để kiểm tra trước khi gửi")
				}
				// Gemini may mount its account control after the composer.
				if readySince.IsZero() {
					readySince = time.Now()
				}
				if state.Email != "" || time.Since(readySince) >= 3*time.Second {
					if signingIn {
						if hideErr := tab.setVisible(wait, false); hideErr != nil {
							return "", "", fmt.Errorf("ẩn Chrome sau khi đăng nhập: %w", hideErr)
						}
					}
					return state.Path, state.Email, nil
				}
			}
			notice = state.ProviderNotice
		}
		if !signingIn && time.Now().After(limit) {
			if notice != "" {
				return "", "", errors.New(notice)
			}
			return "", "", errors.New("chưa kết nối được Gemini. Kiểm tra mạng hoặc chọn Gemini → Đăng nhập bằng Chrome")
		}
		select {
		case <-wait.Done():
			return "", "", fmt.Errorf("phiên Chrome đã dừng hoặc hết thời gian đăng nhập. Chọn Gemini → Đăng nhập bằng Chrome: %w", wait.Err())
		case <-tick.C:
		}
	}
}

func sameWebAccount(email *string, seen string, progress webReport) bool {
	if seen == "" {
		return true
	}
	if *email == "" {
		*email = seen
		progress(webUpdate{email: seen})
	}
	return strings.EqualFold(*email, seen)
}

func (a *app) attachSheet(ctx context.Context, tab *browser.Tab, from, file string, email *string, progress webReport) (string, error) {
	home := chatroute.Home(from)
	for range 2 {
		fresh, err := tab.NewChat(ctx, from)
		if err != nil {
			return "", fmt.Errorf("mở chat mới: %w", err)
		}
		if home == "" || fresh != home {
			return "", errors.New("tài khoản đã đổi khi mở chat mới")
		}
		state, readErr := tab.Studio(ctx)
		if readErr != nil {
			return "", fmt.Errorf("kiểm tra phiên trước khi gửi ảnh: %w", readErr)
		}
		if state.SignedOut || chatroute.Home(state.Path) != home || !sameWebAccount(email, state.Email, progress) {
			return "", errors.New("tài khoản Gemini đã đổi khi mở chat mới, chưa gửi ảnh")
		}
		progress.status("Đang đính kèm ảnh…")
		choice := browser.UploadChoice{Source: filepath.Base(file)}
		upload, err := tab.Upload(ctx, file, fresh, choice)
		if err != nil {
			return "", fmt.Errorf("đính kèm ảnh: %w", err)
		}
		if consent := upload.Confirmation; consent != nil {
			answer, dialogErr := mygo.Dialog.Message(mygo.MessageOptions{Parent: a.win, Title: "Gemini", Message: consent.Title, Detail: consent.Body, Buttons: []string{"Hủy", "Đồng ý"}, CancelButton: 0, DefaultButton: 0})
			if dialogErr != nil {
				return "", fmt.Errorf("xác nhận của Gemini: %w", dialogErr)
			}
			choice.Key, choice.Decision = consent.Key, "cancel"
			if answer.Button == 1 {
				choice.Decision = "accept"
			}
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			upload, err = tab.Upload(ctx, file, fresh, choice)
			if err != nil {
				return "", fmt.Errorf("xác nhận đính kèm: %w", err)
			}
			if answer.Button != 1 || !upload.Accepted {
				return "", errors.New("đã dừng đính kèm ảnh")
			}
			from = fresh
			continue
		}
		if upload.Canceled {
			return "", errors.New("đã hủy đính kèm ảnh")
		}
		return home, nil
	}
	return "", errors.New("hãy hoàn tất xác nhận hình ảnh trong Chrome")
}

// Gemini can leave the submitted prompt in the editor while the chat opens.
// A stable draft needs user attention, never an automatic second submission.
type draftWatch struct {
	since   time.Time
	waiting bool
}

func (d *draftWatch) observe(now time.Time, returned bool) bool {
	if !returned {
		*d = draftWatch{}
		return false
	}
	if d.since.IsZero() {
		d.since = now
	}
	d.waiting = now.Sub(d.since) > 5*time.Second
	return d.waiting
}

func receiveSheet(ctx context.Context, tab *jobChrome, marker, home, email string) ([]byte, error) {
	progress := tab.report
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var draft draftWatch
	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("đã ngừng chờ Gemini, không tự gửi lại: %w", ctx.Err())
		case <-tick.C:
		}
		state, err := tab.Studio(ctx)
		if err != nil {
			continue
		}
		if state.SignedOut || !sameWebAccount(&email, state.Email, progress) {
			return nil, errors.New("tài khoản Gemini đã thay đổi, bỏ qua kết quả")
		}
		if state.Path == "" {
			continue
		}
		if chatroute.Home(state.Path) != home {
			return nil, errors.New("phiên Gemini đã thay đổi, bỏ qua kết quả")
		}
		returned := state.ReturnedClearDraft == marker && !state.ImagePending && !state.Busy
		wasWaiting := draft.waiting
		if draft.observe(time.Now(), returned) {
			if !wasWaiting {
				progress.status("Gemini còn bản nháp. Kiểm tra trong Chrome, bấm Gửi một lần nếu chưa gửi, hoặc Hủy.")
				if focusErr := tab.setVisible(ctx, true); focusErr != nil {
					return nil, fmt.Errorf("hiện bản nháp trong Chrome: %w", focusErr)
				}
			}
			continue
		}
		if wasWaiting {
			progress.status("Đang chờ Gemini trả ảnh…")
			if hideErr := tab.setVisible(ctx, false); hideErr != nil {
				progress.status("Đang chờ ảnh. Chưa ẩn được Chrome, bạn có thể bấm Ẩn Chrome.")
			}
		}
		if state.HistoryPath != "" || returned {
			continue
		}
		im, err := replyImage(state.Turns, marker)
		if err != nil {
			return nil, err
		}
		if im.Key == "" {
			if state.ProviderNotice != "" && !state.Busy {
				return nil, errors.New(state.ProviderNotice)
			}
			continue
		}
		progress.status("Đang lấy ảnh…")
		if im.Width >= 2048 && im.Height >= 2048 {
			return tab.StudioImage(ctx, im.Key)
		}
		data, downloadErr := tab.DownloadImage(ctx, im.Key, func(b []byte) bool {
			cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
			return e == nil && cfg.Width > 0 && cfg.Height > 0 && absInt(cfg.Width-cfg.Height)*50 <= cfg.Height
		})
		if len(data) > 0 && downloadErr == nil {
			return data, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return tab.StudioImage(ctx, im.Key)
	}
}
