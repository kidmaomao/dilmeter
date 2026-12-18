//go:build windows

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/prilus/mabidilmeter/internal/cn149key"
)

// Each stage runs with fresh process state, including the packet decoder cache.
// Only the temporary Windows profile and mode preference survive a restart.
func TestCN149SavedActivationAcrossRestarts(t *testing.T) {
	const stageEnv = "DILMETER_TEST_ACTIVATION_STAGE"
	stage := os.Getenv(stageEnv)
	if stage == "" {
		root := t.TempDir()
		t.Setenv("LOCALAPPDATA", root)
		if err := os.WriteFile(filepath.Join(root, "config.yaml"), []byte("accelerator_mode: true\n"), 0600); err != nil {
			t.Fatal(err)
		}
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"activate", "resume", "reuse", "check"} {
			cmd := exec.Command(exe, "-test.run=^TestCN149SavedActivationAcrossRestarts$")
			cmd.Dir = root
			cmd.Env = append(os.Environ(), stageEnv+"="+name)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("stage %s: %v\n%s", name, err, out)
			}
		}
		return
	}

	cwd, err := os.Getwd()
	if err != nil || !strings.EqualFold(cwd, os.Getenv("LOCALAPPDATA")) || !strings.HasPrefix(cwd, os.TempDir()) {
		t.Fatal("expected isolated temporary profile")
	}
	var pub eventPublisher
	pub.setCN149DamageMode(restoreCN149DamageMode(loadConfig().CN149DamageMode))
	request := func(payload string, status int, mode cn149DamageMode, ready bool) {
		t.Helper()
		method := http.MethodPut
		if payload == "" {
			method = http.MethodGet
		}
		r := httptest.NewRequest(method, "http://127.0.0.1:8030/api/cn149_damage_mode", strings.NewReader(payload))
		r.RemoteAddr = "127.0.0.1:40321"
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://127.0.0.1:8030")
		w := httptest.NewRecorder()
		pub.handleCN149DamageMode(w, r)
		if w.Code != status || *pub.cn149DamageMode.Load() != mode {
			t.Fatalf("unexpected status %d or selected mode %s", w.Code, *pub.cn149DamageMode.Load())
		}
		if status != http.StatusOK {
			return
		}
		var state struct {
			Mode  cn149DamageMode `json:"mode"`
			Ready bool            `json:"privateConfigReady"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &state); err != nil || state.Mode != mode || state.Ready != ready {
			t.Fatal("incorrect activation status")
		}
		if method == http.MethodPut {
			cfg := loadConfig()
			if !cfg.AcceleratorMode || cfg.CN149DamageMode != string(mode) {
				t.Fatal("mode not saved correctly")
			}
		}
	}
	const reuse = `{"mode":"raw","riskAccepted":true,"reuseSaved":true}`
	const estimate = `{"mode":"estimate"}`
	dir, err := cn149key.PrivateDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "cn149-damage.dpapi")
	stored := func() []byte {
		b, err := os.ReadFile(path)
		if err != nil || len(b) == 0 {
			t.Fatal("missing protected test configuration")
		}
		return b
	}
	switch stage {
	case "activate":
		request("", 200, cn149DamageEstimate, false)
		request(reuse, 409, cn149DamageEstimate, false)
		code, err := cn149key.LocalDeviceCode()
		if err != nil {
			t.Fatal(err)
		}
		var synthetic cn149key.Config
		synthetic[0] = 91
		token, err := cn149key.SealForDevice(synthetic, code)
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(cn149DamageModeRequest{Mode: cn149DamageRaw, RiskAccepted: true, Activation: token})
		if err != nil {
			t.Fatal(err)
		}
		request(string(body), 200, cn149DamageRaw, true)
		yaml, err := os.ReadFile("config.yaml")
		if err != nil || bytes.Contains(yaml, []byte(token)) || bytes.Contains(yaml, []byte(code)) {
			t.Fatal("unexpected activation data in preferences")
		}
		original := stored()
		request(estimate, 200, cn149DamageEstimate, true)
		request(reuse, 200, cn149DamageRaw, true)
		if !bytes.Equal(original, stored()) {
			t.Fatal("switching modes rewrote saved configuration")
		}
	case "resume":
		request("", 200, cn149DamageRaw, true)
		request(estimate, 200, cn149DamageEstimate, true)
	case "reuse":
		request("", 200, cn149DamageEstimate, true)
		original := stored()
		request(`{"mode":"raw","riskAccepted":true,"activation":"invalid"}`, 422, cn149DamageEstimate, true)
		request(reuse, 200, cn149DamageRaw, true)
		if !bytes.Equal(original, stored()) {
			t.Fatal("saved activation changed")
		}
	case "check":
		request("", 200, cn149DamageRaw, true)
		request(estimate, 200, cn149DamageEstimate, true)
		if err := os.Rename(path, path+".test-backup"); err != nil {
			t.Fatal(err)
		}
		request(reuse, 409, cn149DamageEstimate, false)
		request("", 200, cn149DamageEstimate, false)
		if err := os.Rename(path+".test-backup", path); err != nil {
			t.Fatal(err)
		}
		request(reuse, 200, cn149DamageRaw, true)
	}
}
