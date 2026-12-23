package main

import (
	"math"
	"strconv"
)

const dorchaMasterySkillID = uint16(27000)
const dorchaStatID = uint32(196)

type dorchaQuantityState struct {
	Observed      bool
	Quantity      float64
	Below         bool
	StartedAtMs   int64
	Generation    uint64
	SoundDueAtMs  int64
	LastSoundAtMs int64
}

func nativeDorchaThreshold(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 1 || value > 15 {
		return 3
	}
	return math.Round(value)
}

// Preserve explicit zero for players who want an immediate sound or no lockout.
func dorchaSeconds(value *float64, fallback float64) float64 {
	if value == nil || math.IsNaN(*value) || math.IsInf(*value, 0) {
		return fallback
	}
	return math.Round(max(0, min(86400, *value))*10) / 10
}

func (rule *nativeSkillCooldownRule) normalizeDorcha() {
	// The old default was a single threshold of 3 for both notifications.
	legacy := rule.QuantitySoundThreshold == 0 && rule.QuantitySoundDelaySeconds == nil && rule.QuantitySoundCooldownSeconds == nil
	if (legacy && rule.QuantityThreshold == 3) || !(rule.QuantityThreshold >= 1 && rule.QuantityThreshold <= 15) {
		rule.QuantityThreshold = 5
	}
	rule.QuantityThreshold = nativeDorchaThreshold(rule.QuantityThreshold)
	rule.QuantitySoundThreshold = nativeDorchaThreshold(rule.QuantitySoundThreshold)
	if legacy {
		rule.QuantitySoundThreshold = min(rule.QuantitySoundThreshold, rule.QuantityThreshold)
	}
	delay := dorchaSeconds(rule.QuantitySoundDelaySeconds, 0.5)
	cooldown := dorchaSeconds(rule.QuantitySoundCooldownSeconds, 10)
	rule.QuantitySoundDelaySeconds, rule.QuantitySoundCooldownSeconds = &delay, &cooldown
}

func nativeDorchaScalePercent(value int) int {
	if value <= 0 {
		return 100
	}
	return max(50, min(200, value))
}

func nativeDorchaQuantityText(value float64) string {
	return strconv.FormatFloat(math.Floor(value*100)/100, 'f', -1, 64)
}

func (rule nativeSkillCooldownRule) dorchaSoundEnabled() bool {
	return rule.Enabled && !rule.BarOnly && (rule.SoundMode == "default" || (rule.SoundMode == "custom" && rule.CustomSoundID != ""))
}

// Settings sync also runs on target changes. Keep the live quantity and last
// sound time, and never treat a threshold edit as a new spend.
func (runtime *nativeReminderRuntime) syncDorchaSettings() {
	d := &runtime.dorcha
	rule := runtime.settings.SkillCooldowns.Rules[dorchaMasterySkillID]
	d.Below = d.Observed && d.Quantity < nativeDorchaThreshold(rule.QuantityThreshold)
	if !rule.dorchaSoundEnabled() || !d.Observed || d.Quantity >= rule.QuantitySoundThreshold {
		d.SoundDueAtMs = 0
	}
}

func (runtime *nativeReminderRuntime) observeDorchaQuantity(quantity float64, atMs int64) {
	if math.IsNaN(quantity) || math.IsInf(quantity, 0) || quantity < 0 || quantity > 15 {
		return
	}
	rule := runtime.settings.SkillCooldowns.Rules[dorchaMasterySkillID]
	d := &runtime.dorcha
	below := quantity < nativeDorchaThreshold(rule.QuantityThreshold)
	if below && (!d.Observed || !d.Below) {
		d.StartedAtMs = atMs
		d.Generation++
	}
	soundCrossed := !d.Observed || d.Quantity >= rule.QuantitySoundThreshold
	d.Observed, d.Quantity, d.Below = true, quantity, below
	if !rule.dorchaSoundEnabled() || quantity >= rule.QuantitySoundThreshold {
		d.SoundDueAtMs = 0
		return
	}
	// Spends during the cooldown are dropped, never queued for later.
	if !soundCrossed {
		return
	}
	cooldownMs := int64(math.Round(dorchaSeconds(rule.QuantitySoundCooldownSeconds, 10) * 1000))
	if d.LastSoundAtMs > 0 && atMs-d.LastSoundAtMs < cooldownMs {
		return
	}
	d.SoundDueAtMs = atMs + int64(math.Round(dorchaSeconds(rule.QuantitySoundDelaySeconds, 0.5)*1000))
	if d.SoundDueAtMs == atMs {
		runtime.evaluateDorchaSound(atMs)
	}
}

// Run on the regular reminder tick as well as immediate, zero-delay spends.
// No additional quantity packet is needed to finish the delay.
func (runtime *nativeReminderRuntime) evaluateDorchaSound(nowMs int64) {
	d := &runtime.dorcha
	if d.SoundDueAtMs == 0 || nowMs < d.SoundDueAtMs {
		return
	}
	d.SoundDueAtMs = 0
	rule := runtime.settings.SkillCooldowns.Rules[dorchaMasterySkillID]
	if !rule.dorchaSoundEnabled() || !d.Observed || d.Quantity >= rule.QuantitySoundThreshold {
		return
	}
	d.LastSoundAtMs = nowMs
	runtime.playNativeSkillSound(rule)
}

func (runtime *nativeReminderRuntime) dorchaQuantityOverlay() *nativeBuffStackOverlayItem {
	rule, exists := runtime.settings.SkillCooldowns.Rules[dorchaMasterySkillID]
	if !exists || !rule.Enabled || rule.BarOnly {
		return nil
	}
	below := runtime.dorcha.Observed && runtime.dorcha.Quantity < nativeDorchaThreshold(rule.QuantityThreshold)
	if !rule.AlwaysVisible && !below {
		return nil
	}
	name, quantity := "多尔卡数量", "--"
	if below {
		name = "多尔卡不足"
	}
	if runtime.dorcha.Observed {
		quantity = nativeDorchaQuantityText(runtime.dorcha.Quantity)
	}
	return &nativeBuffStackOverlayItem{
		SkillID: dorchaMasterySkillID, Name: name, QuantityText: quantity, QuantityUnit: "/ 15",
		Persistent: true, StartedAtMs: runtime.dorcha.StartedAtMs, Generation: runtime.dorcha.Generation,
		X: rule.X, Y: rule.Y, ScalePercent: nativeDorchaScalePercent(rule.ScalePercent),
	}
}

func nativeStackReminderIdentity(item nativeBuffStackOverlayItem) (string, string) {
	if item.SkillID != 0 {
		return "skill", strconv.FormatUint(uint64(item.SkillID), 10)
	}
	return "stack", strconv.FormatUint(uint64(item.CCID), 10)
}

func nativeStackReminderValue(item nativeBuffStackOverlayItem) string {
	if item.QuantityText != "" {
		return item.QuantityText + " " + item.QuantityUnit
	}
	return strconv.Itoa(item.Stack) + " 层"
}
