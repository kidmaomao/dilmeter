package main

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"
)

const emptySkillOverlayState = `{"type":"skill-state","at":0,"items":[]}`

var skillOverlayState = struct {
	sync.RWMutex
	revision      uint64
	data          []byte
	listeners     map[chan []byte]bool
	liveData      []byte
	previews      map[string]reminderPreviewState
	burstPreview  *nativeBossMechanicOverlayItem
	bossPreviews  map[string]nativeBossMechanicOverlayItem
	healthPreview *nativeTargetHealthOverlayItem
}{data: []byte(emptySkillOverlayState)}

func setSkillOverlayState(data []byte) bool {
	return setSkillOverlayStateAt(data, time.Now().UnixMilli())
}

func setSkillOverlayStateAt(data []byte, nowMs int64) bool {
	if len(data) == 0 || !json.Valid(data) {
		return false
	}
	var message nativeSkillOverlayMessage
	if json.Unmarshal(data, &message) != nil {
		return false
	}
	skillOverlayState.Lock()
	skillOverlayState.liveData = append(skillOverlayState.liveData[:0], data...)
	message = composeSkillOverlayStateLocked(nowMs)
	skillOverlayState.Unlock()
	setNativeSkillOverlayActive(nativeSkillOverlayMessageVisible(message, nowMs))
	refreshWebViewReminderHitRegions()
	return true
}

func nativeSkillOverlayMessageVisible(message nativeSkillOverlayMessage, nowMs int64) bool {
	for _, item := range message.Items {
		if item.PreviewExpiresAtMs > nowMs {
			return true
		}
	}
	if message.AimReminder != nil && message.AimReminder.PreviewExpiresAtMs > nowMs {
		return true
	}
	for _, item := range message.EffectTimers {
		if item.PreviewExpiresAtMs > nowMs {
			return true
		}
	}
	for _, item := range message.StackAlerts {
		if item.PreviewExpiresAtMs > nowMs {
			return true
		}
	}
	for _, item := range message.Mechanics {
		if item.PreviewExpiresAtMs > nowMs {
			return true
		}
	}
	if target := message.TargetHealth; target != nil && target.MaximumHealth > 0 && target.CurrentHealth >= 0 &&
		(target.PreviewEndsAt == 0 || target.PreviewEndsAt > nowMs) {
		return true
	}
	if !message.Settings.OverlayEnabled && message.Settings.Opacity != 0 {
		return false
	}
	if message.AimReminder != nil && (message.AimReminder.PreviewExpiresAtMs == 0 || message.AimReminder.PreviewExpiresAtMs > nowMs) && (message.AimReminder.Active || message.AimReminder.AlwaysVisible) {
		return true
	}
	for _, item := range message.EffectTimers {
		if (item.PreviewExpiresAtMs == 0 || item.PreviewExpiresAtMs > nowMs) && item.Enabled && (item.AlwaysVisible || item.EndsAtMs > nowMs) {
			return true
		}
	}
	for _, item := range message.Mechanics {
		if item.EndsAtMs > nowMs {
			return true
		}
	}
	for _, item := range message.StackAlerts {
		if (item.PreviewExpiresAtMs == 0 || item.PreviewExpiresAtMs > nowMs) && (item.Persistent || item.EndsAtMs > nowMs) {
			return true
		}
	}
	for _, item := range message.Items {
		if nativeSkillReminderItemVisible(item, nowMs) {
			return true
		}
	}
	return false
}

// handleSkillOverlayState bridges the main report and native overlay window.
// Keeping the latest state server-side lets rendering resume without waiting
// for the next skill event.
func handleSkillOverlayState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
		skillOverlayState.RLock()
		data := append([]byte(nil), skillOverlayState.data...)
		skillOverlayState.RUnlock()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write(data)
	case http.MethodPut:
		data, err := io.ReadAll(io.LimitReader(r.Body, 256*1024))
		if err != nil || !setSkillOverlayState(data) {
			http.Error(w, "invalid overlay state", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, PUT")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func nativeSkillReminderItemVisible(item nativeSkillOverlayItem, nowMs int64) bool {
	if item.PreviewExpiresAtMs > 0 {
		return item.PreviewExpiresAtMs > nowMs
	}
	if item.BarOnly {
		return false
	}
	if item.EnergyGate {
		// The charging gauge must not keep a completed one-shot alert open.
		if item.EnergyReady && hasFullEnergyMode(item.SkillID) && item.FullEnergyMode == "once" {
			elapsed := nowMs - item.EnergyReadyAtMs
			return item.EnergyReadyAtMs > 0 && elapsed >= 0 && elapsed < fullEnergyFlashMs
		}
		return item.AlwaysVisible || item.EnergyReady
	}
	if item.ProgressObserved != nil {
		progress, threshold := 0.0, 95.0
		if item.ProgressPercent != nil {
			progress = *item.ProgressPercent
		}
		if item.ProgressThresholdPercent != nil {
			threshold = *item.ProgressThresholdPercent
		}
		return item.AlwaysVisible || (*item.ProgressObserved && progress >= threshold)
	}
	return item.AlwaysVisible || (item.ReadyAtMs > 0 && nowMs >= item.ReadyAtMs && nowMs-item.ReadyAtMs < 2600)
}
