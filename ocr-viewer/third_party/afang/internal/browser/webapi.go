package browser

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"geminibridge/internal/chatroute"
	"geminibridge/internal/geminiapi"
	"geminibridge/internal/imageproc"
	"geminibridge/internal/notice"
	"github.com/chromedp/cdproto/network"
	c "github.com/chromedp/chromedp"
)

type apiImage struct {
	Key      string          `json:"key"`
	Width    int             `json:"width"`
	Height   int             `json:"height"`
	URL      string          `json:"url,omitempty"`
	Download json.RawMessage `json:"download,omitempty"`
}
type apiTurn struct {
	ImageRequested bool       `json:"imageRequested,omitempty"`
	Role           string     `json:"role"`
	Text           string     `json:"text"`
	UserIndex      int        `json:"userIndex"`
	TurnKey        string     `json:"turnKey"`
	RetryKey       string     `json:"retryKey,omitempty"`
	Images         []apiImage `json:"images"`
	Error          string     `json:"error,omitempty"`
}
type apiChat struct {
	Path, Email string
	Metadata    []string
	Turns       []apiTurn
}
type apiSession struct {
	apiChat
	client             *geminiapi.Client
	models             []geminiapi.Model
	selected, thinking int
	files              []geminiapi.File
	busy               bool
	cancel             context.CancelFunc
	done               chan struct{}
	notice             string
}

// Caller holds apiMu; persist chat content, never the authenticated HTTP client.
func (t *Tab) saveAPI(a *apiSession) {
	if t.resumeFile == "" {
		return
	}
	data, err := json.Marshal(a.apiChat)
	if err != nil {
		slog.Warn("Could not encode API conversation state")
		return
	}
	saveState(t.resumeFile+".api.json", data)
}

func apiKey() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Read only the chosen Gemini profile; never save or log its cookies.
func (t *Tab) readAPIClient(ctx context.Context, live studioState) (*geminiapi.Client, error) {
	if live.SignedOut || !live.Ready || live.Email == "" {
		return nil, notice.Message("Hãy đăng nhập Gemini trong Chrome của plugin để dùng Web API.")
	}
	session, e := onPage[geminiapi.Session](ctx, Gemini, `const d=window.WIZ_global_data||{};return {Token:d.SNlM0e||"",Build:d.cfb2h||"",SID:d.FdrFJe||"",Language:d.hl||document.documentElement.lang||"en",PushID:d.qKIAYe||"",UserAgent:navigator.userAgent}`)
	if e != nil {
		return nil, notice.Message("Chưa đọc được phiên Gemini Web API. Hãy chờ trang Gemini tải xong.")
	}
	session.Home = chatroute.Home(live.Path)
	cookies, e := c.Call(ctx, network.GetCookies, network.GetCookiesParams{URLs: []string{Gemini + session.Home}})
	if e != nil {
		return nil, notice.Message("Không đọc được phiên đăng nhập Gemini của Chrome.")
	}
	var values []*http.Cookie
	for _, cookie := range cookies.Cookies {
		values = append(values, &http.Cookie{Name: cookie.Name, Value: cookie.Value, Domain: cookie.Domain, Path: cookie.Path, Secure: cookie.Secure, HttpOnly: cookie.HTTPOnly})
	}
	return geminiapi.New(session, values)
}

