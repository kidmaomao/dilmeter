package cn149key

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

func TestCN149DeviceActivation(t *testing.T) {
	codeFor := func() *ecdh.PrivateKey {
		t.Helper()
		key, err := ecdh.X25519().GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	device := codeFor()
	otherDevice := codeFor()
	var config Config
	for i := range config {
		config[i] = byte(32 + i)
	}
	code, err := SealForDevice(config, DeviceCode(device.PublicKey()))
	if err != nil {
		t.Fatal(err)
	}
	got, err := OpenForDevice(code+"\n", device)
	if err != nil || got != config {
		t.Fatal("device activation did not reproduce the supplied parameters")
	}
	if _, err := OpenForDevice(code, otherDevice); err == nil {
		t.Fatal("device activation worked on a different device")
	}

	encoding := base64.RawURLEncoding
	payload, err := encoding.DecodeString(strings.TrimPrefix(code, deviceActivationPrefix))
	if err != nil {
		t.Fatal(err)
	}
	payload[len(payload)-1] ^= 1
	if _, err := OpenForDevice(deviceActivationPrefix+encoding.EncodeToString(payload), device); err == nil {
		t.Fatal("modified activation passed verification")
	}
	if _, err := SealForDevice(config, "invalid"); err == nil {
		t.Fatal("accepted a malformed device code")
	}
}
