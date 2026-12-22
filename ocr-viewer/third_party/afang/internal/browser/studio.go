package browser

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"geminibridge/internal/chatroute"
	"geminibridge/internal/notice"
	"image/jpeg"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"geminibridge/internal/imageproc"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/cdproto/target"
	c "github.com/chromedp/chromedp"
)

//go:embed studio.js
var studioScript string

var chatPath = chatroute.Chat

const imageInstruction = "Chỉ gửi kết quả là hình ảnh, không kèm theo bất kỳ lời giải thích nào."
const textInstruction = "Chỉ trả lời bằng văn bản, không tạo hình ảnh."

func studio(op, key, text, path string) string {
	return studioInstruction(op, key, text, path, imageInstruction)
}

func studioInstruction(op, key, text, path, instruction string) string {
	return "return (" + strings.TrimSuffix(strings.TrimSpace(studioScript), ";") + ")(" + js(op) + "," + js(key) + "," + js(text) + "," + js(path) + "," + js(instruction) + "," + js([]string{imageInstruction, textInstruction}) + ")"
}

type studioState struct {
	ProviderNotice     string          `json:"providerNotice,omitempty"`
	Provider           string          `json:"provider,omitempty"`
	Watching           bool            `json:"watching"`
	Path               string          `json:"path"`
	DocumentID         string          `json:"documentId,omitempty"`
	Ready              bool            `json:"ready"`
	Busy               bool            `json:"busy"`
	ImagePending       bool            `json:"imagePending"`
	ImageProgress      *float64        `json:"imageProgress,omitempty"`
	HasDraft           bool            `json:"hasDraft"`
	ResumePrompt       string          `json:"resumePrompt,omitempty"`
	ReturnedClearDraft string          `json:"returnedClearDraft,omitempty"`
	CurrentModel       string          `json:"currentModel"`
	UserCount          int             `json:"userCount"`
	ImageCount         int             `json:"imageCount,omitempty"`
	Turns              json.RawMessage `json:"turns"`
	HasTranscript      bool            `json:"hasTranscript,omitempty"`
	HistoryPath        string          `json:"historyPath,omitempty"`
	RestoreFailed      bool            `json:"restoreFailed,omitempty"`
	Email              string          `json:"email"`
	SignedOut          bool            `json:"signedOut"`
	Usage              usageLimits     `json:"usage"`
}

type usageLimits struct {
	Session *float64 `json:"session,omitempty"`
	Week    *float64 `json:"week,omitempty"`
	Loading bool     `json:"loading,omitempty"`
}

// Only retain the current thread. Image entries are keys, never image bytes.
type chatHistory struct {
	path, email, documentID string
	turns                   json.RawMessage
	userCount, imageCount   int
	processing              bool
	missingSince            time.Time
	attempted               time.Time
}

func (h *chatHistory) show(s *studioState) {
	if h.missingSince.IsZero() {
		h.missingSince = time.Now()
	}
	s.HistoryPath, s.Ready = h.path, false
	if h.turns != nil {
		s.Turns = h.turns
	}
	s.UserCount, s.ImageCount = h.userCount, h.imageCount
	s.RestoreFailed = time.Since(h.missingSince) > 12*time.Second
	s.Busy = s.Busy || (h.processing && !s.RestoreFailed)
}

func (h *chatHistory) lastUserText() string {
	var turns []struct{ Role, Text string }
	if json.Unmarshal(h.turns, &turns) != nil {
		return ""
	}
	for i := len(turns) - 1; i >= 0; i-- {
		if turns[i].Role == "user" {
			return strings.TrimSpace(turns[i].Text)
		}
	}
	return ""
}

func (t *Tab) rememberPath(path string) {
	if path == t.startPath {
		return
	}
	saveState(t.resumeFile, []byte(path))
	t.startPath = path
}

