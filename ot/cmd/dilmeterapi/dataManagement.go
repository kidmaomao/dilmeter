package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type dataCleanupSettings struct {
	PromptEnabled bool              `json:"promptEnabled"`
	SizeGB        float64           `json:"sizeGB"`
	AgeDays       int               `json:"ageDays"`
	Match         string            `json:"match"`
	KeptLegacy    map[string]string `json:"keptLegacy,omitempty"`
	ExtraLegacy   []string          `json:"extraLegacy,omitempty"`
}
type dataManagedFile struct {
	ID          string `json:"id"`
	Path        string `json:"path"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Size        int64  `json:"size"`
	CreatedAt   string `json:"createdAt"`
	ModifiedAt  string `json:"modifiedAt"`
	GeneratedAt string `json:"generatedAt,omitempty"`
	Protected   string `json:"protected,omitempty"`
	Duplicate   bool   `json:"duplicate"`
	Stamp       int64  `json:"-"`
}
type dataLegacySummary struct {
	Path        string `json:"path"`
	Count       int    `json:"count"`
	Bytes       int64  `json:"bytes"`
	Oldest      string `json:"oldest,omitempty"`
	Newest      string `json:"newest,omitempty"`
	Fingerprint string `json:"fingerprint"`
	Kept        bool   `json:"kept"`
	Error       string `json:"error,omitempty"`
}
type dataCleanupPlan struct {
	Root   string
	Legacy bool
	At     time.Time
	Files  []dataManagedFile
}
type dataManagementRequest struct {
	Action       string               `json:"action"`
	Settings     *dataCleanupSettings `json:"settings,omitempty"`
	Root         string               `json:"root,omitempty"`
	Target       string               `json:"target,omitempty"`
	Token        string               `json:"token,omitempty"`
	IDs          []string             `json:"ids,omitempty"`
	AudioRefs    []string             `json:"audioRefs,omitempty"`
	RefsComplete bool                 `json:"refsComplete"`
}

var dataManagementMu sync.Mutex
var dataPlans = map[string]dataCleanupPlan{}
var sessionAudioIDs sync.Map
var sessionAudioPaths sync.Map
var dataRecycleFiles = moveFilesToRecycleBin
var dataChooseFolder = chooseDataFolder
var soundIDPattern = regexp.MustCompile(`[a-f0-9]{64}`)
var builtinAudioCachePattern = regexp.MustCompile(`^(.+)-v(\d{1,3})(\.wav|\.mp3)$`)
var captureGeneratedPattern = regexp.MustCompile(`^packet_capture_(\d{10})(?:[_-].*)?\.pcapng$`)
var logGeneratedPattern = regexp.MustCompile(`(?:packet_)?log_(\d{4}-\d{2}-\d{2}_\d{2}-\d{2}-\d{2})`)

func defaultDataCleanupSettings() dataCleanupSettings {
	return dataCleanupSettings{PromptEnabled: true, SizeGB: 10, AgeDays: 60, Match: "any", KeptLegacy: map[string]string{}}
}
func readDataCleanupSettings() (dataCleanupSettings, error) {
	s := defaultDataCleanupSettings()
	b, err := os.ReadFile(filepath.Join(dataRoot(), "data-management.json"))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err = json.Unmarshal(b, &s); err != nil {
		return s, err
	}
	if s.KeptLegacy == nil {
		s.KeptLegacy = map[string]string{}
	}
	return s, nil
}
func saveDataCleanupSettings(s dataCleanupSettings) error {
	if s.SizeGB < 0 || s.SizeGB > 10240 || s.AgeDays < 0 || s.AgeDays > 3650 || (s.Match != "any" && s.Match != "all") {
		return errors.New("空间阈值须为 0～10240 GB，天数须为 0～3650；0 表示不按该条件提醒")
	}
	return writeDataJSON(filepath.Join(dataRoot(), "data-management.json"), s)
}
func dataPromptNeeded(files []managedLogFile, s dataCleanupSettings, now time.Time) (bool, bool, bool) {
	var total int64
	old := false
	for _, f := range files {
		total += f.Size
		if !f.Active && s.AgeDays > 0 && f.Modified.Before(now.AddDate(0, 0, -s.AgeDays)) {
			old = true
		}
	}
	large := s.SizeGB > 0 && float64(total) > s.SizeGB*1024*1024*1024
	match := large || old
	if s.Match == "all" {
		match = (s.SizeGB <= 0 || large) && (s.AgeDays <= 0 || old) && (s.SizeGB > 0 || s.AgeDays > 0)
	}
	return s.PromptEnabled && match, large, old
}

func knownLegacyDataRoots(settings dataCleanupSettings) []string {
	var roots []string
	if base, err := os.UserConfigDir(); err == nil {
		roots = append(roots, filepath.Join(base, appDirectoryName))
	}
	for _, documents := range dataDocumentDirectories() {
		roots = append(roots, filepath.Join(documents, appDirectoryName), filepath.Join(documents, AppName), filepath.Join(documents, AppName, "data"))
	}
	if location, err := readDataLocation(); err == nil {
		roots = append(roots, location.Previous...)
	}
	roots = append(roots, settings.ExtraLegacy...)
	result := []string{}
	for _, root := range roots {
		if pathWithin(root, dataRoot()) || pathWithin(dataRoot(), root) {
			continue
		}
		if info, err := os.Stat(root); err != nil || !info.IsDir() {
			continue
		}
		if _, err := checkedDataPath(root); err != nil {
			continue
		}
		duplicate := false
		for _, existing := range result {
			if samePath(root, existing) {
				duplicate = true
				break
			}
		}
		if !duplicate && isLegacyDataRoot(root) {
			result = append(result, root)
		}
	}
	return result
}
func isLegacyDataRoot(root string) bool {
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) == 0 {
		return false
	}
	known := map[string]bool{"logs": true, "custom-audio": true, "audio-cache": true, "webview2": true, "resource-pack": true, "config.yaml": true, "reminder-runtime.json": true, "healer-monitor.json": true, "data-management.json": true, ".migration-from-appdata-v1": true, ".last-launched-version": true}
	identified := false
	for _, entry := range entries {
		if !known[entry.Name()] {
			return false
		}
		if entry.Name() == "logs" || entry.Name() == "webview2" || entry.Name() == "config.yaml" || entry.Name() == "reminder-runtime.json" {
			identified = true
		}
	}
	return identified
}
func summarizeLegacy(root string, settings dataCleanupSettings) dataLegacySummary {
	s := dataLegacySummary{Path: root}
	files, err := readDataTree(root)
	if err != nil {
		s.Error = err.Error()
		return s
	}
	var oldest, newest time.Time
	for _, f := range files {
		s.Count++
		s.Bytes += f.Size
		if oldest.IsZero() || f.Modified.Before(oldest) {
			oldest = f.Modified
		}
		if f.Modified.After(newest) {
			newest = f.Modified
		}
	}
	if !oldest.IsZero() {
		s.Oldest = oldest.Format(time.RFC3339)
		s.Newest = newest.Format(time.RFC3339)
	}
	s.Fingerprint = fmt.Sprintf("%d:%d:%d", s.Count, s.Bytes, newest.UnixNano())
	s.Kept = settings.KeptLegacy[strings.ToLower(filepath.Clean(root))] == s.Fingerprint
	return s
}

func collectDataAudioRefs(client []string, complete bool) (map[string]bool, string) {
	refs := map[string]bool{}
	for _, id := range client {
		if isValidCustomSoundID(id) {
			refs[id] = true
		}
	}
	sessionAudioIDs.Range(func(key, value any) bool { refs[key.(string)] = true; return true })
	if !complete {
		return refs, "尚未取得全部提醒方案的音效引用"
	}
	for _, name := range []string{"reminder-runtime.json", "healer-monitor.json"} {
		path := filepath.Join(dataRoot(), name)
		b, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !json.Valid(b) {
			return refs, "提醒设置无法完整读取，暂不清理自定义音效"
		}
		for _, id := range soundIDPattern.FindAllString(string(b), -1) {
			refs[id] = true
		}
	}
	return refs, ""
}
func newDataManagedFile(path, relative, category string, info os.FileInfo) dataManagedFile {
	f := dataManagedFile{ID: filepath.ToSlash(relative), Path: path, Name: filepath.Base(path), Category: category, Size: info.Size(), CreatedAt: dataFileCreatedAt(info).Format(time.RFC3339), ModifiedAt: info.ModTime().Format(time.RFC3339), Stamp: info.ModTime().UnixNano()}
	if matched := logGeneratedPattern.FindStringSubmatch(f.Name); len(matched) > 1 {
		if date, err := time.ParseInLocation("2006-01-02_15-04-05", matched[1], time.Local); err == nil {
			f.GeneratedAt = date.Format(time.RFC3339)
		}
	}
	if m := captureGeneratedPattern.FindStringSubmatch(f.Name); len(m) > 1 {
		if epoch, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			f.GeneratedAt = time.Unix(epoch, 0).Format(time.RFC3339)
		}
	}
	return f
}
func scanCurrentData(client []string, complete bool) ([]dataManagedFile, error) {
	refs, refProblem := collectDataAudioRefs(client, complete)
	root := dataRoot()
	if _, err := checkedDataPath(root); err != nil {
		return nil, err
	}
	files := []dataManagedFile{}
	if _, err := checkedDataPath(filepath.Join(root, "logs")); err != nil {
		return nil, err
	}
	logs, err := scanManagedLogFiles(filepath.Join(root, "logs"))
	if err != nil {
		return nil, err
	}
	for _, log := range logs {
		info, err := os.Lstat(log.Path)
		if err != nil {
			return nil, err
		}
		f := newDataManagedFile(log.Path, filepath.Join("logs", log.Name), "logs", info)
		if log.Active {
			f.Protected = "本次运行正在使用"
		}
		files = append(files, f)
	}
	for _, category := range []string{"custom-audio", "audio-cache"} {
		dir := filepath.Join(root, category)
		if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
			continue
		}
		if _, err := checkedDataPath(dir); err != nil {
			return nil, err
		}
		err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if info.Mode()&os.ModeSymlink != 0 || dataReparsePoint(info) {
				if entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if entry.IsDir() {
				return nil
			}
			if !info.Mode().IsRegular() {
				return nil
			}
			if len(files) >= 20000 {
				return errors.New("文件超过 20000 个，请先归档部分日志后重试")
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			f := newDataManagedFile(path, rel, category, info)
			if category == "custom-audio" {
				id := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
				ext := strings.ToLower(filepath.Ext(entry.Name()))
				if !isValidCustomSoundID(id) || (ext != ".mp3" && ext != ".wav") {
					return nil
				}
				if refProblem != "" {
					f.Protected = refProblem
				} else if refs[id] {
					f.Protected = "当前设置、保存方案或本次新生成的音效"
				}
			}
			if category == "audio-cache" {
				m := builtinAudioCachePattern.FindStringSubmatch(entry.Name())
				if len(m) != 4 || filepath.Dir(path) != dir {
					return nil
				}
				volume, _ := strconv.Atoi(m[2])
				if volume > 100 {
					return nil
				}
				audio, err := staticFiles.Open(filepath.ToSlash(filepath.Join(embeddedStaticDir, "audio", m[1]+m[3])))
				if err != nil {
					return nil
				}
				audio.Close()
				if _, used := sessionAudioPaths.Load(strings.ToLower(filepath.Clean(path))); used {
					f.Protected = "本次运行正在使用"
				}
			}
			files = append(files, f)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].ID < files[j].ID })
	return files, nil
}
func validateDataFiles(root string, files []dataManagedFile) error {
	for _, file := range files {
		if !pathWithin(root, file.Path) || samePath(root, file.Path) {
			return errors.New("文件不在已确认目录中")
		}
		if _, err := checkedDataPath(file.Path); err != nil {
			return err
		}
		info, err := os.Lstat(file.Path)
		if err != nil || !info.Mode().IsRegular() || info.Size() != file.Size || info.ModTime().UnixNano() != file.Stamp {
			return fmt.Errorf("文件已变化，请重新扫描：%s", file.Path)
		}
	}
	return nil
}
func newDataPlan(root string, legacy bool, files []dataManagedFile) (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for key, plan := range dataPlans {
		if time.Since(plan.At) > 10*time.Minute {
			delete(dataPlans, key)
		}
	}
	if len(dataPlans) >= 12 {
		for key := range dataPlans {
			delete(dataPlans, key)
			break
		}
	}
	token := hex.EncodeToString(b)
	dataPlans[token] = dataCleanupPlan{Root: root, Legacy: legacy, At: time.Now(), Files: files}
	return token, nil
}
func selectedDataPlan(request dataManagementRequest) (dataCleanupPlan, []dataManagedFile, error) {
	plan, ok := dataPlans[request.Token]
	if !ok || time.Since(plan.At) > 10*time.Minute {
		return plan, nil, errors.New("扫描结果已过期，请重新扫描")
	}
	ids := map[string]bool{}
	for _, id := range request.IDs {
		ids[id] = true
	}
	files := []dataManagedFile{}
	for _, file := range plan.Files {
		if ids[file.ID] {
			if file.Protected != "" {
				return plan, nil, errors.New("所选文件正在使用")
			}
			files = append(files, file)
			delete(ids, file.ID)
		}
	}
	if len(ids) > 0 || len(files) == 0 {
		return plan, nil, errors.New("请选择本次扫描中的可清理文件")
	}
	return plan, files, validateDataFiles(plan.Root, files)
}

func handleDataManagement(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if !isLoopbackRequest(r) {
		writeLogCleanupError(w, 403, errors.New("仅允许从本机管理数据"))
		return
	}
	if r.Method == http.MethodGet {
		settings, err := readDataCleanupSettings()
		if err != nil {
			writeLogCleanupError(w, 500, err)
			return
		}
		logs, err := scanManagedLogFiles(filepath.Join(dataRoot(), "logs"))
		if err != nil {
			writeLogCleanupError(w, 500, err)
			return
		}
		prompt, large, old := dataPromptNeeded(logs, settings, time.Now())
		legacy := []dataLegacySummary{}
		legacyPrompt := false
		for _, root := range knownLegacyDataRoots(settings) {
			s := summarizeLegacy(root, settings)
			legacy = append(legacy, s)
			if s.Count > 0 && !s.Kept {
				legacyPrompt = true
			}
		}
		location, err := readDataLocation()
		if err != nil {
			writeLogCleanupError(w, 500, err)
			return
		}
		var bytes int64
		for _, file := range logs {
			bytes += file.Size
		}
		writeLogCleanupJSON(w, 200, map[string]any{"directory": dataRoot(), "defaultDirectory": filepath.Join(dataExecutableDir(), "data"), "settings": settings, "location": location, "logCount": len(logs), "logBytes": bytes, "shouldPrompt": prompt, "exceedsSize": large, "exceedsAge": old, "legacyPrompt": legacyPrompt, "legacy": legacy})
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		writeLogCleanupError(w, 405, errors.New("method not allowed"))
		return
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		writeLogCleanupError(w, 415, errors.New("需要 JSON 请求"))
		return
	}
	var req dataManagementRequest
	decoder := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeLogCleanupError(w, 400, errors.New("数据管理请求无效"))
		return
	}
	if req.Action == "choose-folder" {
		folder, err := dataChooseFolder()
		if err != nil {
			writeLogCleanupError(w, 500, err)
			return
		}
		writeLogCleanupJSON(w, 200, map[string]string{"path": folder})
		return
	}
	dataManagementMu.Lock()
	defer dataManagementMu.Unlock()
	result, err := performDataManagement(req)
	if err != nil {
		writeLogCleanupError(w, 400, err)
		return
	}
	writeLogCleanupJSON(w, 200, result)
}
func performDataManagement(req dataManagementRequest) (any, error) {
	switch req.Action {
	case "settings":
		if req.Settings == nil {
			return nil, errors.New("缺少提示设置")
		}
		previous, err := readDataCleanupSettings()
		if err != nil {
			return nil, err
		}
		s := *req.Settings
		s.KeptLegacy = previous.KeptLegacy
		s.ExtraLegacy = previous.ExtraLegacy
		return map[string]string{"message": "提示条件已保存；只提示，不会自动删除。"}, saveDataCleanupSettings(s)
	case "scan":
		files, err := scanCurrentData(req.AudioRefs, req.RefsComplete)
		if err != nil {
			return nil, err
		}
		token, err := newDataPlan(dataRoot(), false, files)
		return map[string]any{"token": token, "directory": dataRoot(), "files": files}, err
	case "legacy-add":
		root, err := checkedDataPath(req.Root)
		if err != nil {
			return nil, err
		}
		if !isLegacyDataRoot(root) || pathWithin(root, dataRoot()) || pathWithin(dataRoot(), root) {
			return nil, errors.New("请选择独立的旧版软件数据目录，不能包含其他文件或当前数据目录")
		}
		s, err := readDataCleanupSettings()
		if err != nil {
			return nil, err
		}
		s.ExtraLegacy = append(s.ExtraLegacy, root)
		return map[string]string{"message": "已加入旧目录检查。"}, saveDataCleanupSettings(s)
	case "legacy-keep", "legacy-scan":
		s, err := readDataCleanupSettings()
		if err != nil {
			return nil, err
		}
		known := false
		for _, root := range knownLegacyDataRoots(s) {
			if samePath(root, req.Root) {
				known = true
				break
			}
		}
		if !known {
			return nil, errors.New("旧目录已变化或不在软件数据目录列表中")
		}
		if req.Action == "legacy-keep" {
			summary := summarizeLegacy(req.Root, s)
			s.KeptLegacy[strings.ToLower(filepath.Clean(req.Root))] = summary.Fingerprint
			return map[string]string{"message": "已保留该目录；有新增数据时会再次提醒。"}, saveDataCleanupSettings(s)
		}
		tree, err := readDataTree(req.Root)
		if err != nil {
			return nil, err
		}
		files := []dataManagedFile{}
		duplicates := 0
		for _, item := range tree {
			path := filepath.Join(req.Root, item.Relative)
			info, err := os.Lstat(path)
			if err != nil {
				return nil, err
			}
			f := newDataManagedFile(path, item.Relative, "legacy", info)
			other := filepath.Join(dataRoot(), item.Relative)
			if otherInfo, err := os.Stat(other); err == nil && otherInfo.Mode().IsRegular() && otherInfo.Size() == item.Size {
				a, e1 := dataFileHash(path)
				b, e2 := dataFileHash(other)
				if e1 == nil && e2 == nil && a == b {
					f.Duplicate = true
					duplicates++
				}
			}
			files = append(files, f)
		}
		token, err := newDataPlan(req.Root, true, files)
		return map[string]any{"token": token, "directory": req.Root, "files": files, "duplicateCount": duplicates}, err
	case "recycle":
		plan, files, err := selectedDataPlan(req)
		if err != nil {
			return nil, err
		}
		if plan.Legacy {
			if !isLegacyDataRoot(plan.Root) || pathWithin(dataRoot(), plan.Root) || pathWithin(plan.Root, dataRoot()) {
				return nil, errors.New("旧目录内容或位置已变化，请重新扫描")
			}
			if err := waitForDataProfile(plan.Root); err != nil {
				return nil, err
			}
			for _, f := range files {
				if f.Duplicate {
					a, e1 := dataFileHash(f.Path)
					b, e2 := dataFileHash(filepath.Join(dataRoot(), filepath.FromSlash(f.ID)))
					if e1 != nil || e2 != nil || a != b {
						return nil, fmt.Errorf("已核对副本发生变化，请重新扫描：%s", f.Path)
					}
				}
			}
		}
		if !plan.Legacy {
			current, err := scanCurrentData(req.AudioRefs, req.RefsComplete)
			if err != nil {
				return nil, err
			}
			allowed := map[string]bool{}
			for _, f := range current {
				allowed[f.ID] = f.Protected == ""
			}
			for _, f := range files {
				if !allowed[f.ID] {
					return nil, fmt.Errorf("文件已被使用，请重新扫描：%s", f.Name)
				}
			}
		}
		paths := []string{}
		var bytes int64
		for _, file := range files {
			paths = append(paths, file.Path)
			bytes += file.Size
		}
		if err = dataRecycleFiles(paths); err != nil {
			return nil, fmt.Errorf("回收操作未全部完成，请重新扫描核对：%w", err)
		}
		delete(dataPlans, req.Token)
		return map[string]any{"count": len(paths), "bytes": bytes, "message": "所选文件已移入回收站；手动清空回收站后才能释放磁盘空间。"}, nil
	case "legacy-move":
		plan, ok := dataPlans[req.Token]
		if !ok || !plan.Legacy || time.Since(plan.At) > 10*time.Minute {
			return nil, errors.New("请先检查旧目录副本")
		}
		if err := validateDataFiles(plan.Root, plan.Files); err != nil {
			return nil, err
		}
		target, err := validateDataDestination(plan.Root, req.Target, true)
		if err != nil {
			return nil, err
		}
		if pathWithin(dataRoot(), target) || pathWithin(target, dataRoot()) {
			return nil, errors.New("旧数据请移至独立备份文件夹，不要覆盖当前配置")
		}
		if err = waitForDataProfile(plan.Root); err != nil {
			return nil, err
		}
		moved, err := moveDataTree(plan.Root, target, nil)
		delete(dataPlans, req.Token)
		if err != nil {
			return nil, err
		}
		return map[string]any{"count": moved, "message": "旧数据已校验并移动，原文件已移除。", "directory": target}, nil
	case "location":
		location, err := readDataLocation()
		if err != nil {
			return nil, err
		}
		target, err := validateDataDestination(dataRoot(), req.Target, true)
		if err != nil {
			return nil, err
		}
		if err = os.MkdirAll(target, 0755); err != nil {
			return nil, err
		}
		probe, err := os.CreateTemp(target, ".write-check-*")
		if err != nil {
			return nil, err
		}
		name := probe.Name()
		probe.Close()
		if err = os.Remove(name); err != nil {
			return nil, err
		}
		location.Pending = &dataMovePlan{Source: dataRoot(), Target: target}
		location.LastError = ""
		return map[string]string{"message": "已安排迁移。完全退出软件后重新启动，将校验并移动全部 data 文件。"}, writeDataJSON(dataLocationFile(), location)
	case "cancel-location":
		location, err := readDataLocation()
		if err != nil {
			return nil, err
		}
		location.Pending = nil
		location.LastError = ""
		return map[string]string{"message": "已取消待执行的迁移。"}, writeDataJSON(dataLocationFile(), location)
	}
	return nil, errors.New("未知数据管理操作")
}
