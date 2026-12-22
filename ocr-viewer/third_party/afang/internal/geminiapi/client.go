package geminiapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"geminibridge/internal/notice"
)

const origin = "https://gemini.google.com"
const uploadURL = "https://content-push.googleapis.com/upload"
const modelHeaderKey = "x-goog-ext-525001261-jspb"

// Session secrets never leave this process except in requests to Google's endpoints.
type Session struct{ Token, Build, SID, Language, PushID, UserAgent, Home string }
type Client struct {
	session    Session
	http       *http.Client
	generation string
}

func New(s Session, cookies []*http.Cookie) (*Client, error) {
	if s.Token == "" || len(cookies) == 0 {
		return nil, notice.Message("Hãy đăng nhập Gemini trong Chrome của plugin trước khi dùng Web API.")
	}
	if s.Home != "/app" {
		parts := strings.Split(s.Home, "/")
		if len(parts) != 4 || parts[1] != "u" || parts[3] != "app" {
			return nil, notice.Message("Đường dẫn tài khoản Gemini không hợp lệ.")
		}
		if _, e := strconv.ParseUint(parts[2], 10, 32); e != nil {
			return nil, notice.Message("Vị trí tài khoản Gemini không hợp lệ.")
		}
	}
	if s.Language == "" {
		s.Language = "en"
	}
	jar, _ := cookiejar.New(nil)
	u, _ := url.Parse(origin)
	jar.SetCookies(u, cookies)
	c := &Client{session: s, generation: uuid(), http: &http.Client{Jar: jar, Timeout: 12 * time.Minute}}
	c.http.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > 5 || req.URL.Scheme != "https" || req.URL.User != nil || req.URL.Host != via[0].URL.Host {
			return notice.Message("Gemini Web API chuyển tới địa chỉ không được phép.")
		}
		return nil
	}
	return c, nil
}
func uuid() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
func (c *Client) endpoint(method string) string {
	prefix := strings.TrimSuffix(c.session.Home, "/app")
	u := origin + prefix + "/_/BardChatUi/data/" + method
	q := url.Values{"hl": {c.session.Language}, "rt": {"c"}, "_reqid": {"" + strconv.FormatInt(time.Now().UnixMilli()%90000+10000, 10)}}
	if c.session.Build != "" {
		q.Set("bl", c.session.Build)
	}
	if c.session.SID != "" {
		q.Set("f.sid", c.session.SID)
	}
	if method == "batchexecute" {
		q.Set("rpcids", "otAQ7b")
		q.Set("source-path", c.session.Home)
	}
	return u + "?" + q.Encode()
}

// The request has already completed. Never retry a generation on a body-close
// failure or log the underlying URL, which may contain session parameters.
func closeResponse(body io.Closer) {
	if err := body.Close(); err != nil {
		slog.Debug("Could not close Gemini response body")
	}
}

func (c *Client) request(ctx context.Context, raw string, body io.Reader, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, raw, body)
	if err != nil {
		return nil, notice.Message("Không tạo được yêu cầu Gemini Web API.")
	}
	req.Header.Set("Origin", origin)
	req.Header.Set("Referer", origin+"/")
	req.Header.Set("User-Agent", c.session.UserAgent)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=utf-8")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if req.URL.Scheme == "https" && req.URL.Host == "gemini.google.com" {
		req.Header.Set("Referer", origin+c.session.Home)
		account := "0"
		if strings.HasPrefix(c.session.Home, "/u/") {
			account = strings.Split(c.session.Home, "/")[2]
		}
		req.Header.Set("X-Goog-AuthUser", account)
		for _, cookie := range c.http.Jar.Cookies(req.URL) {
			if cookie.Name == "SAPISID" && cookie.Value != "" {
				stamp := strconv.FormatInt(time.Now().Unix(), 10)
				signature := sha1.Sum([]byte(stamp + " " + cookie.Value + " " + origin))
				req.Header.Set("Authorization", fmt.Sprintf("SAPISIDHASH %s_%x", stamp, signature))
				break
			}
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// net/url errors include the URL and private session parameters.
		if ctx.Err() != nil {
			return nil, notice.Message("Hết thời gian chờ Gemini Web API. Kiểm tra chat trước khi gửi lại; ảnh có thể vẫn đang tạo.")
		}
		return nil, notice.Message("Không kết nối được Gemini Web API. Kiểm tra mạng và phiên đăng nhập trong Chrome.")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		closeResponse(resp.Body)
		return nil, notice.Message(fmt.Sprintf("Gemini Web API từ chối kết nối (HTTP %d). Kiểm tra đăng nhập hoặc hạn mức của tài khoản.", resp.StatusCode))
	}
	return resp, nil
}
func (c *Client) Models(ctx context.Context) ([]Model, error) {
	h := make([]any, 17)
	h[0], h[8], h[16] = 1, []int{4, 5, 6, 8}, c.generation
	f := url.Values{"at": {c.session.Token}, "f.req": {`[[["otAQ7b","[]",null,"generic"]]]`}}
	r, e := c.request(ctx, c.endpoint("batchexecute"), strings.NewReader(f.Encode()), map[string]string{modelHeaderKey: encoded(h), "X-Same-Domain": "1", "x-goog-ext-73010989-jspb": "[0]"})
	if e != nil {
		return nil, e
	}
	defer closeResponse(r.Body)
	return parseModels(r.Body)
}
func (c *Client) Generate(ctx context.Context, prompt string, files []File, metadata []string, m Model, thinking int, textOnly bool, changed func(Reply)) (Reply, error) {
	if m.ID == "" || m.Number < 1 || m.Capacity < 1 || (m.Field != 12 && m.Field != 13) || (thinking != 1 && thinking != 2 && thinking != 4) {
		return Reply{}, notice.Message("Model hoặc cấp độ tư duy Gemini Web API không hợp lệ.")
	}
	request := strings.ToUpper(uuid())
	f := url.Values{"at": {c.session.Token}, "f.req": {generateBody(prompt, files, metadata, m, c.session.Language, request, thinking, textOnly)}}
	h := modelHeader(m, request, c.generation, thinking)
	h["X-Same-Domain"] = "1"
	r, e := c.request(ctx, c.endpoint("assistant.lamda.BardFrontendService/StreamGenerate"), strings.NewReader(f.Encode()), h)
	if e != nil {
		return Reply{}, e
	}
	defer closeResponse(r.Body)
	// Sending twice could consume two generations; only an explicit user action retries.
	return parseReply(r.Body, changed)
}

