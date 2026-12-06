package main

import (
	"bytes"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func dataTestRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	exe := t.TempDir()
	oldRoot, oldExe, oldPlans, oldRecycle := dataRoot, dataExecutableDir, dataPlans, dataRecycleFiles
	dataRoot = func() string { return root }
	dataExecutableDir = func() string { return exe }
	dataPlans = map[string]dataCleanupPlan{}
	t.Cleanup(func() {
		dataRoot, dataExecutableDir, dataPlans, dataRecycleFiles = oldRoot, oldExe, oldPlans, oldRecycle
	})
	return root
}
func dataTestFile(t *testing.T, root, name, body string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestDataPromptUserConditions(t *testing.T) {
	now := time.Now()
	files := []managedLogFile{{Size: 2 << 30, Modified: now.AddDate(0, 0, -31)}}
	for _, tc := range []struct {
		s    dataCleanupSettings
		want bool
	}{
		{dataCleanupSettings{PromptEnabled: true, SizeGB: 1, AgeDays: 60, Match: "any"}, true},
		{dataCleanupSettings{PromptEnabled: true, SizeGB: 1, AgeDays: 60, Match: "all"}, false},
		{dataCleanupSettings{PromptEnabled: true, SizeGB: 0, AgeDays: 30, Match: "all"}, true},
		{dataCleanupSettings{PromptEnabled: true, SizeGB: 0, AgeDays: 0, Match: "all"}, false},
		{dataCleanupSettings{PromptEnabled: false, SizeGB: 1, AgeDays: 30, Match: "any"}, false},
	} {
		got, _, _ := dataPromptNeeded(files, tc.s, now)
		if got != tc.want {
			t.Fatalf("settings=%+v got=%v", tc.s, got)
		}
	}
	files[0].Active = true
	got, _, _ := dataPromptNeeded(files, dataCleanupSettings{PromptEnabled: true, AgeDays: 1, Match: "any"}, now)
	if got {
		t.Fatal("active log cannot be old-file trigger")
	}
}
func TestDataScanProtectsReferencedAudioAndExcludesUserData(t *testing.T) {
	root := dataTestRoot(t)
	used, profile, unused := strings.Repeat("a", 64), strings.Repeat("b", 64), strings.Repeat("c", 64)
	dataTestFile(t, root, "reminder-runtime.json", `{"sound":"`+used+`"}`)
	for _, id := range []string{used, profile, unused} {
		dataTestFile(t, root, "custom-audio/"+id+".mp3", "audio")
	}
	dataTestFile(t, root, "custom-audio/user-note.txt", "private")
	dataTestFile(t, root, "resource-pack/active-region.txt", "tw")
	dataTestFile(t, root, "webview2/localstorage.db", "record")
	dataTestFile(t, root, "audio-cache/my-personal.wav", "private")
	dataTestFile(t, root, "audio-cache/boss-miel-laser-v50.wav", "cache")
	for name := range currentActiveLogNames() {
		dataTestFile(t, root, "logs/"+name, "active")
	}
	dataTestFile(t, root, "logs/packet_capture_1796214650.pcapng", "historic")
	files, err := scanCurrentData([]string{profile}, true)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]dataManagedFile{}
	for _, f := range files {
		seen[f.ID] = f
		if strings.Contains(f.ID, "my-personal") || strings.Contains(f.ID, "webview") || strings.Contains(f.ID, "resource-pack") {
			t.Fatal("user data exposed to cleanup", f.ID)
		}
	}
	if seen["custom-audio/"+used+".mp3"].Protected == "" || seen["custom-audio/"+profile+".mp3"].Protected == "" || seen["custom-audio/"+unused+".mp3"].Protected != "" {
		t.Fatal("audio references not respected")
	}
	if seen["logs/packet_capture_1796214650.pcapng"].GeneratedAt == "" {
		t.Fatal("capture date missing")
	}
	for name := range currentActiveLogNames() {
		if seen["logs/"+name].Protected == "" {
			t.Fatal("active log unprotected")
		}
	}
	files, err = scanCurrentData(nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f.Category == "custom-audio" && f.Protected == "" {
			t.Fatal("failed references exposed audio")
		}
	}
}
func TestDataCleanupRevalidatesTokenFileAndNewAudioReference(t *testing.T) {
	root := dataTestRoot(t)
	id := strings.Repeat("e", 64)
	path := dataTestFile(t, root, "custom-audio/"+id+".mp3", "unused")
	files, err := scanCurrentData(nil, true)
	if err != nil {
		t.Fatal(err)
	}
	token, _ := newDataPlan(root, false, files)
	calls := 0
	dataRecycleFiles = func(paths []string) error {
		calls++
		if len(paths) != 1 || paths[0] != path {
			t.Fatal(paths)
		}
		return nil
	}
	req := dataManagementRequest{Action: "recycle", Token: token, IDs: []string{"custom-audio/" + id + ".mp3"}, RefsComplete: true, AudioRefs: []string{id}}
	if _, err = performDataManagement(req); err == nil || calls != 0 {
		t.Fatal("newly used sound deleted")
	}
	req.AudioRefs = nil
	if _, err = performDataManagement(req); err != nil || calls != 1 {
		t.Fatalf("cleanup %v calls %d", err, calls)
	}
	if _, err = performDataManagement(req); err == nil {
		t.Fatal("token reusable")
	}
	token, _ = newDataPlan(root, false, files)
	req.Token = token
	dataTestFile(t, root, "custom-audio/"+id+".mp3", "changed size")
	if _, err = performDataManagement(req); err == nil || calls != 1 {
		t.Fatal("changed file deleted")
	}
}
func TestDataMoveVerifiesBeforeRemovingAndPreservesDates(t *testing.T) {
	dataTestRoot(t)
	source := t.TempDir()
	target := filepath.Join(t.TempDir(), "destination")
	old := time.Now().AddDate(0, -3, 0).Truncate(time.Second)
	path := dataTestFile(t, source, "logs/log_2026-01-01_00-00-00.txt", "log")
	os.Chtimes(path, old, old)
	dataTestFile(t, source, "webview2/Default/data", "settings and records")
	committed := false
	n, err := moveDataTree(source, target, func() error {
		if _, err := os.Stat(path); err != nil {
			t.Fatal("removed before commit")
		}
		committed = true
		return nil
	})
	if err != nil || n != 2 || !committed {
		t.Fatalf("move %d %v", n, err)
	}
	if _, err = os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("source was copied instead of moved")
	}
	info, err := os.Stat(filepath.Join(target, "logs/log_2026-01-01_00-00-00.txt"))
	if err != nil || !info.ModTime().Equal(old) {
		t.Fatal("modification date lost")
	}
}
func TestDataMoveConflictAndCommitFailureKeepCompleteSource(t *testing.T) {
	dataTestRoot(t)
	for _, conflict := range []bool{true, false} {
		source := t.TempDir()
		target := t.TempDir()
		path := dataTestFile(t, source, "config.yaml", "original")
		if conflict {
			dataTestFile(t, target, "config.yaml", "different")
		}
		_, err := moveDataTree(source, target, func() error { return errors.New("commit failed") })
		if err == nil {
			t.Fatal("expected failure")
		}
		b, _ := os.ReadFile(path)
		if string(b) != "original" {
			t.Fatal("source changed")
		}
		if conflict {
			b, _ := os.ReadFile(filepath.Join(target, "config.yaml"))
			if string(b) != "different" {
				t.Fatal("target overwritten")
			}
		}
	}
}
func TestDataLocationsRejectOverlapAndKeepMovePendingUntilRestart(t *testing.T) {
	root := dataTestRoot(t)
	dataTestFile(t, root, "config.yaml", "keep")
	for _, target := range []string{root, filepath.Join(root, "nested"), filepath.Dir(root), "relative"} {
		if _, err := performDataManagement(dataManagementRequest{Action: "location", Target: target}); err == nil {
			t.Fatal("invalid location", target)
		}
	}
	target := filepath.Join(t.TempDir(), "new-data")
	if _, err := performDataManagement(dataManagementRequest{Action: "location", Target: target}); err != nil {
		t.Fatal(err)
	}
	location, err := readDataLocation()
	if err != nil || location.Pending == nil || location.Pending.Target != target {
		t.Fatal(location, err)
	}
	if _, err = os.Stat(filepath.Join(root, "config.yaml")); err != nil {
		t.Fatal("moved while app running")
	}
	if _, err = performDataManagement(dataManagementRequest{Action: "cancel-location"}); err != nil {
		t.Fatal(err)
	}
	location, _ = readDataLocation()
	if location.Pending != nil {
		t.Fatal("cancel failed")
	}
}
func TestDataLegacyDuplicatesRecheckedAndKeepIsPersisted(t *testing.T) {
	root := dataTestRoot(t)
	old := t.TempDir()
	dataTestFile(t, root, "config.yaml", "identical")
	dataTestFile(t, old, "config.yaml", "identical")
	dataTestFile(t, old, "logs/log_2026-01-01_00-00-00.txt", "unique")
	if _, err := performDataManagement(dataManagementRequest{Action: "legacy-add", Root: old}); err != nil {
		t.Fatal(err)
	}
	value, err := performDataManagement(dataManagementRequest{Action: "legacy-scan", Root: old})
	if err != nil {
		t.Fatal(err)
	}
	result := value.(map[string]any)
	if result["duplicateCount"].(int) != 1 {
		t.Fatal(result["duplicateCount"])
	}
	calls := 0
	dataRecycleFiles = func([]string) error { calls++; return nil }
	dataTestFile(t, root, "config.yaml", "now different")
	if _, err = performDataManagement(dataManagementRequest{Action: "recycle", Token: result["token"].(string), IDs: []string{"config.yaml"}}); err == nil || calls > 0 {
		t.Fatal("stale duplicate recycled")
	}
	if _, err = performDataManagement(dataManagementRequest{Action: "legacy-keep", Root: old}); err != nil {
		t.Fatal(err)
	}
	settings, _ := readDataCleanupSettings()
	if !summarizeLegacy(old, settings).Kept {
		t.Fatal("keep not saved")
	}
	dataTestFile(t, old, "logs/log_2026-01-02_00-00-00.txt", "new")
	if summarizeLegacy(old, settings).Kept {
		t.Fatal("new legacy data not prompted")
	}
}
func TestDataManagementHTTPRejectsRemoteAndNonJSON(t *testing.T) {
	dataTestRoot(t)
	for _, tc := range []struct {
		address, ctype string
		want           int
	}{{"192.168.1.2:2000", "application/json", 403}, {"127.0.0.1:2000", "text/plain", 415}, {"127.0.0.1:2000", "application/json", 400}} {
		r := httptest.NewRequest("POST", "http://localhost/api/data_management", bytes.NewBufferString(`{"action":"recycle","token":"invalid","ids":["../../secret"]}`))
		r.RemoteAddr = tc.address
		r.Header.Set("Content-Type", tc.ctype)
		w := httptest.NewRecorder()
		handleDataManagement(w, r)
		if w.Code != tc.want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
func TestDataMoveRejectsDirectoryLinks(t *testing.T) {
	dataTestRoot(t)
	source := t.TempDir()
	outside := t.TempDir()
	path := dataTestFile(t, outside, "secret", "untouched")
	if err := os.Symlink(outside, filepath.Join(source, "link")); err != nil {
		t.Skip("symlink privilege unavailable")
	}
	if _, err := moveDataTree(source, filepath.Join(t.TempDir(), "target"), nil); err == nil {
		t.Fatal("followed external link")
	}
	if b, _ := os.ReadFile(path); string(b) != "untouched" {
		t.Fatal("outside changed")
	}
}