func (t *Tab) reconcileHistory(ctx context.Context, s *studioState) {
	h := &t.history
	path := chatroute.Normalize(s.Path)
	if s.SignedOut || (s.Email != "" && h.email != "" && !strings.EqualFold(s.Email, h.email)) {
		*h = chatHistory{}
		t.rememberPath(startPath(t.origin))
		if s.SignedOut {
			return
		}
	}
	if !chatPath.MatchString(path) {
		return
	}
	home := chatroute.Home(path)
	sameDocument := h.documentID != "" && h.documentID == s.DocumentID
	sameAccount := h.email != "" && strings.EqualFold(h.email, s.Email)
	if path == home && chatroute.Named(h.path, home) {
		// Gemini updates the URL and the transcript in separate steps during generation.
		if t.Native() || (s.HasDraft && !sameDocument && !h.processing && !s.HasTranscript && (s.ResumePrompt == "" || h.lastUserText() != strings.TrimSpace(s.ResumePrompt))) {
			*h = chatHistory{}
			t.rememberPath(home)
			return
		}
		if sameAccount || sameDocument {
			t.restoreHistory(ctx, s)
		}
		return
	}
	sameDraft := h.path == home && (sameAccount || sameDocument)
	if h.path != path && !sameDraft {
		*h = chatHistory{}
	}
	if path != home {
		t.rememberPath(path)
	}
	h.path = path
	// A returned Clear text prompt is back in the live editor. Its provisional turn is no longer in the transcript.
	partial := s.UserCount < h.userCount && (sameDocument || s.Busy || s.ImagePending || !s.Ready)
	if partial && s.ReturnedClearDraft != "" && strings.HasPrefix(h.lastUserText(), s.ReturnedClearDraft+"\n") {
		partial = false
	}
	if h.turns != nil && (!s.HasTranscript || partial) {
		if sameDocument || sameAccount || (path != home && !h.attempted.IsZero() && time.Since(h.attempted) < 15*time.Second) {
			h.show(s)
		}
		return
	}
	if s.Email != "" {
		h.email = s.Email
	}
	h.documentID = s.DocumentID
	if s.HasTranscript {
		if h.turns == nil || s.ImageCount != h.imageCount {
			slog.Info("Đã đọc nội dung cuộc trò chuyện Gemini.", "user_turns", s.UserCount, "images", s.ImageCount, "named_chat", path != home)
		}
		h.turns, h.userCount, h.imageCount, h.processing = s.Turns, s.UserCount, s.ImageCount, s.Busy || s.ImagePending
		h.missingSince = time.Time{}
		if time.Since(h.attempted) > 30*time.Second {
			h.attempted = time.Time{}
		}
	}
}

func (t *Tab) restoreHistory(ctx context.Context, s *studioState) {
	h := &t.history
	canRestore := s.Ready && !s.Busy && !s.ImagePending && !s.HasTranscript && !s.HasDraft && s.UserCount == 0 && h.attempted.IsZero()
	identity := s.Email
	if identity == "" {
		identity = s.DocumentID
	}
	h.show(s)
	if canRestore && t.serial.TryLock() {
		defer t.serial.Unlock()
		if t.Conversation() != s.Path {
			return
		}
		ok, err := onPage[bool](ctx, t.origin, attachmentState+"if(tiles().length)return false;"+studio("restore", h.path, identity, s.Path))
		if ok || err != nil {
			h.attempted = time.Now()
		}
		if ok {
			slog.Info("Gemini vừa quay về trang chủ. Bridge đang mở lại cuộc trò chuyện đang dùng.")
		}
		s.RestoreFailed = err != nil
	}
}

type usageEntry struct {
	email, path string
	next        time.Time
	limits      usageLimits
}