func (c *Client) Upload(ctx context.Context, name, mime string, data []byte) (File, error) {
	if len(data) == 0 || len(data) > 64<<20 {
		return File{}, notice.Message("Kích thước ảnh gửi lên Gemini Web API không hợp lệ.")
	}
	push := c.session.PushID
	if push == "" {
		return File{}, notice.Message("Phiên Gemini chưa cung cấp thông tin tải tệp. Hãy mở lại Gemini trong Chrome.")
	}
	h := map[string]string{"Authorization": "Basic c2F2ZXM6cyNMdGhlNmxzd2F2b0RsN3J1d1U=", "Push-ID": push, "X-Goog-Upload-Command": "start", "X-Goog-Upload-Header-Content-Length": strconv.Itoa(len(data)), "X-Goog-Upload-Protocol": "resumable", "X-Tenant-Id": "bard-storage", "Size": strconv.Itoa(len(data))}
	r, e := c.request(ctx, uploadURL, strings.NewReader("File name: "+name), h)
	if e != nil {
		return File{}, e
	}
	target := strings.TrimSpace(r.Header.Get("X-Goog-Upload-Url"))
	closeResponse(r.Body)
	u, e := url.Parse(target)
	if e != nil || u.Scheme != "https" || u.Host != "content-push.googleapis.com" || u.User != nil || u.Path != "/upload" {
		return File{}, notice.Message("Gemini trả địa chỉ tải tệp không hợp lệ.")
	}
	h["Content-Type"], h["X-Goog-Upload-Command"], h["X-Goog-Upload-Offset"] = mime, "upload, finalize", "0"
	r, e = c.request(ctx, target, bytes.NewReader(data), h)
	if e != nil {
		return File{}, e
	}
	defer closeResponse(r.Body)
	id, e := io.ReadAll(io.LimitReader(r.Body, 4097))
	if e != nil || len(id) > 4096 || strings.TrimSpace(string(id)) == "" {
		return File{}, notice.Message("Gemini Web API chưa xác nhận tệp vừa tải.")
	}
	return File{ID: strings.TrimSpace(string(id)), Name: name}, nil
}

func (c *Client) originalImageURL(ctx context.Context, descriptor json.RawMessage) (string, error) {
	var params []any
	if len(descriptor) > 64<<10 || json.Unmarshal(descriptor, &params) != nil || len(params) != 5 ||
		!strings.HasPrefix(str(at(params, 0, 1, 0)), "http://googleusercontent.com/image_generation_content/") ||
		!strings.HasPrefix(str(at(params, 1, 0)), "r_") || !strings.HasPrefix(str(at(params, 1, 1)), "rc_") || !strings.HasPrefix(str(at(params, 1, 2)), "c_") {
		return "", notice.Message("Thông tin tải ảnh gốc Gemini không hợp lệ.")
	}
	u, _ := url.Parse(c.endpoint("batchexecute"))
	q := u.Query()
	q.Set("rpcids", "c8o8Fe")
	q.Set("source-path", c.session.Home+"/"+strings.TrimPrefix(str(at(params, 1, 2)), "c_"))
	u.RawQuery = q.Encode()
	f := url.Values{"at": {c.session.Token}, "f.req": {encoded([]any{[]any{[]any{"c8o8Fe", string(descriptor), nil, "generic"}}})}}
	r, err := c.request(ctx, u.String(), strings.NewReader(f.Encode()), map[string]string{"X-Same-Domain": "1"})
	if err != nil {
		return "", err
	}
	defer closeResponse(r.Body)
	var original string
	err = frames(r.Body, func(record []any) error {
		if str(at(record, 1)) != "c8o8Fe" {
			return nil
		}
		var reply []any
		if json.Unmarshal([]byte(str(at(record, 2))), &reply) == nil {
			original = str(at(reply, 0))
		}
		return nil
	})
	u, parseErr := url.Parse(original)
	if err != nil || parseErr != nil || !downloadURL(original) || (!strings.HasPrefix(u.Path, "/gg/") && !strings.HasPrefix(u.Path, "/gg-dl/")) {
		return "", notice.Message("Gemini chưa trả liên kết tải ảnh gốc. Bấm ảnh để thử tải lại, không cần tạo ảnh mới.")
	}
	u.Path, _, _ = strings.Cut(u.Path, "=")
	u.Path += "=d-I"
	u.RawPath = ""
	q = u.Query()
	q.Set("alr", "yes")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func downloadURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.User == nil && u.Port() == "" &&
		(strings.HasSuffix(u.Hostname(), ".googleusercontent.com") || u.Hostname() == "work.fife.usercontent.google.com" || u.Hostname() == "lh3.google.com")
}