// Caller holds apiMu.
func (t *Tab) initAPI(live studioState) (*apiSession, error) {
	if a := t.api; a != nil {
		if live.SignedOut || (live.Email != "" && a.Email != live.Email) {
			return nil, notice.Message("Tài khoản Gemini đã đổi. Chọn Kết nối lại trước khi dùng Web API.")
		}
		return a, nil
	}
	if time.Now().Before(t.apiRetryAt) {
		return nil, errors.New(t.apiInitError)
	}
	// A panel refresh can cancel its read request while the shared session initializes.
	ctx, cancel := context.WithTimeout(t.Ctx, 20*time.Second)
	defer cancel()
	client, e := t.readAPIClient(ctx, live)
	if e != nil {
		return nil, e
	}
	models, e := client.Models(ctx)
	if e != nil {
		t.apiRetryAt, t.apiInitError = time.Now().Add(15*time.Second), e.Error()
		return nil, e
	}
	a := &apiSession{apiChat: apiChat{Path: live.Path, Email: live.Email, Metadata: []string{"", "", ""}}, client: client, models: models, selected: defaultAPIModel(models), thinking: 2}
	if len(live.Turns) > 0 && json.Unmarshal(live.Turns, &a.Turns) != nil {
		a.Turns = nil
		slog.Warn("Could not restore the current chat transcript")
	}
	home := chatroute.Home(live.Path)
	if chatroute.Named(a.Path, home) {
		a.Metadata[0] = "c_" + strings.TrimPrefix(a.Path, home+"/")
	}
	if data, e := os.ReadFile(t.resumeFile + ".api.json"); e == nil && len(data) < 8<<20 {
		var saved apiChat
		if json.Unmarshal(data, &saved) == nil && saved.Email == a.Email && saved.Path == a.Path && len(saved.Metadata) == 3 {
			a.apiChat = saved
		}
	}
	for i := range a.Turns {
		turn := &a.Turns[i]
		if len(turn.Images) > 0 {
			turn.Text = geminiapi.CleanImageText(turn.Text)
		}
		for j := range turn.Images {
			im := &turn.Images[j]
			if !imageproc.ValidSize(im.Width, im.Height) {
				im.Width, im.Height = 0, 0
			}
		}
	}
	t.api = a
	return a, nil
}

func (t *Tab) apiLive(ctx context.Context) (studioState, error) {
	return onPage[studioState](ctx, Gemini, studio("read", "", "", ""))
}
func (t *Tab) apiRead(ctx context.Context) (studioState, error) {
	live, e := t.apiLive(ctx)
	if e != nil {
		return live, e
	}
	t.apiMu.Lock()
	defer t.apiMu.Unlock()
	a, e := t.initAPI(live)
	if e != nil {
		live.ProviderNotice = e.Error()
		live.Ready = false
		return live, nil
	}
	// A completed API chat follows deliberate navigation in Chrome; a running turn keeps its own identity.
	if !a.busy && live.Path != a.Path && live.Path != chatroute.Home(a.Path) && len(a.files) == 0 {
		t.api = nil
		a, e = t.initAPI(live)
		if e != nil {
			return live, e
		}
	}
	state := live
	state.Ready = true
	state.Path, state.Email, state.Busy, state.ImagePending = a.Path, a.Email, a.busy, false
	state.HasDraft = len(a.files) > 0
	state.ProviderNotice = a.notice
	state.CurrentModel = a.models[a.selected].Name + " · " + apiThinkingName(a.thinking)
	turns := append([]apiTurn(nil), a.Turns...)
	for i := range turns {
		turns[i].Images = append([]apiImage{}, turns[i].Images...)
		for j := range turns[i].Images {
			turns[i].Images[j].Download = nil
		}
	}
	state.Turns, e = json.Marshal(turns)
	if e != nil {
		return live, fmt.Errorf("encode API chat turns: %w", e)
	}
	if len(a.Turns) == 0 {
		state.Turns = json.RawMessage(`[]`)
	}
	state.UserCount, state.ImageCount = 0, 0
	for _, turn := range a.Turns {
		if turn.Role == "user" {
			state.UserCount++
			state.ImagePending = a.busy && turn.ImageRequested
		}
		state.ImageCount += len(turn.Images)
	}
	state.HasTranscript = len(a.Turns) > 0
	state.Watching = t.window.Load().visible()
	return state, nil
}
func apiThinkingName(n int) string {
	switch n {
	case 2:
		return "Tư duy cao"
	case 4:
		return "Tư duy vừa"
	default:
		return "Tư duy thấp"
	}
}
func (t *Tab) apiHasImage(key string) bool {
	t.apiMu.Lock()
	defer t.apiMu.Unlock()
	if t.api != nil {
		for _, turn := range t.api.Turns {
			for _, im := range turn.Images {
				if im.Key == key && im.URL != "" {
					return true
				}
			}
		}
	}
	return false
}

