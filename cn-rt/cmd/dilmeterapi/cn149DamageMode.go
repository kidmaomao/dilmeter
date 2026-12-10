package main

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"gitlab.com/prilus/mabidilmeter/internal/cn149key"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

type cn149DamageMode string

const (
	cn149DamageRaw      cn149DamageMode = "raw"
	cn149DamageEstimate cn149DamageMode = "estimate"
)

type cn149DamageModeRequest struct {
	Mode         cn149DamageMode `json:"mode"`
	RiskAccepted bool            `json:"riskAccepted"`
	Activation   string          `json:"activation"`
	UnlockCode   string          `json:"unlockCode"`
}

func initialCN149DamageMode(saved cn149DamageMode, privateConfigReady bool) cn149DamageMode {
	if saved == cn149DamageRaw && privateConfigReady {
		return cn149DamageRaw
	}
	return cn149DamageEstimate
}

func (t *eventPublisher) setCN149DamageMode(mode cn149DamageMode) {
	current := t.cn149DamageMode.Load()
	if current == nil || *current != mode {
		t.cn149DamageMode.Store(&mode)
	}
}

func (t *eventPublisher) handleCN149DamageMode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	switch r.Method {
	case http.MethodGet:
	case http.MethodPut:
		var request cn149DamageModeRequest
		input := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		if err := input.Decode(&request); err != nil || input.Decode(new(any)) != io.EOF ||
			(request.Mode != cn149DamageRaw && request.Mode != cn149DamageEstimate) {
			http.Error(w, "无效的伤害来源", http.StatusBadRequest)
			return
		}

		t.cn149DamageModeMu.Lock()
		defer t.cn149DamageModeMu.Unlock()
		if request.Mode == cn149DamageRaw && !importCN149DamageKey(w, r, request) {
			return
		}
		if err := updateConfig(func(cfg *config) { cfg.CN149DamageMode = string(request.Mode) }); err != nil {
			http.Error(w, "无法保存伤害来源", http.StatusInternalServerError)
			return
		}
		t.setCN149DamageMode(request.Mode)
	default:
		w.Header().Set("Allow", "GET, PUT")
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	mode := cn149DamageEstimate
	if current := t.cn149DamageMode.Load(); current != nil {
		mode = *current
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(struct {
		Mode               cn149DamageMode `json:"mode"`
		PrivateConfigReady bool            `json:"privateConfigReady"`
	}{mode, packet.HasCN149DamageConfig()})
}

func handleCN149DeviceCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isLocalCN149Request(r) {
		http.Error(w, "请在运行 Dilmeter 的电脑上复制设备码", http.StatusForbidden)
		return
	}
	deviceCode, err := cn149key.LocalDeviceCode()
	if err != nil {
		http.Error(w, "无法读取当前 Windows 用户的设备码", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]string{"deviceCode": deviceCode})
}

func isLocalCN149Request(r *http.Request) bool {
	host := (&url.URL{Host: r.Host}).Hostname()
	origin := r.Header.Get("Origin")
	return isLoopbackRequest(r) && isLoopbackUpdateHost(host) &&
		(origin == "" || strings.EqualFold(origin, "http://"+r.Host))
}

func importCN149DamageKey(w http.ResponseWriter, r *http.Request, request cn149DamageModeRequest) bool {
	if !isLocalCN149Request(r) {
		http.Error(w, "请在运行 Dilmeter 的电脑上输入密钥", http.StatusForbidden)
		return false
	}
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		http.Error(w, "无效的请求格式", http.StatusUnsupportedMediaType)
		return false
	}
	if !request.RiskAccepted {
		http.Error(w, "请先确认使用风险", http.StatusForbidden)
		return false
	}

	var config cn149key.Config
	var err error
	if request.UnlockCode == "" {
		config, err = cn149key.OpenLocalActivation(request.Activation)
	} else {
		// Retain compatibility with the earlier local two-part client.
		config, err = cn149key.Open(request.Activation, request.UnlockCode)
	}
	if err != nil {
		http.Error(w, "激活码无效或不属于当前设备", http.StatusUnprocessableEntity)
		return false
	}
	defer clear(config[:])
	if err := packet.InstallCN149DamageConfig(config); err != nil {
		http.Error(w, "无法保存当前 Windows 用户的密钥配置", http.StatusInternalServerError)
		return false
	}
	return true
}
