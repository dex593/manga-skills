package browser

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"geminibridge/internal/chatroute"
	"geminibridge/internal/notice"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	b "github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	c "github.com/chromedp/chromedp"
)

const Gemini = "https://gemini.google.com"

var guid = regexp.MustCompile(`^[a-fA-F0-9]{8}(-[a-fA-F0-9]{4}){3}-[a-fA-F0-9]{12}$`)

type Manager struct {
	mu          sync.Mutex
	app         context.Context
	dir, origin string
	windowPID   int
	afterLogin  bool
	options     Options
	tab         *Tab
	received    func(string, string) error
	apiMode     bool
}
type Tab struct {
	Ctx          context.Context
	cancel       func()
	dead         <-chan struct{}
	origin       string
	location     atomic.Pointer[location]
	frames       chan *page.EventScreencastFrame
	casting      atomic.Bool
	native       atomic.Bool
	window       atomic.Pointer[chromeWindow]
	windowMu     sync.Mutex
	hideOnResume bool
	nativePath   atomic.Pointer[string]
	picking      atomic.Pointer[imageDownload]
	serial       sync.Mutex
	historyMu    sync.Mutex
	editorSeen   bool
	history      chatHistory
	startPath    string
	resumeFile   string
	usageMu      sync.Mutex
	usageCache   *usageEntry
	accountCache *accountEntry
	displayed    atomic.Pointer[displayImage]
	cacheEpoch   atomic.Pointer[string]
	cacheFile    string
	uploadWait   *uploadWait // guarded by serial
	retryLoadAt  time.Time
	retriedLoad  atomic.Bool
	apiMode      bool
	apiMu        sync.Mutex
	api          *apiSession
	apiRetryAt   time.Time
	apiInitError string
}
type location struct {
	URL   string
	Frame cdp.FrameID
}

func New(app context.Context, dir string, options Options, received func(string, string) error) *Manager {
	origin := Gemini
	apiMode := true
	if data, err := os.ReadFile(filepath.Join(dir, "web-source")); err == nil {
		switch string(data) {
		case "gemini":
			apiMode = false
		case "gemini-api", "aistudio":
			apiMode = true
		case "chatgpt":
			origin = ChatGPT
			apiMode = false
		}
	}
	return &Manager{app: app, dir: dir, options: options, origin: origin, received: received, apiMode: apiMode}
}
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.tab != nil {
		m.tab.cancel()
		m.tab = nil
	}
}

// Interactive Chrome owns the profile until its window closes.
func (m *Manager) OpenWindow(signIn bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.windowPID != 0 {
		return nil
	}
	exe, err := FindChrome(m.options.ChromePath)
	if err != nil {
		return err
	}
	root, name, err := m.options.Profile(m.dir)
	if err != nil {
		return err
	}
	destination := pageURL(m.origin, startPath(m.origin))
	if m.tab != nil {
		if path := m.tab.Conversation(); chatPath.MatchString(path) {
			if !signIn {
				destination = pageURL(m.origin, path)
			}
			ctx, finish := m.tab.Request(m.app, 3*time.Second)
			state, readErr := onPage[studioState](ctx, m.origin, studio("read", "", "", ""))
			finish()
			if readErr == nil && (state.Busy || state.HasDraft) {
				return notice.Message("Gemini đang trả lời hoặc còn bản nháp. Hãy hoàn tất trước khi chuyển sang Chrome.")
			}
		}
		m.tab.cancel()
		m.tab = nil
	}
	if signIn && m.origin != ChatGPT {
		destination = "https://accounts.google.com/AccountChooser?continue=" + url.QueryEscape(destination)
	} else if signIn {
		destination = ChatGPT + "/auth/login"
	}
	return m.launchWindow(exe, root, name, destination, signIn)
}

