package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
)

// Verified against the service on 2026-11-30. Refresh exposes all online voices.
var edgeTTSDefaultVoices = []localTTSVoice{
	{Name: "zh-CN-XiaoxiaoNeural", Culture: "zh-CN", Gender: "Female", Description: "晓晓"},
	{Name: "zh-CN-XiaoyiNeural", Culture: "zh-CN", Gender: "Female", Description: "晓伊"},
	{Name: "zh-CN-YunjianNeural", Culture: "zh-CN", Gender: "Male", Description: "云健"},
	{Name: "zh-CN-YunxiNeural", Culture: "zh-CN", Gender: "Male", Description: "云希"},
	{Name: "zh-CN-YunxiaNeural", Culture: "zh-CN", Gender: "Male", Description: "云夏"},
	{Name: "zh-CN-YunyangNeural", Culture: "zh-CN", Gender: "Male", Description: "云扬"},
	{Name: "zh-CN-liaoning-XiaobeiNeural", Culture: "zh-CN-liaoning", Gender: "Female", Description: "晓北"},
	{Name: "zh-CN-shaanxi-XiaoniNeural", Culture: "zh-CN-shaanxi", Gender: "Female", Description: "晓妮"},
	{Name: "zh-HK-HiuGaaiNeural", Culture: "zh-HK", Gender: "Female", Description: "晓佳"},
	{Name: "zh-HK-HiuMaanNeural", Culture: "zh-HK", Gender: "Female", Description: "晓曼"},
	{Name: "zh-HK-WanLungNeural", Culture: "zh-HK", Gender: "Male", Description: "云龙"},
	{Name: "zh-TW-HsiaoChenNeural", Culture: "zh-TW", Gender: "Female", Description: "晓臻"},
	{Name: "zh-TW-HsiaoYuNeural", Culture: "zh-TW", Gender: "Female", Description: "晓雨"},
	{Name: "zh-TW-YunJheNeural", Culture: "zh-TW", Gender: "Male", Description: "云哲"},
}

const edgeTTSVoicesScript = `import asyncio,json,sys
import edge_tts
sys.stdout.buffer.write(json.dumps(asyncio.run(edge_tts.list_voices()), ensure_ascii=False).encode("utf-8"))
`

func edgeTTSVoiceLabel(name string) string {
	for _, voice := range edgeTTSDefaultVoices {
		if voice.Name == name {
			return voice.Description
		}
	}
	return strings.TrimSuffix(name, "Neural")
}

var fetchEdgeTTSVoices = listEdgeTTSVoices

func listEdgeTTSVoices(ctx context.Context) ([]localTTSVoice, error) {
	python, status := detectEdgeTTS(ctx)
	if !status.Ready {
		return nil, errors.New(status.Message)
	}
	var output bytes.Buffer
	cmd := python.command(ctx, edgeTTSVoicesScript)
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		return nil, errors.New("读取在线音色失败，请检查网络；仍可使用已有音色列表")
	}
	var raw []struct{ ShortName, Locale, Gender string }
	if output.Len() > 2<<20 || json.Unmarshal(output.Bytes(), &raw) != nil {
		return nil, errors.New("在线音色列表无效")
	}
	voices := make([]localTTSVoice, 0, len(raw))
	for _, v := range raw {
		if edgeTTSVoicePattern.MatchString(v.ShortName) {
			voices = append(voices, localTTSVoice{Name: v.ShortName, Culture: v.Locale, Gender: v.Gender, Description: edgeTTSVoiceLabel(v.ShortName)})
		}
	}
	if len(voices) == 0 {
		return nil, errors.New("在线音色列表为空")
	}
	sort.Slice(voices, func(i, j int) bool {
		a, b := strings.HasPrefix(voices[i].Culture, "zh-"), strings.HasPrefix(voices[j].Culture, "zh-")
		if a != b {
			return a
		}
		return voices[i].Name < voices[j].Name
	})
	return voices, nil
}
