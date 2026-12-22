// Gemini Web protocol fields are adapted from ntthanh2603/gemini-web-to-api.
// See THIRD_PARTY_NOTICES.md. This is not Google's public Gemini API.
package geminiapi

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"regexp"
	"strings"

	"geminibridge/internal/notice"
)

type Model struct {
	ID, Name                string
	Number, Capacity, Field int
}
type File struct{ ID, Name string }
type Image struct {
	URL           string
	Width, Height int
	Download      json.RawMessage
}
type Reply struct {
	Text     string
	Metadata []string
	Images   []Image
}

var imagePlaceholder = regexp.MustCompile(`(?m)^\s*https?://googleusercontent\.com/image_generation_content/[^\s]+\s*$`)
var imageTagPlaceholder = regexp.MustCompile(`(?is)<(?:image|img)\b[^>]*\bsrc\s*=\s*["'](?:https?://googleusercontent\.com/)?image_generation_content/[^"']+["'][^>]*>`)

func CleanImageText(text string) string {
	return strings.TrimSpace(imagePlaceholder.ReplaceAllString(imageTagPlaceholder.ReplaceAllString(text, ""), ""))
}

func at(v any, indices ...int) any {
	for _, i := range indices {
		a, ok := v.([]any)
		if !ok || i < 0 || i >= len(a) {
			return nil
		}
		v = a[i]
	}
	return v
}
func str(v any) string  { s, _ := v.(string); return s }
func number(v any) int  { n, _ := v.(float64); return int(n) }
func array(v any) []any { a, _ := v.([]any); return a }
func encoded(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		slog.Error("Could not encode a Gemini protocol value")
		return ""
	}
	return string(b)
}

// Decode JSON values, including numeric frame lengths; frames can span lines.
func frames(r io.Reader, consume func([]any) error) error {
	b := bufio.NewReader(io.LimitReader(r, (32<<20)+1))
	if first, _ := b.Peek(4); string(first) == ")]}'" {
		_, _ = b.Discard(4)
	}
	d := json.NewDecoder(b)
	for {
		var value any
		if err := d.Decode(&value); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return notice.Message("Gemini Web API trả dữ liệu không đọc được. Không tự gửi lại lượt tạo ảnh.")
		}
		for _, record := range array(value) {
			a := array(record)
			if str(at(a, 0)) != "wrb.fr" && str(at(a, 0)) != "er" {
				continue
			}
			if code := number(at(a, 5, 0)); code > 0 {
				return notice.Message(fmt.Sprintf("Gemini Web API từ chối yêu cầu (mã %d). Kiểm tra tài khoản hoặc thử nguồn Gemini Web.", code))
			}
			if err := consume(a); err != nil {
				return err
			}
		}
	}
}

func parseModels(r io.Reader) ([]Model, error) {
	var models []Model
	err := frames(r, func(record []any) error {
		if str(at(record, 1)) != "otAQ7b" {
			return nil
		}
		var status []any
		if json.Unmarshal([]byte(str(at(record, 2))), &status) != nil {
			return notice.Message("Không đọc được danh sách model Gemini Web API.")
		}
		if code := at(status, 14); code != nil && number(code) != 1000 {
			return notice.Message(fmt.Sprintf("Tài khoản chưa sẵn sàng cho Gemini Web API (mã %d). Hãy kiểm tra đăng nhập trong Chrome.", number(code)))
		}
		has := func(index, flag int) bool {
			for _, v := range array(at(status, index)) {
				if number(v) == flag {
					return true
				}
			}
			return false
		}
		capacity, field := 1, 12
		switch {
		case has(16, 21):
			field = 13
		case has(16, 22):
			capacity, field = 2, 13
		case has(17, 115):
			capacity = 4
		case has(16, 16) || has(17, 106):
			capacity = 3
		case has(16, 8) || has(17, 19):
			capacity = 2
		}
		for _, entry := range array(at(status, 15)) {
			m := Model{ID: str(at(entry, 0)), Capacity: capacity, Field: field, Number: 1}
			for _, index := range []int{11, 19, 1} {
				if m.Name == "" {
					m.Name = str(at(entry, index))
				}
			}
			if n := at(entry, 17); n != nil {
				m.Number = number(n)
			} else if n = at(entry, 9); n != nil {
				m.Number = number(n)
			}
			if m.ID != "" && m.Name != "" && m.Number > 0 {
				models = append(models, m)
			}
		}
		return nil
	})
	if err == nil && len(models) == 0 {
		err = notice.Message("Gemini chưa cung cấp model cho phiên API này. Hãy đăng nhập lại hoặc dùng nguồn Gemini Web.")
	}
	return models, err
}

func generateBody(prompt string, files []File, metadata []string, model Model, language, request string, thinking int, textOnly bool) string {
	message := []any{prompt}
	if len(files) > 0 {
		attachments := make([]any, 0, len(files))
		for _, file := range files {
			attachments = append(attachments, []any{[]string{file.ID}, file.Name})
		}
		message = []any{prompt, 0, nil, attachments, nil, nil, 0}
	}
	inner := make([]any, 81)
	inner[0], inner[1], inner[2] = message, []string{language}, []any{"", "", "", nil, nil, nil, nil, nil, nil, ""}
	if len(metadata) >= 3 {
		inner[2] = metadata
	}
	inner[6], inner[7], inner[10], inner[11] = []int{1}, 1, 1, 0
	inner[17], inner[18], inner[27], inner[30] = [][]int{{0}}, 0, 1, []int{4}
	inner[41], inner[53], inner[59], inner[61], inner[68] = []int{1}, 0, request, []any{}, 1
	if !textOnly {
		inner[49] = 14 // Text tasks must not select the image tool.
	}
	inner[79], inner[80] = model.Number, thinking
	return encoded([]any{nil, encoded(inner)})
}