func (t *Tab) Studio(ctx context.Context) (studioState, error) {
	if t.apiMode && t.Allowed() {
		return t.apiRead(ctx)
	}
	t.historyMu.Lock()
	defer t.historyMu.Unlock()
	if !t.Allowed() {
		// A missed or coalesced navigation event must not leave a healthy page marked as loading.
		previous := t.location.Load()
		tree, err := c.Call(ctx, page.GetFrameTree, cdp.Empty{})
		if err != nil {
			return studioState{}, err
		}
		if tree.FrameTree != nil {
			frame := tree.FrameTree.Frame
			t.location.CompareAndSwap(previous, &location{URL: frame.URL, Frame: frame.ID})
			if (frame.URL == "about:blank" || strings.HasPrefix(frame.URL, "chrome-error://")) && time.Now().After(t.retryLoadAt) {
				if t.retriedLoad.CompareAndSwap(false, true) {
					path := t.startPath
					if t.history.path != "" {
						path = t.history.path
					}
					_, err = c.Call(ctx, page.Navigate, page.NavigateParams{URL: pageURL(t.origin, path)})
					if err != nil {
						return studioState{}, err
					}
				} else {
					return studioState{}, notice.Message("Chrome chưa tải được Gemini. Kiểm tra mạng rồi chọn Kết nối lại.")
				}
			}
		}
		if !t.Allowed() {
			s := studioState{Turns: json.RawMessage(`[]`), SignedOut: t.signingIn()}
			loc := t.location.Load()
			external := loc != nil && loc.URL != "" && loc.URL != "about:blank" && !strings.HasPrefix(loc.URL, "chrome-error://")
			if s.SignedOut || external {
				t.history = chatHistory{}
				t.rememberPath(startPath(t.origin))
			} else if t.history.turns != nil {
				t.history.show(&s)
			}
			return s, nil
		}
	}
	s, err := onPage[studioState](ctx, t.origin, studio("read", "", "", ""))
	if err == nil {
		s.Watching = t.window.Load().visible()
		t.reconcileHistory(ctx, &s)
		if s.Ready && !t.editorSeen {
			t.editorSeen = true
			slog.Info("Ô soạn Gemini đã sẵn sàng.")
		}
	}
	if err == nil && t.origin != AIStudio && t.origin != ChatGPT && s.Email != "" && strings.Contains(s.Path, "/app") && chatPath.MatchString(s.Path) {
		s.Usage = t.usage(s.Email, s.Path[:strings.Index(s.Path, "/app")]+"/usage")
	}
	if err == nil && t.origin == ChatGPT {
		s.Email = t.accountEmail(s.DocumentID, s.SignedOut)
	}
	return s, err
}

type accountEntry struct {
	documentID, email string
	next              time.Time
}

// ChatGPT's profile menu omits the email. Read settings without navigating the chat.
func (t *Tab) accountEmail(documentID string, signedOut bool) string {
	t.usageMu.Lock()
	defer t.usageMu.Unlock()
	if signedOut || documentID == "" {
		t.accountCache = nil
		return ""
	}
	entry := t.accountCache
	if entry != nil && entry.documentID == documentID && time.Now().Before(entry.next) {
		return entry.email
	}
	entry = &accountEntry{documentID: documentID, next: time.Now().Add(time.Minute)}
	if old := t.accountCache; old != nil && old.documentID == documentID {
		entry.email = old.email
	}
	t.accountCache = entry
	go func() {
		email := t.readAccountEmail()
		t.usageMu.Lock()
		entry.email = email
		t.usageMu.Unlock()
	}()
	return entry.email
}

func (t *Tab) readAccountEmail() string {
	ctx, cancel := context.WithTimeout(t.Ctx, 15*time.Second)
	defer cancel()
	info, err := c.CallBrowser(ctx, target.CreateTarget, target.CreateTargetParams{
		URL: t.origin + "/settings/account", Hidden: new(true), Background: new(true),
	})
	if err != nil {
		return ""
	}
	accountTab, closeTab := c.NewContext(ctx, c.WithTargetID(info.TargetID))
	defer closeTab()
	expr := "location.origin === " + js(t.origin) + " && (()=>{" + studio("account", "", "", "") + "})()"
	email, _ := c.Run(accountTab, c.Poll[string](expr, c.WithPollingInterval(300*time.Millisecond), c.WithPollingTimeout(10*time.Second)))
	return email
}

// Reading the usage page must never navigate or delay the user’s conversation.
func (t *Tab) usage(email, path string) usageLimits {
	t.usageMu.Lock()
	defer t.usageMu.Unlock()
	entry := t.usageCache
	if entry != nil && entry.email == email && entry.path == path && time.Now().Before(entry.next) {
		return entry.limits
	}
	entry = &usageEntry{email: email, path: path, next: time.Now().Add(time.Minute), limits: usageLimits{Loading: true}}
	if old := t.usageCache; old != nil && old.email == email && old.path == path {
		entry.limits = old.limits
	}
	t.usageCache = entry
	go func() {
		limits := t.readUsage(email, path)
		t.usageMu.Lock()
		entry.limits = limits
		t.usageMu.Unlock()
	}()
	return entry.limits
}