// Caller holds mu until the process and its watcher are registered.
func (m *Manager) launchWindow(exe, root, name, destination string, signIn bool) error {
	cmd := exec.Command(exe, "--user-data-dir="+root, "--profile-directory="+name, "--no-first-run", "--no-default-browser-check", "--disable-background-mode", "--new-window", destination)
	if err := cmd.Start(); err != nil {
		return err
	}
	m.windowPID = cmd.Process.Pid
	m.afterLogin = signIn
	window, closed := context.WithCancel(m.app)
	if signIn {
		origin := m.origin
		go func() {
			if err := watchLoginWindow(window, cmd.Process.Pid, origin, root, false); err != nil && window.Err() == nil {
				slog.Warn("Could not monitor the Chrome sign-in window")
			}
		}()
	}
	go func() {
		if err := cmd.Wait(); err != nil && window.Err() == nil {
			slog.Warn("Chrome exited unexpectedly", "error", err)
		}
		closed()
		m.mu.Lock()
		m.windowPID = 0
		m.mu.Unlock()
	}()
	return nil
}

var ErrWindowOpen = notice.Message("Đóng cửa sổ Chrome của Bridge để quay lại Studio.")

func (m *Manager) FinishLogin() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.windowPID == 0 {
		return nil
	}
	ctx, done := context.WithTimeout(m.app, 6*time.Second)
	defer done()
	root, _, err := m.options.Profile(m.dir)
	if err != nil {
		return err
	}
	if err := watchLoginWindow(ctx, m.windowPID, m.origin, root, true); err != nil {
		return ErrWindowOpen
	}
	return nil
}

