package cn149key

import (
	"sync"
	"testing"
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
