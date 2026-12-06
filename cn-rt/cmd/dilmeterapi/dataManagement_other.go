//go:build !windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

func dataDocumentDirectories() []string {
	home, _ := os.UserHomeDir()
	return []string{filepath.Join(home, "Documents")}
}
func dataFileCreatedAt(info os.FileInfo) time.Time { return info.ModTime() }
func dataReparsePoint(info os.FileInfo) bool       { return false }
func waitForDataProfile(root string) error         { return nil }
func chooseDataFolder() (string, error) {
	return "", errors.New("请手动填写文件夹绝对路径")
}