func (t *Tab) apiModels(ctx context.Context, op, key, path string) (json.RawMessage, error) {
	live, e := t.apiLive(ctx)
	if e != nil {
		return nil, e
	}
	t.apiMu.Lock()
	defer t.apiMu.Unlock()
	a, e := t.initAPI(live)
	if e != nil {
		return nil, e
	}
	if path != a.Path || a.busy {
		return nil, notice.Message("Hãy đợi lượt Gemini hiện tại hoàn tất trước khi đổi model.")
	}
	if op == "closeModels" {
		return json.RawMessage(`true`), nil
	}
	if op == "model" {
		var model, thinking int
		if _, e = fmt.Sscanf(key, "api-%d-%d", &model, &thinking); e != nil || model < 0 || model >= len(a.models) || (thinking != 1 && thinking != 2 && thinking != 4) {
			return nil, notice.Message("Lựa chọn model Gemini Web API không hợp lệ.")
		}
		a.selected, a.thinking = model, thinking
		return json.RawMessage(`true`), nil
	}
	var options []map[string]any
	if key == "" {
		for i, m := range a.models {
			options = append(options, map[string]any{"key": fmt.Sprintf("api-%d", i), "name": m.Name, "selected": i == a.selected, "submenu": true})
		}
	} else {
		var i int
		if _, e = fmt.Sscanf(key, "api-%d", &i); e != nil || i < 0 || i >= len(a.models) {
			return nil, notice.Message("Model Gemini Web API không còn trong danh sách.")
		}
		for _, n := range []int{1, 4, 2} {
			options = append(options, map[string]any{"key": fmt.Sprintf("api-%d-%d", i, n), "name": apiThinkingName(n), "selected": i == a.selected && n == a.thinking})
		}
	}
	return json.Marshal(options)
}

func (t *Tab) apiUpload(ctx context.Context, path, chat string) (UploadResult, error) {
	live, e := t.apiLive(ctx)
	if e != nil {
		return UploadResult{}, e
	}
	t.apiMu.Lock()
	defer t.apiMu.Unlock()
	a, e := t.initAPI(live)
	if e != nil {
		return UploadResult{}, e
	}
	if a.busy || a.Path != chat || len(a.files) >= 5 {
		return UploadResult{}, notice.Message("Chat đã đổi, đang xử lý, hoặc đã đủ 5 ảnh đính kèm.")
	}
	data, e := os.ReadFile(path)
	if e != nil {
		return UploadResult{}, notice.Message("Không đọc được ảnh cần gửi lên Gemini Web API.")
	}
	file, e := a.client.Upload(ctx, filepath.Base(path), http.DetectContentType(data), data)
	if e == nil {
		a.files = append(a.files, file)
	}
	return UploadResult{}, e
}

func defaultAPIModel(models []geminiapi.Model) int {
	for i, model := range models {
		if strings.EqualFold(strings.TrimSpace(model.Name), "Everyday help") || strings.Contains(strings.ToLower(model.Name), "hydrogen") {
			return i
		}
	}
	return 0
}

