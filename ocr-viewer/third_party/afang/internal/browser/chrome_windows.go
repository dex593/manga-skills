package browser

import (
	"context"
	_ "embed"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"geminibridge/internal/notice"

	"golang.org/x/sys/windows/registry"
)

//go:embed login-window.ps1
var loginWindowScript string

func watchLoginWindow(ctx context.Context, pid int, origin, root string, finish bool) error {
	cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", loginWindowScript)
	cmd.Env = append(os.Environ(), "GWB_LOGIN_PID="+strconv.Itoa(pid), "GWB_LOGIN_ORIGIN="+origin, "GWB_LOGIN_ROOT="+root, "GWB_FINISH_LOGIN="+strconv.FormatBool(finish))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

func FindChrome(configured string) (string, error) {
	paths := []string{}
	if configured != "" {
		if !filepath.IsAbs(configured) || !strings.EqualFold(filepath.Base(configured), "chrome.exe") {
			return "", notice.Message("Hãy chọn tệp chrome.exe trong thư mục cài đặt Google Chrome.")
		}
		paths = append(paths, configured)
	} else {
		for _, hive := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
			k, err := registry.OpenKey(hive, `Software\Microsoft\Windows\CurrentVersion\App Paths\chrome.exe`, registry.QUERY_VALUE)
			if err == nil {
				p, _, readErr := k.GetStringValue("")
				if err := k.Close(); err != nil {
					slog.Warn("Could not close Chrome registry key", "error", err)
				}
				if readErr == nil {
					paths = append(paths, strings.Trim(p, "\""))
				}
			}
		}
		for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
			if p := os.Getenv(env); p != "" {
				paths = append(paths, filepath.Join(p, "Google", "Chrome", "Application", "chrome.exe"))
			}
		}
		p, _ := exec.LookPath("chrome.exe")
		paths = append(paths, p)
	}
	for _, p := range paths {
		if s, e := os.Stat(p); e == nil && s.Mode().IsRegular() {
			return p, nil
		}
	}
	return "", notice.Message("Chưa tìm thấy chrome.exe. Trong menu Bridge ở khay hệ thống, chọn Choose chrome.exe… rồi chọn tệp của Google Chrome.")
}
