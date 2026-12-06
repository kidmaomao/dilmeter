package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type dataMovePlan struct {
	Source string `json:"source"`
	Target string `json:"target"`
}
type dataLocationSettings struct {
	Current   string        `json:"current"`
	Pending   *dataMovePlan `json:"pending,omitempty"`
	Previous  []string      `json:"previous,omitempty"`
	LastError string        `json:"lastError,omitempty"`
}

var dataExecutableDir = func() string {
	exe, err := os.Executable()
	if err == nil {
		return filepath.Dir(exe)
	}
	dir, _ := os.Getwd()
	return dir
}
var dataRoot = appDataDir

func dataLocationFile() string { return filepath.Join(dataExecutableDir(), "data-location.json") }
func readDataLocation() (dataLocationSettings, error) {
	var settings dataLocationSettings
	data, err := os.ReadFile(dataLocationFile())
	if errors.Is(err, os.ErrNotExist) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	err = json.Unmarshal(data, &settings)
	return settings, err
}
func writeDataJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".data-settings-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func pathWithin(root, path string) bool {
	r, e1 := filepath.Abs(root)
	p, e2 := filepath.Abs(path)
	if e1 != nil || e2 != nil {
		return false
	}
	rel, err := filepath.Rel(strings.ToLower(filepath.Clean(r)), strings.ToLower(filepath.Clean(p)))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) && !filepath.IsAbs(rel)
}

// Reject links/junctions at every existing component, including the root.
// The same check is repeated immediately before copying or removing a file.
func checkedDataPath(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", errors.New("请选择绝对目录路径")
	}
	path = filepath.Clean(path)
	for current := path; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err == nil && (info.Mode()&os.ModeSymlink != 0 || dataReparsePoint(info)) {
			return "", fmt.Errorf("目录包含链接或连接点：%s", current)
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if filepath.Dir(current) == current {
			break
		}
	}
	return path, nil
}
func validateDataDestination(source, target string, empty bool) (string, error) {
	var err error
	if source, err = checkedDataPath(source); err != nil {
		return "", err
	}
	if target, err = checkedDataPath(strings.TrimSpace(target)); err != nil {
		return "", err
	}
	if filepath.Dir(target) == target || samePath(target, dataExecutableDir()) || pathWithin(source, target) || pathWithin(target, source) {
		return "", errors.New("新目录须是独立的数据文件夹，不能是磁盘根目录、软件目录或与原目录互相包含")
	}
	entries, err := os.ReadDir(target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if empty && len(entries) > 0 {
		return "", errors.New("请选择空文件夹，避免覆盖已有数据")
	}
	return target, nil
}

func dataFileHash(path string) (string, error) {
	if _, err := checkedDataPath(path); err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

type dataTreeFile struct {
	Relative string
	Size     int64
	Modified time.Time
	Digest   string
}

func readDataTree(root string) ([]dataTreeFile, error) {
	if _, err := checkedDataPath(root); err != nil {
		return nil, err
	}
	var files []dataTreeFile
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || dataReparsePoint(info) {
			return fmt.Errorf("数据目录包含链接，未执行移动：%s", path)
		}
		if entry.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("无法移动特殊文件：%s", path)
		}
		if len(files) >= 200000 {
			return errors.New("数据文件过多，请先整理目录")
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, dataTreeFile{Relative: rel, Size: info.Size(), Modified: info.ModTime()})
		return nil
	})
	return files, err
}