func (t *Tab) apiSend(ctx context.Context, path, text, instruction string) error {
	live, e := t.apiLive(ctx)
	if e != nil {
		return e
	}
	t.apiMu.Lock()
	defer t.apiMu.Unlock()
	a, e := t.initAPI(live)
	if e != nil {
		return e
	}
	if a.busy || a.Path != path {
		return notice.Message("Chat đã đổi hoặc Gemini đang xử lý lượt trước.")
	}
	if live.HasDraft {
		return notice.Message("Gemini Web đang có bản nháp trong Chrome. Hãy dọn bản nháp hoặc chọn Chat mới trước khi gửi qua API.")
	}
	// Chrome can rotate its cookies while this chat stays open.
	client, e := t.readAPIClient(ctx, live)
	if e != nil {
		return e
	}
	models, e := client.Models(ctx)
	if e != nil {
		return e
	}
	selected := -1
	for i, model := range models {
		if model.ID == a.models[a.selected].ID {
			selected = i
			break
		}
	}
	if selected < 0 {
		return notice.Message("Model đã chọn không còn khả dụng cho phiên Gemini này. Hãy kết nối lại và chọn model.")
	}
	a.client, a.models, a.selected = client, models, selected
	index := 1
	for _, turn := range a.Turns {
		if turn.Role == "user" {
			index++
		}
	}
	turnKey := apiKey()
	a.Turns = append(a.Turns, apiTurn{Role: "user", Text: text, ImageRequested: instruction == imageInstruction, UserIndex: index, TurnKey: apiKey(), Images: []apiImage{}}, apiTurn{Role: "assistant", UserIndex: index, TurnKey: turnKey, Images: []apiImage{}})
	a.busy, a.notice = true, ""
	t.startAPIGeneration(a, text, turnKey, instruction)
	return nil
}

// Caller holds apiMu; publish cancellation before the worker starts.
func (t *Tab) startAPIGeneration(a *apiSession, text, turnKey, instruction string) {
	files := append([]geminiapi.File(nil), a.files...)
	a.files = nil
	metadata := append([]string(nil), a.Metadata...)
	model, thinking := a.models[a.selected], a.thinking
	path, client := a.Path, a.client
	work, cancel := context.WithTimeout(t.Ctx, 12*time.Minute)
	done := make(chan struct{})
	a.cancel, a.done = cancel, done
	go func() {
		defer func() {
			cancel()
			t.apiMu.Lock()
			if t.api == a {
				a.busy, a.cancel = false, nil
			}
			t.apiMu.Unlock()
			close(done)
		}()
		update := func(reply geminiapi.Reply) {
			t.apiMu.Lock()
			defer t.apiMu.Unlock()
			if t.api != a || work.Err() == context.Canceled {
				return
			}
			last := &a.Turns[len(a.Turns)-1]
			last.Text = reply.Text
			if len(reply.Metadata) == 3 {
				a.Metadata = append([]string(nil), reply.Metadata...)
			}
			if cid := a.Metadata[0]; strings.HasPrefix(cid, "c_") {
				candidate := chatroute.Home(a.Path) + "/" + strings.TrimPrefix(cid, "c_")
				if chatPath.MatchString(candidate) {
					a.Path = candidate
				}
			}
			for _, im := range reply.Images {
				seen := false
				for j, old := range last.Images {
					if old.URL == im.URL {
						if len(im.Download) > 0 {
							last.Images[j].Download = im.Download
						}
						seen = true
						break
					}
				}
				if !seen {
					last.Images = append(last.Images, apiImage{Key: apiKey(), URL: im.URL, Width: im.Width, Height: im.Height, Download: im.Download})
				}
			}
		}
		prompt := text
		if instruction != "" {
			prompt += "\n\n" + instruction
		}
		reply, err := client.Generate(work, prompt, files, metadata, model, thinking, instruction != imageInstruction, update)
		update(reply)
		t.apiMu.Lock()
		if t.api != a || work.Err() == context.Canceled {
			t.apiMu.Unlock()
			return
		}
		last := &a.Turns[len(a.Turns)-1]
		if err != nil {
			a.notice = err.Error()
			last.Error = "webAPI"
			if last.Text == "" && len(last.Images) == 0 {
				last.Text = err.Error()
			}
		}
		if instruction == imageInstruction || len(last.Images) > 0 {
			last.RetryKey = turnKey
		}
		resultPath := a.Path
		t.saveAPI(a)
		t.apiMu.Unlock()
		// Show the server-created conversation only after the stream finishes; never reload an active generation.
		if resultPath != chatroute.Home(resultPath) {
			t.historyMu.Lock()
			defer t.historyMu.Unlock()
			livePath := t.browserPath()
			if work.Err() == nil && (livePath == path || livePath == resultPath) {
				show, end := context.WithTimeout(work, 15*time.Second)
				if err := c.Do(show, c.Navigate(Gemini+resultPath)); err == nil && work.Err() == nil {
					t.rememberPath(resultPath)
				}
				end()
			}
		}
	}()
}

