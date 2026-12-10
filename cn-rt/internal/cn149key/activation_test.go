package cn149key

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestCN149Activation(t *testing.T) {
	var config Config
	for i := range config {
		config[i] = byte(i + 32)
	}
	activation, unlock, err := Seal(config)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Open(" "+activation+"\r\n", unlock+"\n")
	if err != nil || got != config {
		t.Fatal("activation did not reproduce the original parameters")
	}

	_, wrongUnlock, err := Seal(config)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(activation, prefix))
	if err != nil {
		t.Fatal(err)
	}
	sealed[len(sealed)-1] ^= 1
	tampered := prefix + base64.RawURLEncoding.EncodeToString(sealed)

	for name, tc := range map[string]struct{ activation, unlock string }{
		"wrong unlock code": {activation, wrongUnlock},
		"changed tag":       {tampered, unlock},
		"changed version":   {strings.Replace(activation, "V1.", "V2.", 1), unlock},
		"missing unlock":    {activation, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Open(tc.activation, tc.unlock); err == nil {
				t.Fatal("accepted invalid activation")
			}
		})
	}
}
