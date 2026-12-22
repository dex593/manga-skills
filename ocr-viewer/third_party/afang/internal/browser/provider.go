package browser

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"geminibridge/internal/notice"
)

const AIStudio = "https://aistudio.google.com"
const ChatGPT = "https://chatgpt.com"

func startPath(origin string) string {
	if origin == ChatGPT {
		return "/"
	}
	if origin == AIStudio {
		return "/prompts/new_chat"
	}
	return "/app"
}
func pageURL(origin, path string) string {
	if origin == AIStudio && strings.HasSuffix(strings.TrimSuffix(path, "/"), "/prompts/new_chat") {
		return origin + path + "?model=gemini-nano-banana-2.1"
	}
	return origin + path
}

func (m *Manager) Provider() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.apiMode {
		return "gemini-api"
	}
	if m.origin == ChatGPT {
		return "chatgpt"
	}
	if m.origin == AIStudio {
		return "aistudio"
	}
	return "gemini"
}

func (m *Manager) SwitchProvider(name string) error {
	origin := Gemini
	switch name {
	case "gemini":
	case "gemini-api":
	case "aistudio":
		return notice.Message("AI Studio đã được bỏ. Hãy chọn Gemini Web API, Gemini Web hoặc ChatGPT Web.")
	case "chatgpt":
		origin = ChatGPT
	default:
		return notice.Message("Nguồn web không hợp lệ.")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.origin == origin && m.apiMode == (name == "gemini-api") {
		return nil
	}
	if m.windowPID != 0 {
		return ErrWindowOpen
	}
	if t := m.tab; t != nil && t.Allowed() {
		t.apiMu.Lock()
		pending := t.api != nil && (t.api.busy || len(t.api.files) > 0)
		t.apiMu.Unlock()
		if pending {
			return notice.Message("Hãy hoàn tất lượt hoặc dọn ảnh đính kèm Web API trước khi đổi nguồn.")
		}
		ctx, cancel := t.Request(m.app, 4*time.Second)
		defer cancel()
		state, err := onPage[studioState](ctx, t.origin, studio("read", "", "", ""))
		if err != nil {
			return err
		}
		if state.Busy || state.ImagePending || state.HasDraft {
			return notice.Message("Hãy hoàn tất lượt đang chạy hoặc dọn bản nháp web trước khi đổi nguồn.")
		}
	}
	f := filepath.Join(m.dir, "web-source")
	if err := os.WriteFile(f+".tmp", []byte(name), 0600); err != nil {
		return err
	}
	if err := os.Rename(f+".tmp", f); err != nil {
		return err
	}
	if m.tab != nil {
		m.tab.cancel()
		m.tab = nil
	}
	m.afterLogin = false
	m.origin = origin
	m.apiMode = name == "gemini-api"
	return nil
}