// Copy and verify the whole tree first. A failed copy never removes a source.
// commit switches the active location only after verification; source removal
// starts after that commit. Interrupted moves leave a complete usable copy.
func moveDataTree(source, target string, commit func() error) (int, error) {
	if _, err := validateDataDestination(source, target, false); err != nil {
		return 0, err
	}
	files, err := readDataTree(source)
	if err != nil {
		return 0, err
	}
	if err = os.MkdirAll(target, 0755); err != nil {
		return 0, err
	}
	known := make(map[string]bool, len(files))
	for _, file := range files {
		known[strings.ToLower(file.Relative)] = true
	}
	existing, err := readDataTree(target)
	if err != nil {
		return 0, err
	}
	for _, file := range existing {
		if !known[strings.ToLower(file.Relative)] {
			return 0, fmt.Errorf("目标目录出现额外文件，未覆盖：%s", file.Relative)
		}
	}
	for i := range files {
		file := &files[i]
		src, dst := filepath.Join(source, file.Relative), filepath.Join(target, file.Relative)
		file.Digest, err = dataFileHash(src)
		if err != nil {
			return 0, err
		}
		if _, err = checkedDataPath(dst); err != nil {
			return 0, err
		}
		if info, statErr := os.Stat(dst); statErr == nil {
			hash, hashErr := dataFileHash(dst)
			if hashErr != nil || info.Size() != file.Size || hash != file.Digest {
				return 0, fmt.Errorf("目标已有不同内容，未覆盖：%s", dst)
			}
			continue
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return 0, statErr
		}
		if err = os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return 0, err
		}
		in, err := os.Open(src)
		if err != nil {
			return 0, err
		}
		out, err := os.CreateTemp(filepath.Dir(dst), ".data-moving-*")
		if err != nil {
			in.Close()
			return 0, err
		}
		temporary := out.Name()
		_, copyErr := io.Copy(out, in)
		in.Close()
		if copyErr == nil {
			copyErr = out.Sync()
		}
		closeErr := out.Close()
		if copyErr == nil {
			copyErr = closeErr
		}
		if copyErr == nil {
			copyErr = os.Chtimes(temporary, file.Modified, file.Modified)
		}
		if copyErr == nil {
			copyErr = os.Rename(temporary, dst)
		}
		if copyErr != nil {
			os.Remove(temporary)
			return 0, copyErr
		}
		hash, err := dataFileHash(dst)
		if err != nil {
			return 0, err
		}
		if hash != file.Digest {
			return 0, fmt.Errorf("文件校验失败：%s", dst)
		}
	}
	// The source must still be the snapshot that was copied, including additions.
	latest, err := readDataTree(source)
	if err != nil {
		return 0, err
	}
	if len(latest) != len(files) {
		return 0, errors.New("源目录仍在变化，未移除任何文件")
	}
	for _, file := range files {
		info, err := os.Stat(filepath.Join(source, file.Relative))
		if err != nil || info.Size() != file.Size || !info.ModTime().Equal(file.Modified) {
			return 0, errors.New("源文件仍在使用或变化，未移除任何文件")
		}
		hash, err := dataFileHash(filepath.Join(source, file.Relative))
		if err != nil || hash != file.Digest {
			return 0, errors.New("源文件校验变化，未移除任何文件")
		}
	}
	if commit != nil {
		if err = commit(); err != nil {
			return 0, err
		}
	}
	moved := 0
	for _, file := range files {
		src := filepath.Join(source, file.Relative)
		if _, err = checkedDataPath(src); err != nil {
			return moved, err
		}
		if err = os.Remove(src); err != nil {
			return moved, fmt.Errorf("目标已完整保存，原文件未能移除：%s：%w", src, err)
		}
		moved++
	}
	removeEmptyDataDirectories(source)
	return moved, nil
}
func removeEmptyDataDirectories(root string) {
	var dirs []string
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	})
	for i := len(dirs) - 1; i >= 0; i-- {
		if pathWithin(root, dirs[i]) {
			if _, err := checkedDataPath(dirs[i]); err == nil {
				_ = os.Remove(dirs[i])
			}
		}
	}
}

func prepareDataStorage() error {
	location, err := readDataLocation()
	if err != nil {
		return fmt.Errorf("数据目录设置无法读取：%w", err)
	}
	source := appDataDir()
	if location.Current != "" {
		if info, err := os.Stat(source); err != nil || !info.IsDir() {
			return fmt.Errorf("数据目录不可用，请连接对应磁盘：%s", source)
		}
	}
	if _, err = checkedDataPath(source); err != nil {
		return err
	}
	if err = os.MkdirAll(source, 0755); err != nil {
		return err
	}
	if location.Pending == nil {
		migrateLegacyAppData(source)
		return nil
	}
	move := location.Pending
	if !samePath(source, move.Source) {
		return errors.New("待迁移目录与当前数据目录不一致")
	}
	if err = waitForDataProfile(source); err == nil {
		_, err = moveDataTree(source, move.Target, func() error {
			location.Current = move.Target
			location.Pending = nil
			location.LastError = ""
			location.Previous = append(location.Previous, source)
			if saveErr := writeDataJSON(dataLocationFile(), location); saveErr != nil {
				return saveErr
			}
			portableDataPath = move.Target
			_logDir = filepath.Join(move.Target, "logs")
			return nil
		})
	}
	if err != nil {
		// Read the committed location again: a source-removal failure must not
		// roll the active location back to the now partially removed source.
		if latest, readErr := readDataLocation(); readErr == nil {
			location = latest
		}
		location.LastError = err.Error()
		_ = writeDataJSON(dataLocationFile(), location)
	}
	return nil
}
