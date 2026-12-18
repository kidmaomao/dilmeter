package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCN149InitialDamageSource(t *testing.T) {
	cases := []struct {
		saved cn149DamageMode
		ready bool
		want  cn149DamageMode
	}{
		{"", false, cn149DamageEstimate},
		{"", true, cn149DamageEstimate},
		{cn149DamageEstimate, true, cn149DamageEstimate},
		{cn149DamageRaw, false, cn149DamageEstimate},
		{cn149DamageRaw, true, cn149DamageRaw},
	}
	for _, tc := range cases {
		if got := initialCN149DamageMode(tc.saved, tc.ready); got != tc.want {
			t.Fatalf("saved %q ready=%v: got %q, want %q", tc.saved, tc.ready, got, tc.want)
		}
	}
}

func TestCN149DamageModeIsPersisted(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("config.yaml", []byte("accelerator_mode: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var publisher eventPublisher
	publisher.setCN149DamageMode(cn149DamageRaw)

	update := httptest.NewRequest(http.MethodPut, "/api/cn149_damage_mode", strings.NewReader("{\"mode\":\"estimate\"}"))
	response := httptest.NewRecorder()
	publisher.handleCN149DamageMode(response, update)
	if response.Code != http.StatusOK || *publisher.cn149DamageMode.Load() != cn149DamageEstimate {
		t.Fatalf("the mode was not applied: HTTP %d", response.Code)
	}
	if saved := loadConfig(); saved.CN149DamageMode != string(cn149DamageEstimate) || !saved.AcceleratorMode {
		t.Fatalf("the mode or existing settings were not saved")
	}

	invalid := httptest.NewRequest(http.MethodPut, "/api/cn149_damage_mode", strings.NewReader("{\"mode\":\"unknown\"}"))
	response = httptest.NewRecorder()
	publisher.handleCN149DamageMode(response, invalid)
	if response.Code != http.StatusBadRequest || *publisher.cn149DamageMode.Load() != cn149DamageEstimate {
		t.Fatal("an invalid request changed the active source")
	}
}

func TestCN149RawRequiresLocalConsentAndValidActivation(t *testing.T) {
	t.Chdir(t.TempDir())
	var publisher eventPublisher
	publisher.setCN149DamageMode(cn149DamageEstimate)
	for _, tc := range []struct {
		name, authority, origin, body string
		want                          int
	}{
		{"foreign host", "example.com", "", `{"mode":"raw","riskAccepted":true}`, http.StatusForbidden},
		{"foreign origin", "127.0.0.1:8030", "https://example.com", `{"mode":"raw","riskAccepted":true}`, http.StatusForbidden},
		{"missing consent", "127.0.0.1:8030", "", `{"mode":"raw"}`, http.StatusForbidden},
		{"reuse without consent", "127.0.0.1:8030", "", `{"mode":"raw","reuseSaved":true}`, http.StatusForbidden},
		{"reuse foreign origin", "127.0.0.1:8030", "https://example.com", `{"mode":"raw","riskAccepted":true,"reuseSaved":true}`, http.StatusForbidden},
		{"reuse with new code", "127.0.0.1:8030", "", `{"mode":"raw","riskAccepted":true,"reuseSaved":true,"activation":"invalid"}`, http.StatusBadRequest},
		{"wrong activation", "127.0.0.1:8030", "http://127.0.0.1:8030", `{"mode":"raw","riskAccepted":true,"activation":"invalid","unlockCode":"invalid"}`, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPut, "http://"+tc.authority+"/api/cn149_damage_mode", strings.NewReader(tc.body))
			request.RemoteAddr = "127.0.0.1:40321"
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Origin", tc.origin)
			response := httptest.NewRecorder()
			publisher.handleCN149DamageMode(response, request)
			if response.Code != tc.want || *publisher.cn149DamageMode.Load() != cn149DamageEstimate {
				t.Fatalf("status=%d, want=%d, mode=%q", response.Code, tc.want, *publisher.cn149DamageMode.Load())
			}
		})
	}
}
