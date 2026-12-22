package browser

import (
	"os"
	"path/filepath"
	"strings"

	"geminibridge/internal/notice"
)

type Options struct{ ChromePath, UserDataDir, ProfileDirectory string }

// A custom root is opt-in and must already be a real Chrome user data folder.
func (o Options) Profile(appDir string) (string, string, error) {
	if o.UserDataDir == "" && o.ProfileDirectory == "" {
		return filepath.Join(appDir, "chrome-profile"), "Default", nil
	}
	if !filepath.IsAbs(o.UserDataDir) {
		return "", "", notice.Message("Hãy chọn thư mục dữ liệu Chrome có tệp Local State.")
	}
	dir, err := filepath.EvalSymlinks(o.UserDataDir)
	if err != nil {
		return "", "", err
	}
	name := o.ProfileDirectory
	if name == "" {
		name = "Default"
	}
	if !filepath.IsLocal(name) || filepath.Base(name) != name || strings.ContainsAny(name, "/\\:") || name == "." {
		return "", "", notice.Message("Thư mục profile Chrome chưa hợp lệ. Chọn tệp Preferences trong đúng profile muốn dùng.")
	}
	defaultDir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "User Data")
	if resolved, e := filepath.EvalSymlinks(defaultDir); e == nil {
		defaultDir = resolved
	}
	protected := func(p string) bool {
		rel, e := filepath.Rel(strings.ToLower(defaultDir), strings.ToLower(p))
		return e == nil && (rel == "." || filepath.IsLocal(rel))
	}
	profile, e := filepath.EvalSymlinks(filepath.Join(dir, name))
	if e != nil || protected(dir) || protected(profile) || !strings.EqualFold(filepath.Dir(profile), dir) {
		return "", "", notice.Message("Chrome yêu cầu một thư mục dữ liệu riêng để Bridge điều khiển trình duyệt. Chọn Use Bridge profile trong khay hệ thống hoặc chọn một profile ở thư mục dữ liệu riêng.")
	}
	for _, path := range []string{filepath.Join(dir, "Local State"), filepath.Join(profile, "Preferences")} {
		if s, e := os.Stat(path); e != nil || !s.Mode().IsRegular() {
			return "", "", notice.Message("Chưa tìm thấy Local State hoặc Preferences. Trong Chrome, mở chrome://version để kiểm tra Profile Path rồi chọn tệp Preferences ở đó.")
		}
	}
	return dir, name, nil
}
func (m *Manager) Configure(o Options) error {
	if _, _, e := o.Profile(m.dir); e != nil {
		return e
	}
	if _, e := FindChrome(o.ChromePath); e != nil {
		return e
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.windowPID != 0 {
		return ErrWindowOpen
	}
	if m.tab != nil {
		m.tab.cancel()
		m.tab = nil
	}
	m.options = o
	return nil
}