func (m *Manager) Get() (*Tab, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.windowPID != 0 {
		return nil, ErrWindowOpen
	}
	if m.tab != nil {
		select {
		case <-m.tab.dead:
			m.tab.cancel()
			m.tab = nil
		default:
			return m.tab, nil
		}
	}
	exe, err := FindChrome(m.options.ChromePath)
	if err != nil {
		return nil, err
	}
	profile, name, err := m.options.Profile(m.dir)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(m.dir, "downloads-")
	if err != nil {
		return nil, err
	}
	alloc, end := c.NewExecAllocator(m.app, c.ExecPath(exe), c.UserDataDir(profile), c.Flag("profile-directory", name),
		c.NoFirstRun, c.NoDefaultBrowserCheck, c.Flag("disable-background-mode", true), c.Flag("start-minimized", true), c.Flag("window-size", "1100,800"),
		c.Flag("disable-backgrounding-occluded-windows", true),
		c.Flag("disable-background-timer-throttling", true), c.Flag("disable-renderer-backgrounding", true), c.Flag("no-sandbox", false))
	ctx, stop := c.NewContext(alloc)
	var workers sync.WaitGroup
	t := &Tab{Ctx: ctx, origin: m.origin, frames: make(chan *page.EventScreencastFrame, 8), apiMode: m.apiMode}
	profileKey := sha256.Sum256([]byte(filepath.Join(profile, name)))
	resumeFile := filepath.Join(m.dir, fmt.Sprintf("last-chat-%x.txt", profileKey[:8]))
	if m.origin == AIStudio {
		resumeFile += ".aistudio"
	} else if m.origin == ChatGPT {
		resumeFile += ".chatgpt"
	} else if m.apiMode {
		resumeFile += ".gemini-api"
	}
	t.resumeFile = resumeFile
	t.cacheFile = resumeFile + ".draft"
	if b, e := os.ReadFile(t.cacheFile); e == nil && len(b) == 26 {
		id := string(b)
		t.cacheEpoch.Store(&id)
	} else {
		t.resetCacheEpoch()
	}
	t.cancel = func() {
		t.historyMu.Lock()
		path := t.Conversation()
		if t.history.path != "" && (path == "" || chatroute.Named(t.history.path, chatroute.Normalize(path))) {
			path = t.history.path
		}
		if chatPath.MatchString(path) {
			saveState(resumeFile, []byte(path))
		}
		t.historyMu.Unlock()
		if ctx.Err() == nil && t.dead != nil {
			grace, finish := context.WithTimeout(ctx, 5*time.Second)
			if err := c.Cancel(grace); err != nil && ctx.Err() == nil {
				slog.Debug("Chrome did not confirm shutdown")
			}
			finish()
		}
		stop()
		end()
		workers.Wait()
		if err := os.RemoveAll(dir); err != nil {
			slog.Warn("Could not remove temporary Chrome downloads", "error", err)
		}
	}
	ready, done := context.WithTimeout(ctx, 25*time.Second)
	defer done()
	fail := func(err error) (*Tab, error) { t.cancel(); return nil, err }
	// The first call owns the Chrome lifetime. Bound startup without making a request own it.
	startup := time.AfterFunc(25*time.Second, stop)
	err = c.Do(ctx)
	startup.Stop()
	if err != nil {
		return fail(err)
	}
	if err = t.Watch(ready, false); err != nil {
		return fail(err)
	}
	// Gemini can defer its second response when the chat tab loses focus after Send.
	if _, err = c.Call(ready, emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{Enabled: true}); err != nil {
		return fail(err)
	}
	dead, err := c.Detached(ctx)
	if err != nil {
		return fail(err)
	}
	t.dead = dead
	stopped := make(chan *location, 1)
	var children sync.Map
	workers.Go(func() {
		for {
			select {
			case <-ctx.Done():
				return
			case pending := <-stopped:
				tree, e := c.Call(ctx, page.GetFrameTree, cdp.Empty{})
				if e == nil && tree.FrameTree != nil && tree.FrameTree.Frame.ID == pending.Frame {
					t.location.CompareAndSwap(pending, &location{URL: tree.FrameTree.Frame.URL, Frame: pending.Frame})
				}
			}
		}
	})
	err = c.Listen(ctx, func(ev any) {
		switch e := ev.(type) {
		case *page.EventFrameNavigated:
			if e.Frame != nil && e.Frame.ParentID == "" {
				children.Clear()
				t.location.Store(&location{e.Frame.URL, e.Frame.ID})
			} else if e.Frame != nil {
				children.Store(e.Frame.ID, true)
			}
		case *page.EventFrameAttached:
			children.Store(e.FrameID, true)
		case *page.EventFrameDetached:
			// Gemini can remove its temporary download iframe before Chrome announces the file.
			children.Store(e.FrameID, false)
			time.AfterFunc(3*time.Second, func() { children.CompareAndDelete(e.FrameID, false) })
		case *page.EventNavigatedWithinDocument:
			if l := t.location.Load(); l != nil && l.Frame == e.FrameID {
				t.location.Store(&location{e.URL, e.FrameID})
			}
		case *page.EventFrameStartedLoading:
			if l := t.location.Load(); l != nil && l.Frame == e.FrameID {
				// A same-document navigation can follow this event without FrameNavigated.
				t.location.Store(&location{Frame: e.FrameID})
			}
		case *page.EventFrameStoppedLoading:
			if l := t.location.Load(); l != nil && l.Frame == e.FrameID && l.URL == "" {
				select {
				case stopped <- l:
				default:
				}
			}
		case *page.EventScreencastFrame:
			if !t.Allowed() || t.Native() {
				e.Data = nil
			}
			select {
			case t.frames <- e:
			default:
			}
		}
	})
	if err != nil {
		return fail(err)
	}
	events := make(chan download, 64)
	err = c.ListenBrowser(ctx, func(ev any) {
		var item download
		switch e := ev.(type) {
		case *b.EventDownloadWillBegin:
			l := t.location.Load()
			_, child := children.Load(e.FrameID)
			u, _ := url.Parse(e.URL)
			opaqueImage := strings.HasPrefix(e.URL, "blob:null/") && strings.HasPrefix(e.SuggestedFilename, "Gemini_Generated_Image_")
			media := opaqueImage || strings.HasPrefix(e.URL, "blob:"+t.origin+"/") || t.allowed(e.URL) || u != nil && u.Scheme == "https" && u.User == nil && strings.HasSuffix(u.Hostname(), ".googleusercontent.com")
			item = download{id: e.GUID, start: true, allow: l != nil && t.allowed(l.URL) && (l.Frame == e.FrameID || child && media)}
			item.owner = t.CacheOwner(t.Conversation())
			item.epoch = t.cacheEpoch.Load()
			request := t.picking.Load()
			if request != nil && t.Conversation() == request.chat && (item.allow || opaqueImage) {
				item.allow = true
				item.request = request
			}
		case *b.EventDownloadProgress:
			if e.State == "inProgress" && e.ReceivedBytes <= 64<<20 && e.TotalBytes <= 64<<20 {
				return
			}
			item = download{id: e.GUID, state: string(e.State)}
		default:
			return
		}
		select {
		case events <- item:
		default:
		}
	})
	if err != nil {
		return fail(err)
	}
	workers.Go(func() { m.downloads(t, dir, events) })
	_, err = c.CallBrowser(ready, b.SetDownloadBehavior, b.SetDownloadBehaviorParams{Behavior: "allowAndName", DownloadPath: dir, EventsEnabled: new(true)})
	if err == nil {
		path := startPath(m.origin)
		if previous, e := os.ReadFile(resumeFile); !m.afterLogin && e == nil && chatPath.Match(previous) {
			path = string(previous)
		}
		t.startPath = path
		_, err = c.Call(ready, page.Navigate, page.NavigateParams{URL: pageURL(m.origin, path)})
	}
	if err != nil {
		return fail(err)
	}
	t.retryLoadAt = time.Now().Add(12 * time.Second)
	m.afterLogin = false
	m.tab = t
	return t, nil
}
func (t *Tab) allowed(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.User == nil && u.Scheme+"://"+u.Host == t.origin
}
func (t *Tab) Allowed() bool { l := t.location.Load(); return l != nil && t.allowed(l.URL) }
func (t *Tab) Conversation() string {
	if t.apiMode {
		t.apiMu.Lock()
		defer t.apiMu.Unlock()
		if t.api != nil {
			return t.api.Path
		}
	}
	return t.browserPath()
}
func (t *Tab) browserPath() string {
	l := t.location.Load()
	if l != nil && t.allowed(l.URL) {
		u, _ := url.Parse(l.URL)
		return u.EscapedPath()
	}
	return ""
}
func (t *Tab) Request(parent context.Context, timeout time.Duration) (context.Context, func()) {
	ctx, cancel := context.WithTimeout(t.Ctx, timeout)
	off := context.AfterFunc(parent, cancel)
	return ctx, func() { off(); cancel() }
}

