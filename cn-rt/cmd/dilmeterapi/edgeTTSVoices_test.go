package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEdgeTTSSelectedVoiceAndRate(t *testing.T) {
	oldSynthesis, oldDir := synthesizeEdgeTTS, customAudioDir
	t.Cleanup(func() { synthesizeEdgeTTS, customAudioDir = oldSynthesis, oldDir })
	dir := t.TempDir()
	customAudioDir = func() string { return dir }
	synthesizeEdgeTTS = func(_ context.Context, text string, rate int, voice string) ([]byte, error) {
		if text != "躲避" || rate != -3 || voice != "zh-CN-YunxiNeural" {
			t.Fatalf("selected voice/rate lost: %s %d", voice, rate)
		}
		return []byte{'I', 'D', '3', 4, 0, 0, 0, 0, 0, 0, 1, 2, 3}, nil
	}
	request := httptest.NewRequest("POST", "/api/edge_tts", strings.NewReader(`{"text":"躲避","rate":-3,"voice":"zh-CN-YunxiNeural"}`))
	request.RemoteAddr = "127.0.0.1:123"
	request.Header.Set("X-Dilmeter-Action", "generate-edge-tts")
	out := httptest.NewRecorder()
	handleEdgeTTS(out, request)
	var result localTTSResponse
	if out.Code != 201 || json.Unmarshal(out.Body.Bytes(), &result) != nil || result.Voice != "zh-CN-YunxiNeural" || result.DisplayName != "云希-躲避.mp3" {
		t.Fatalf("wrong selected voice result: %d %s", out.Code, out.Body.String())
	}
	for _, name := range []string{"../../voice", "zh-CN-XiaoxiaoNeural;cmd", "zh-CN-XiaoxiaoNeural\n", "not-a-voice"} {
		if edgeTTSVoicePattern.MatchString(name) {
			t.Fatalf("invalid voice allowed: %q", name)
		}
	}
	for _, voice := range edgeTTSDefaultVoices {
		if !edgeTTSVoicePattern.MatchString(voice.Name) {
			t.Fatalf("built-in voice rejected: %q", voice.Name)
		}
	}
}
func TestEdgeTTSOnlineVoicesAndFailure(t *testing.T) {
	old := fetchEdgeTTSVoices
	t.Cleanup(func() { fetchEdgeTTSVoices = old })
	fetchEdgeTTSVoices = func(context.Context) ([]localTTSVoice, error) {
		return []localTTSVoice{{Name: "en-US-AriaNeural", Culture: "en-US", Description: "Aria"}}, nil
	}
	request := httptest.NewRequest(http.MethodGet, "/api/edge_tts?check=voices", nil)
	request.RemoteAddr = "127.0.0.1:123"
	out := httptest.NewRecorder()
	handleEdgeTTS(out, request)
	if out.Code != 200 || !strings.Contains(out.Body.String(), "en-US-AriaNeural") {
		t.Fatal("online voices not exposed")
	}
	fetchEdgeTTSVoices = func(context.Context) ([]localTTSVoice, error) { return nil, errors.New("network unavailable") }
	out = httptest.NewRecorder()
	handleEdgeTTS(out, request)
	if out.Code != 502 {
		t.Fatal("refresh failure reported as success")
	}
}