func modelHeader(m Model, request, generation string, thinking int) map[string]string {
	offset := m.Field - 12
	h := make([]any, 17+offset)
	h[0], h[4], h[7], h[8] = 1, m.ID, 0, []int{4, 5, 6, 8}
	h[m.Field-1], h[14+offset], h[15+offset], h[16+offset] = m.Capacity, m.Number, thinking, generation
	return map[string]string{"x-goog-ext-525001261-jspb": encoded(h), "x-goog-ext-525005358-jspb": encoded([]any{request, 1}), "x-goog-ext-73010989-jspb": "[0]", "x-goog-ext-73010990-jspb": "[0,0,0]"}
}

func mediaURL(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.User == nil && u.Port() == "" && strings.HasSuffix(u.Hostname(), ".googleusercontent.com") && strings.HasPrefix(u.Path, "/gg-dl/")
}

// Preserve the image-specific download descriptor; a size suffix only fetches a preview.
func imageDownload(node any, metadata []string) json.RawMessage {
	block := array(node)
	placeholder := str(at(node, 1, 0))
	if len(block) < 4 || !strings.HasPrefix(placeholder, "http://googleusercontent.com/image_generation_content/") ||
		len(metadata) != 3 || !strings.HasPrefix(metadata[0], "c_") || !strings.HasPrefix(metadata[1], "r_") || !strings.HasPrefix(metadata[2], "rc_") {
		return nil
	}
	fields := append([]any(nil), block[:min(9, len(block))]...)
	fields[0] = []any{nil, nil, nil, []any{nil, nil, nil, nil, nil, str(at(node, 0, 3, 5))}}
	fields[1] = []any{placeholder, 0}
	return json.RawMessage(encoded([]any{fields, []string{metadata[1], metadata[2], metadata[0]}, 1, 0, 1}))
}

func parseReply(r io.Reader, changed func(Reply)) (Reply, error) {
	reply := Reply{Metadata: make([]string, 3)}
	seen := map[string]int{}
	err := frames(r, func(record []any) error {
		if strings.Contains(encoded(record), "BardErrorInfo") {
			return notice.Message("Gemini Web API báo lỗi phiên hoặc hạn mức. Kiểm tra Gemini trong Chrome; lượt này không được tự gửi lại.")
		}
		var payload []any
		if json.Unmarshal([]byte(str(at(record, 2))), &payload) != nil {
			return nil
		}
		for i := 0; i < 2; i++ {
			if id := str(at(payload, 1, i)); id != "" {
				reply.Metadata[i] = id
			}
		}
		if id := str(at(payload, 1)); strings.HasPrefix(id, "c_") {
			reply.Metadata[0] = id
		}
		candidate := at(payload, 4, 0)
		if id := str(at(candidate, 0)); id != "" {
			reply.Metadata[2] = id
		}
		if text := str(at(candidate, 1, 0)); text != "" {
			reply.Text = text
		}
		if fields, ok := at(payload, 2).(map[string]any); ok {
			if text := str(at(fields["7"], 0)); text != "" {
				reply.Text = text
			}
		}
		// Only generated media in this candidate; input/reference image URLs are not results.
		for _, node := range array(at(candidate, 12, 7, 0)) {
			meta := at(node, 0, 3)
			u := str(at(meta, 3))
			if !mediaURL(u) {
				continue
			}
			im := Image{URL: u, Download: imageDownload(node, reply.Metadata)}
			for _, item := range array(meta) {
				if a := array(item); len(a) == 2 && number(a[0]) > 0 && number(a[0]) <= 8192 && number(a[1]) > 0 && number(a[1]) <= 8192 && number(a[0])*number(a[1]) <= 16<<20 {
					im.Width, im.Height = number(a[0]), number(a[1])
					break
				}
			}
			if i, exists := seen[u]; exists {
				if len(im.Download) > 0 {
					reply.Images[i].Download = im.Download
				}
			} else {
				seen[u] = len(reply.Images)
				reply.Images = append(reply.Images, im)
			}
		}
		if len(reply.Images) > 0 {
			reply.Text = CleanImageText(reply.Text)
		}
		changed(reply)
		return nil
	})
	if err == nil && reply.Text == "" && len(reply.Images) == 0 {
		err = notice.Message("Gemini Web API chưa trả kết quả nhận diện được. Kiểm tra chat trong Chrome trước khi gửi lại.")
	}
	if err == nil && len(reply.Images) == 0 {
		text := strings.ToLower(reply.Text)
		if (strings.Contains(text, "bạn đã đăng nhập chưa") && strings.Contains(text, "hình ảnh")) ||
			(strings.Contains(text, "are you signed in") && strings.Contains(text, "image")) {
			err = notice.Message("Gemini Web API từ chối tạo ảnh cho lượt này dù Chrome có thể vẫn đăng nhập. Hãy kiểm tra chat bằng nguồn Gemini Web. Plugin không tự gửi lại lượt này.")
		}
	}
	return reply, err
}