// A cache write must never cause a completed browser operation to be repeated.
func saveState(path string, data []byte) {
	if path == "" {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		slog.Warn("Could not write temporary browser state", "error", err)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		slog.Warn("Could not persist browser state", "error", err)
		if removeErr := os.Remove(tmp); removeErr != nil && !os.IsNotExist(removeErr) {
			slog.Warn("Could not remove temporary browser state", "error", removeErr)
		}
	}
}

// The /app landing page is reused by many chats. Give each new draft its own cache.
func (t *Tab) resetCacheEpoch() {
	id := rand.Text()
	t.cacheEpoch.Store(&id)
	saveState(t.cacheFile, []byte(id))
}

func (t *Tab) CacheOwner(path string) string {
	if !chatPath.MatchString(path) {
		return ""
	}
	path = chatroute.Normalize(path)
	epoch := t.cacheEpoch.Load()
	if epoch == nil {
		id := rand.Text()
		t.cacheEpoch.CompareAndSwap(nil, &id)
		epoch = t.cacheEpoch.Load()
	}
	if path == chatroute.Home(path) {
		return path + "#" + *epoch
	}
	return path
}

type download struct {
	id, state    string
	start, allow bool
	request      *imageDownload
	owner        string
	epoch        *string
}

func (m *Manager) downloads(t *Tab, dir string, events <-chan download) {
	active := make(map[string]download)
	for {
		select {
		case <-t.Ctx.Done():
			return
		case e := <-events:
			if !guid.MatchString(e.id) {
				continue
			}
			if e.start && e.allow && len(active) < 4 {
				active[e.id] = e
				continue
			}
			path := filepath.Join(dir, e.id)
			if e.state == "completed" {
				if started, ok := active[e.id]; ok {
					req := started.request
					if req == nil && m.received != nil {
						t.serial.Lock()
						if started.owner != "" && started.epoch == t.cacheEpoch.Load() {
							if err := m.received(path, started.owner); err != nil {
								slog.Warn("Afang tool chưa lưu được ảnh tải từ Gemini. Kiểm tra dung lượng trống và giới hạn ảnh trong panel.", "chi_tiet", err.Error())
							}
						}
						t.serial.Unlock()
					}
					if req != nil && t.picking.Load() == req {
						if st, err := os.Stat(path); err == nil && st.Mode().IsRegular() && st.Size() <= 64<<20 {
							if data, err := os.ReadFile(path); err == nil {
								select {
								case req.data <- data:
								default:
								}
							}
						}
					}
				}
				if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
					slog.Warn("Could not remove a temporary download", "error", err)
				}
			} else if e.state != "canceled" {
				ctx, cancel := context.WithTimeout(t.Ctx, 5*time.Second)
				if _, err := c.CallBrowser(ctx, b.CancelDownload, b.CancelDownloadParams{GUID: e.id}); err != nil && ctx.Err() == nil {
					slog.Debug("Chrome did not confirm download cancellation")
				}
				cancel()
			}
			delete(active, e.id)
		}
	}
}
func (t *Tab) Native() bool { return t.native.Load() }