func (t *Tab) readUsage(email, path string) usageLimits {
	ctx, cancel := context.WithTimeout(t.Ctx, 15*time.Second)
	defer cancel()
	pageInfo, err := c.CallBrowser(ctx, target.CreateTarget, target.CreateTargetParams{
		URL: t.origin + path + "?hl=en", Hidden: new(true), Background: new(true),
	})
	if err != nil {
		return usageLimits{}
	}
	usageTab, closeTab := c.NewContext(ctx, c.WithTargetID(pageInfo.TargetID))
	defer closeTab()
	expr := "location.origin === " + js(t.origin) + " && (()=>{" + studio("usage", email, "", "") + "})()"
	limits, _ := c.Run(usageTab, c.Poll[usageLimits](expr, c.WithPollingInterval(300*time.Millisecond), c.WithPollingTimeout(10*time.Second)))
	return limits
}

// Keep the full delay after each pending result, even when Chrome is slow.
func retryDelay(ctx context.Context, delay time.Duration) func() error {
	var timer *time.Timer
	return func() error {
		if timer == nil {
			timer = time.NewTimer(delay)
		} else {
			timer.Reset(delay)
		}
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
			return nil
		}
	}
}

func (t *Tab) Models(ctx context.Context, operation, key, path string) (json.RawMessage, error) {
	t.serial.Lock()
	defer t.serial.Unlock()
	if t.apiMode {
		return t.apiModels(ctx, operation, key, path)
	}
	if !chatPath.MatchString(path) || ((operation == "model" || key != "") && !guid.MatchString(key)) {
		return nil, errors.New("invalid model selection")
	}
	wait := retryDelay(ctx, 100*time.Millisecond)
	for range 20 {
		value, err := onPage[json.RawMessage](ctx, t.origin, studio(operation, key, "", path))
		pending := operation == "models" && string(value) == "[]" || operation == "model" && string(value) == "false"
		if err != nil || !pending {
			return value, err
		}
		if err := wait(); err != nil {
			return nil, err
		}
	}
	_, _ = onPage[bool](ctx, t.origin, studio("closeModels", "", "", path))
	return nil, notice.Message("Gemini chưa hiển thị danh sách model.")
}

func (t *Tab) Regenerate(ctx context.Context, path, key string) error {
	t.serial.Lock()
	defer t.serial.Unlock()
	if t.apiMode {
		return t.apiRegenerate(ctx, path, key)
	}
	if !chatPath.MatchString(path) || !guid.MatchString(key) {
		return notice.Message("Phản hồi không hợp lệ.")
	}
	menu, err := onPage[bool](ctx, t.origin, studio("regenerate", key, "", path))
	if err != nil {
		return err
	}
	// Some accounts open a retry menu. Others start generating on the first click.
	attempts := 12
	if menu {
		attempts = 40
	}
	wait := retryDelay(ctx, 100*time.Millisecond)
	for range attempts {
		done, err := onPage[bool](ctx, t.origin, studio("retryMenu", key, "", path))
		if done || err != nil {
			return err
		}
		if err := wait(); err != nil {
			return err
		}
	}
	if menu {
		return notice.Message("Gemini chưa mở menu Thử lại.")
	}
	return nil
}

type DraftConflict struct{ Key string }

func (*DraftConflict) Error() string {
	return "Gemini đang có một bản nháp khác trong ô soạn."
}

func (t *Tab) SendPrompt(ctx context.Context, path, text, key, format string) error {
	var instruction string
	switch format {
	case "", "image":
		instruction = imageInstruction
	case "text":
		instruction = textInstruction
	case "auto":
	default:
		return notice.Message("Kiểu phản hồi không hợp lệ.")
	}
	return t.sendPrompt(ctx, path, text, key, instruction, 16000)
}

func (t *Tab) SendText(ctx context.Context, path, text, key string) error {
	return t.sendPrompt(ctx, path, text, key, "", 128000)
}

