package main

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// A Windows handle with no sharing is released even when the process crashes.
func lockSession(dir string) (*os.File, error) {
	name := filepath.Join(dir, "active.lock")
	path, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, fmt.Errorf("đường dẫn khóa phiên: %w", err)
	}
	h, err := syscall.CreateFile(path, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, fmt.Errorf("khóa phiên: %w", err)
	}
	return os.NewFile(uintptr(h), name), nil
}