// Change the window of this target in place so an in-flight edit stays attached.
func (t *Tab) Watch(ctx context.Context, show bool) error {
	t.windowMu.Lock()
	defer t.windowMu.Unlock()
	win, err := t.watchWindow(ctx)
	if err != nil {
		return err
	}
	if err := win.show(show); err != nil || !show {
		return err
	}
	_, err = c.Call(ctx, emulation.ClearDeviceMetricsOverride, cdp.Empty{})
	return err
}
func (t *Tab) PageState() string {
	if t.Allowed() {
		return "gemini"
	}
	if t.signingIn() {
		return "signin"
	}
	return "loading"
}
func (t *Tab) signingIn() bool {
	l := t.location.Load()
	if l == nil {
		return false
	}
	u, err := url.Parse(l.URL)
	return err == nil && u.User == nil && u.Scheme == "https" && (u.Host == "accounts.google.com" ||
		t.origin == ChatGPT && (u.Host == "auth.openai.com" || u.Host == "auth0.openai.com"))
}
func (t *Tab) nativeWindow(ctx context.Context) error {
	t.serial.Lock()
	defer t.serial.Unlock()
	if !t.Native() {
		t.hideOnResume = !t.window.Load().visible()
	}
	if err := t.Watch(ctx, true); err != nil {
		return err
	}
	t.native.Store(true)
	path := t.Conversation()
	t.nativePath.Store(&path)
	win, err := c.Call(ctx, b.GetWindowForTarget, b.GetWindowForTargetParams{})
	if err != nil {
		return err
	}
	if win.Bounds.WindowState == b.WindowStateMinimized || win.Bounds.WindowState == b.WindowStateFullscreen {
		if _, err = c.Call(ctx, b.SetWindowBounds, b.SetWindowBoundsParams{WindowID: win.WindowID, Bounds: &b.Bounds{WindowState: b.WindowStateNormal}}); err != nil {
			return err
		}
	}
	if _, err = c.Call(ctx, b.SetWindowBounds, b.SetWindowBoundsParams{WindowID: win.WindowID, Bounds: &b.Bounds{WindowState: b.WindowStateMaximized}}); err != nil {
		return err
	}
	_, err = c.Call(ctx, page.BringToFront, cdp.Empty{})
	return err
}
func (t *Tab) Resume(ctx context.Context, view View) error {
	t.serial.Lock()
	defer t.serial.Unlock()
	if !t.Allowed() {
		if t.signingIn() {
			return notice.Message("Hoàn tất đăng nhập trong Chrome trước khi quay lại panel.")
		}
		return notice.Message("Gemini đang chuyển trang. Hãy thử lại khi cuộc trò chuyện đã mở.")
	}
	if err := t.Resize(ctx, view); err != nil {
		return err
	}
	if t.hideOnResume {
		if err := t.Watch(ctx, false); err != nil {
			return err
		}
	}
	t.native.Store(false)
	return nil
}
func (t *Tab) NewChat(ctx context.Context, from string) (string, error) {
	t.serial.Lock()
	defer t.serial.Unlock()
	path := t.Conversation()
	if !chatPath.MatchString(path) || (from != "" && from != path) {
		return "", notice.Message("Cuộc trò chuyện đã thay đổi.")
	}
	if t.apiMode {
		if err := t.stopAPI(ctx); err != nil {
			return "", err
		}
	}
	t.historyMu.Lock()
	defer t.historyMu.Unlock()
	home := chatroute.Home(path)
	browserPath := t.browserPath()
	_, err := onPage[bool](ctx, t.origin, studio("discardDraft", "", "", browserPath))
	if err != nil {
		return "", err
	}
	t.history = chatHistory{}
	opened, err := onPage[bool](ctx, t.origin, studio("newChat", "", "", browserPath))
	if err != nil {
		return "", err
	}
	if !opened {
		if err := c.Do(ctx, c.Navigate(pageURL(t.origin, home))); err != nil {
			return "", err
		}
	}
	check := "location.origin===" + js(t.origin) + " && (()=>{" + attachmentState +
		studio("newChatReady", "", "", home) + "})()"
	_, err = c.Run(ctx, c.Poll[bool](check, c.WithPollingInterval(100*time.Millisecond)))
	if err == nil {
		if t.apiMode {
			t.apiMu.Lock()
			if a := t.api; a != nil {
				a.apiChat = apiChat{Path: home, Email: a.Email, Metadata: []string{"", "", ""}}
				a.files = nil
				a.notice = ""
			}
			t.apiMu.Unlock()
			if err := os.Remove(t.resumeFile + ".api.json"); err != nil && !os.IsNotExist(err) {
				slog.Warn("Could not remove saved API conversation", "error", err)
			}
		}
		t.rememberPath(home)
		t.resetCacheEpoch()
		t.displayed.Store(nil)
	}
	return home, err
}