func (t *Tab) sendPrompt(ctx context.Context, path, text, key, instruction string, limit int) error {
	t.serial.Lock()
	defer t.serial.Unlock()
	if !chatPath.MatchString(path) || len(text) > limit || strings.TrimSpace(text) == "" || (key != "" && !guid.MatchString(key)) {
		return notice.Message("Câu lệnh hoặc cuộc trò chuyện không hợp lệ.")
	}
	if t.apiMode {
		return t.apiSend(ctx, path, text, instruction)
	}
	prepared, err := onPage[struct {
		Insert, Conflict string
		Changed          bool
	}](ctx, t.origin, studioInstruction("focus", key, text, path, instruction))
	if err != nil {
		return err
	}
	if prepared.Conflict != "" {
		return &DraftConflict{Key: prepared.Conflict}
	}
	if prepared.Changed {
		return notice.Message("Bản nháp trong Gemini vừa thay đổi. Bấm Gửi để kiểm tra lại.")
	}
	if prepared.Insert != "" {
		if _, err = c.Call(ctx, input.InsertText, input.InsertTextParams{Text: prepared.Insert}); err != nil {
			return err
		}
	}
	wait := retryDelay(ctx, 120*time.Millisecond)
	for range 12 {
		ok, err := onPage[bool](ctx, t.origin, studioInstruction("send", "", text, path, instruction))
		if ok && chatroute.Normalize(path) == chatroute.Home(path) {
			// Keep the first submitted prompt while Gemini assigns its conversation URL.
			t.historyMu.Lock()
			h := &t.history
			if h.documentID != "" && h.turns == nil && (h.path == path || chatroute.Named(h.path, chatroute.Normalize(path))) {
				turns, marshalErr := json.Marshal([]map[string]any{{"role": "user", "userIndex": 1, "text": text, "images": []any{}, "imageRequested": instruction == imageInstruction}})
				if marshalErr != nil {
					slog.Warn("Could not retain the first prompt for this chat")
				} else {
					h.turns, h.userCount, h.processing = turns, 1, true
				}
			}
			t.historyMu.Unlock()
		}
		if err != nil || ok {
			return err
		}
		if err := wait(); err != nil {
			return err
		}
	}
	return notice.Message("Gemini chưa bật nút gửi. Bản nháp vẫn ở Gemini.")
}

type displayImage struct {
	key, src string
	data     []byte
}