var mediaSizeSuffix = regexp.MustCompile(`=[swh][0-9]+(?:-[a-zA-Z0-9]+)*$`)

func (c *Client) Preview(ctx context.Context, raw string) ([]byte, error) {
	if !mediaURL(raw) {
		return nil, notice.Message("Nguồn ảnh Gemini Web API không hợp lệ.")
	}
	u, _ := url.Parse(raw)
	// The media URL serves a sized rendition; the download descriptor is only for import.
	u.Path = mediaSizeSuffix.ReplaceAllString(u.Path, "") + "=s384"
	return c.fetchMedia(ctx, u.String(), 4<<20)
}

func (c *Client) Image(ctx context.Context, raw string, descriptor json.RawMessage) ([]byte, error) {
	if !mediaURL(raw) {
		return nil, notice.Message("Nguồn ảnh Gemini Web API không hợp lệ.")
	}
	if len(descriptor) > 0 {
		var err error
		raw, err = c.originalImageURL(ctx, descriptor)
		if err != nil {
			return nil, err
		}
	} else {
		// Older saved chats lack the descriptor required by DownloadGeneratedImage.
		u, _ := url.Parse(raw)
		if !strings.Contains(u.Path, "=s") && !strings.Contains(u.Path, "=w") {
			u.Path += "=s2048"
		}
		raw = u.String()
	}
	return c.fetchMedia(ctx, raw, 64<<20)
}

func (c *Client) fetchMedia(ctx context.Context, raw string, limit int64) ([]byte, error) {
	// Media hosts reject Gemini-only cookies; carry only the shared Google session.
	google, _ := url.Parse("https://google.com/")
	cookies := c.http.Jar.Cookies(google)
	client := *c.http
	client.Jar = nil
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) > 5 || !downloadURL(next.URL.String()) {
			return notice.Message("Ảnh Gemini chuyển tới địa chỉ không được phép.")
		}
		next.Header.Del("Cookie")
		for _, cookie := range cookies {
			next.AddCookie(cookie)
		}
		return nil
	}
	for hop := 0; hop < 5; hop++ {
		if !downloadURL(raw) {
			if rejected, err := url.Parse(raw); err == nil {
				return nil, notice.Message(fmt.Sprintf("Gemini chuyển tệp ảnh sang máy chủ chưa được hỗ trợ (%s). Không cần tạo lại ảnh.", rejected.Hostname()))
			}
			return nil, notice.Message("Ảnh Gemini chuyển tới địa chỉ không được phép.")
		}
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
		req.Header.Set("User-Agent", c.session.UserAgent)
		req.Header.Set("Referer", origin+c.session.Home)
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}
		r, e := client.Do(req)
		if e != nil {
			return nil, notice.Message("Chưa tải được ảnh Gemini Web API. Bạn có thể lấy lại kết quả mà không tạo ảnh mới.")
		}
		if r.StatusCode != 200 {
			closeResponse(r.Body)
			return nil, notice.Message(fmt.Sprintf("Gemini chưa cho tải ảnh (HTTP %d). Kiểm tra phiên đăng nhập.", r.StatusCode))
		}
		data, e := io.ReadAll(io.LimitReader(r.Body, limit+1))
		closeResponse(r.Body)
		if e != nil || int64(len(data)) > limit {
			return nil, notice.Message("Không đọc được đầy đủ ảnh Gemini Web API.")
		}
		// Full-size downloads can return a URL in text/plain instead of an HTTP redirect.
		if len(data) < 4096 {
			next := strings.TrimSpace(string(data))
			if strings.HasPrefix(next, "https://") || strings.HasPrefix(next, "http://") {
				raw = next
				continue
			}
		}
		return data, nil
	}
	return nil, notice.Message("Liên kết tải ảnh gốc Gemini chuyển tiếp quá nhiều lần. Hãy thử tải lại.")
}