func (t *Tab) Navigate(ctx context.Context, action string) error {
	switch action {
	case "watch", "unwatch":
		return t.Watch(ctx, action == "watch")
	case "focus":
		return t.nativeWindow(ctx)
	case "new":
		_, err := t.NewChat(ctx, "")
		return err
	}
	if !t.Allowed() {
		return errors.New("sign in or finish verification in the dedicated Chrome window")
	}
	switch action {
	case "reload":
		_, err := c.Call(ctx, page.Reload, page.ReloadParams{})
		return err
	case "back", "forward":
		t.historyMu.Lock()
		defer t.historyMu.Unlock()
		h, err := c.Call(ctx, page.GetNavigationHistory, cdp.Empty{})
		if err != nil {
			return err
		}
		i := h.CurrentIndex - 1
		if action == "forward" {
			i = h.CurrentIndex + 1
		}
		if i < 0 || int(i) >= len(h.Entries) || !t.allowed(h.Entries[i].URL) {
			return errors.New("no Gemini history entry")
		}
		_, err = c.Call(ctx, page.NavigateToHistoryEntry, page.NavigateToHistoryEntryParams{EntryID: h.Entries[i].ID})
		if err == nil {
			t.history = chatHistory{}
		}
		return err
	}
	return errors.New("unknown navigation command")
}
func (t *Tab) Preset(ctx context.Context, s string) error {
	if strings.TrimSpace(s) == "" || len(s) > 8000 {
		return errors.New("invalid preset")
	}
	return preset(ctx, t.origin, s)
}
