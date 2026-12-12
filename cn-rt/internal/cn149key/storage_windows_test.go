package cn149key

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestCN149DeviceCodePersists(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	var wg sync.WaitGroup
	codes := make([]string, 8)
	errs := make([]error, len(codes))
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], errs[i] = LocalDeviceCode()
		}()
	}
	wg.Wait()
	for i, code := range codes {
		if errs[i] != nil || code == "" || code != codes[0] {
			t.Fatalf("device identity changed across concurrent requests: %v", errs[i])
		}
	}
	var config Config
	config[0] = 17
	activation, err := SealForDevice(config, codes[0])
	if err != nil {
		t.Fatal(err)
	}
	got, err := OpenLocalActivation(activation)
	if err != nil || got != config {
		t.Fatal("persisted device identity could not open its activation")
	}
}

func TestDeviceCodeAfterBriefSharingViolation(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	want, err := LocalDeviceCode()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := PrivateDir()
	if err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(filepath.Join(dir, deviceFile))
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	released := make(chan error, 1)
	time.AfterFunc(15*time.Millisecond, func() { released <- windows.CloseHandle(handle) })
	got, err := LocalDeviceCode()
	if closeErr := <-released; closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || got != want {
		t.Fatalf("could not reuse identity after transient lock: %v", err)
	}
}

func TestDeviceCodePreservesUnreadableIdentity(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir, err := PrivateDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, deviceFile)
	const broken = "invalid test data"
	if err := os.WriteFile(path, []byte(broken), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LocalDeviceCode(); err == nil {
		t.Fatal("invalid identity accepted")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != broken {
		t.Fatal("existing identity was overwritten")
	}
}