func (t *Tab) stopAPI(ctx context.Context) error {
	t.apiMu.Lock()
	var done <-chan struct{}
	if a := t.api; a != nil && a.cancel != nil {
		a.cancel()
		done = a.done
	}
	t.apiMu.Unlock()
	if done != nil {
		// Drain the old worker before a new chat can reuse its state or cache.
		select {
		case <-done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (t *Tab) apiImage(ctx context.Context, key, operation string) ([]byte, error) {
	live, e := t.apiLive(ctx)
	if e != nil {
		return nil, e
	}
	t.apiMu.Lock()
	a, e := t.initAPI(live)
	if e != nil {
		t.apiMu.Unlock()
		return nil, e
	}
	var source string
	var download json.RawMessage
	for _, turn := range a.Turns {
		for _, image := range turn.Images {
			if image.Key == key {
				source = image.URL
				download = image.Download
			}
		}
	}
	client := a.client
	t.apiMu.Unlock()
	if source == "" {
		return nil, notice.Message("Ảnh không còn thuộc lượt Gemini Web API đang mở.")
	}
	if operation == "original" && len(download) == 0 {
		return nil, notice.Message("Lượt Gemini Web API cũ chỉ lưu liên kết xem trước. Hãy lấy bản gốc từ cuộc trò chuyện trên Gemini.")
	}
	cacheSource := source + "\x00" + string(download)
	if cached := t.displayed.Load(); cached != nil && cached.key == key && cached.src == cacheSource {
		return cached.data, nil
	}
	if operation == "thumb" {
		return client.Preview(ctx, source)
	}
	data, e := client.Image(ctx, source, download)
	if e == nil && len(data) <= imageproc.MaxFile {
		decoded, _, decodeErr := imageproc.Decode(bytes.NewReader(data))
		if decodeErr != nil {
			return nil, notice.Message("Gemini Web API chưa trả tệp ảnh hợp lệ. Hãy lấy lại kết quả sau.")
		}
		t.apiMu.Lock()
		if t.api == a {
			for i := range a.Turns {
				for j := range a.Turns[i].Images {
					im := &a.Turns[i].Images[j]
					if im.Key == key {
						im.Width, im.Height = decoded.Bounds().Dx(), decoded.Bounds().Dy()
					}
				}
			}
			t.saveAPI(a)
		}
		t.apiMu.Unlock()
		t.displayed.Store(&displayImage{key: key, src: cacheSource, data: data})
	}
	return data, e
}

func (t *Tab) apiRegenerate(ctx context.Context, path, key string) error {
	t.apiMu.Lock()
	a := t.api
	var prompt string
	if a != nil && !a.busy && a.Path == path && len(a.files) == 0 {
		for i, turn := range a.Turns {
			if turn.RetryKey == key && i > 0 {
				prompt = a.Turns[i-1].Text
				break
			}
		}
	}
	t.apiMu.Unlock()
	if prompt == "" {
		return notice.Message("Chưa thể làm lại lượt Gemini Web API này. Hãy hoàn tất lượt đang chạy trước.")
	}
	text := "Tạo lại kết quả theo yêu cầu trước, dùng ảnh gốc đã gửi.\n" + prompt
	if len(text) > 16000 {
		return notice.Message("Câu lệnh quá dài để tạo lại ảnh.")
	}
	return t.apiSend(ctx, path, text, imageInstruction)
}