func (t *Tab) StudioThumbnail(ctx context.Context, key string) (string, error) {
	var data []byte
	var err error
	if t.apiMode && t.apiHasImage(key) {
		data, err = t.apiImage(ctx, key, "thumb")
	} else {
		if !guid.MatchString(key) {
			return "", errors.New("invalid image")
		}
		thumb, e := onPage[string](ctx, t.origin, studio("thumbnail", key, "", ""))
		if e != nil {
			return "", e
		}
		if strings.HasPrefix(thumb, "data:image/webp;base64,") && len(thumb) < 512<<10 {
			return thumb, nil
		}
		// A cross-origin display image may be readable only from Chrome's resource cache.
		data, err = t.displayImageBytes(ctx, key, true)
	}
	if err != nil {
		return "", err
	}
	img, _, err := imageproc.Decode(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	edge := max(384, w, h)
	small, err := imageproc.Align(img, max(1, w*384/edge), max(1, h*384/edge), "stretch")
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err = jpeg.Encode(&buf, small, &jpeg.Options{Quality: 75}); err != nil {
		return "", err
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func (t *Tab) StudioImage(ctx context.Context, key string) ([]byte, error) {
	if t.apiMode && t.apiHasImage(key) {
		return t.apiImage(ctx, key, "source")
	}
	return t.displayImageBytes(ctx, key, false)
}

func (t *Tab) displayImageBytes(ctx context.Context, key string, cacheOnly bool) ([]byte, error) {
	if !guid.MatchString(key) {
		return nil, errors.New("invalid image")
	}
	loc := t.location.Load()
	if loc == nil || !t.allowed(loc.URL) {
		return nil, errors.New("open Gemini")
	}
	src, err := onPage[string](ctx, t.origin, studio("source", key, "", ""))
	if err != nil {
		return nil, err
	}
	if t.origin == AIStudio && strings.HasPrefix(src, "data:image/") {
		head, encoded, ok := strings.Cut(src, ",")
		if !ok || (head != "data:image/png;base64" && head != "data:image/jpeg;base64" && head != "data:image/webp;base64") || len(encoded) > base64.StdEncoding.EncodedLen(imageproc.MaxFile) {
			return nil, notice.Message("Định dạng ảnh AI Studio không được hỗ trợ.")
		}
		return base64.StdEncoding.DecodeString(encoded)
	}
	u, err := url.Parse(src)
	googleImage := err == nil && u.User == nil && u.Scheme == "https" && strings.HasSuffix(u.Hostname(), ".googleusercontent.com")
	if err != nil || !t.allowed(src) && !googleImage && !strings.HasPrefix(src, "blob:"+t.origin+"/") {
		return nil, notice.Message("Ảnh này không có nguồn Gemini được hỗ trợ.")
	}
	if cached := t.displayed.Load(); cached != nil && cached.key == key && cached.src == src {
		return cached.data, nil
	}
	remember := func(data []byte) []byte {
		if len(data) <= 8<<20 {
			t.displayed.Store(&displayImage{key, src, data})
		}
		return data
	}
	resource, err := c.Call(ctx, page.GetResourceContent, page.GetResourceContentParams{FrameID: loc.Frame, URL: src})
	if err == nil && resource.Base64encoded && len(resource.Content) > 0 {
		if len(resource.Content) > imageproc.MaxFile {
			return nil, errors.New("image exceeds size limit")
		}
		return remember(resource.Content), nil
	}
	// Blob images may not be present in Chrome's frame resource cache.
	if cacheOnly {
		return nil, errors.New("preview unavailable")
	}
	expr := "(async()=>{if(location.origin!==" + js(t.origin) + ")throw Error('Open Gemini');const url=" + js(src) + ";const r=await fetch(url,{credentials:'same-origin'});if(!r.ok)throw Error('Image unavailable');const b=await r.blob();if(b.size>67108864)throw Error('Image too large');return await new Promise((ok,no)=>{const f=new FileReader();f.onload=()=>ok(f.result.split(',')[1]);f.onerror=no;f.readAsDataURL(b)})})()"
	encoded, err := c.Run(ctx, c.Evaluate[string](expr, c.EvalAwaitPromise))
	if err != nil {
		return nil, notice.Message("Không đọc được ảnh. Dùng nút tải kích thước đầy đủ trong Gemini.")
	}
	if len(encoded) > base64.StdEncoding.EncodedLen(imageproc.MaxFile) {
		return nil, errors.New("image exceeds size limit")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	return remember(data), nil
}

type imageDownload struct {
	chat string
	data chan []byte
}

func (t *Tab) CopyImage(ctx context.Context, key string) ([]byte, error) {
	if t.apiMode && t.apiHasImage(key) {
		return t.apiImage(ctx, key, "original")
	}
	if !guid.MatchString(key) {
		return nil, errors.New("invalid image")
	}
	expr := "(()=>{if(location.origin!==" + js(t.origin) + ")throw Error('Open Gemini');" + studio("copy", key, "", "") + "})()"
	encoded, err := c.Run(ctx, c.Evaluate[string](expr, c.EvalAwaitPromise, func(p *runtime.EvaluateParams) { p.UserGesture = new(true) }))
	if err != nil || encoded == "" {
		return nil, err
	}
	if len(encoded) > base64.StdEncoding.EncodedLen(imageproc.MaxFile) {
		return nil, errors.New("image exceeds size limit")
	}
	return base64.StdEncoding.DecodeString(encoded)
}

func (t *Tab) DownloadImage(ctx context.Context, key string, matches func([]byte) bool) ([]byte, error) {
	if t.apiMode && t.apiHasImage(key) {
		return t.apiImage(ctx, key, "original")
	}
	if !guid.MatchString(key) {
		return nil, errors.New("invalid image")
	}
	req := &imageDownload{t.Conversation(), make(chan []byte, 1)}
	if !t.picking.CompareAndSwap(nil, req) {
		return nil, notice.Message("Đang nhập một ảnh khác.")
	}
	defer t.picking.CompareAndSwap(req, nil)
	expr := "(()=>{if(location.origin!==" + js(t.origin) + ")throw Error('Open Gemini');" + studio("download", key, "", "") + "})()"
	clicked, err := c.Run(ctx, c.Evaluate[bool](expr, c.EvalAwaitPromise, func(p *runtime.EvaluateParams) { p.UserGesture = new(true) }))
	if !clicked || err != nil {
		return nil, err
	}
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
			return nil, nil
		case data := <-req.data:
			if matches(data) {
				return data, nil
			}
		}
	}
}
