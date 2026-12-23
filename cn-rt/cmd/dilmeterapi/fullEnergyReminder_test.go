package main

import (
	"encoding/json"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
)

func TestFullEnergyReminderCycle(t *testing.T) {
	for _, id := range []uint16{toahSkillID, darkEnergySkillID} {
		for _, mode := range []string{"hold", "once"} {
			for _, gauge := range []bool{false, true} {
				rule := nativeSkillCooldownRule{SkillID: id, Enabled: true, AlwaysVisible: gauge, FullEnergyMode: mode, ProgressThresholdPercent: 95, SoundMode: "default", CooldownSeconds: 1}
				var sounds []nativeReminderSoundRequest
				r := newNativeReminderRuntimeForTest(nativeReminderSettings{SkillCooldowns: nativeSkillCooldownSettings{Rules: map[uint16]nativeSkillCooldownRule{id: rule}}}, &sounds)
				r.localID = "42"
				if id == darkEnergySkillID {
					// CD was ready long before the gauge filled.
					r.observeSkillCooldown(id, 50000, false)
				}
				observe := func(value float64, at int64) {
					base := event.EventBase{Id: "42", At: at / 1000}
					if id == toahSkillID {
						r.onEvent(&event.EventStatUpdate{EventBase: base, Private: true, AtMs: at, Stats: []event.EventStatUpdateEntry{{StatId: 198, Value: value}}})
					} else {
						r.onEvent(&event.EventSkillEnergy{EventBase: base, SkillId: id, Active: true, Percent: value})
					}
				}
				check := func(at int64, visible bool, soundCount int) {
					t.Helper()
					now := time.UnixMilli(at)
					r.evaluateEnergySkills(now)
					r.publishNativeSkillState(now)
					var view struct {
						Items   []nativeSkillOverlayItem
						Visible bool
					}
					if err := json.Unmarshal([]byte(r.lastSkillStateKey), &view); err != nil || len(view.Items) != 1 {
						t.Fatal(err, view)
					}
					item := view.Items[0]
					if item.FullEnergyMode != mode || visible != view.Visible || nativeSkillReminderItemVisible(item, at) != visible || len(sounds) != soundCount {
						t.Fatalf("id=%d mode=%s gauge=%v at=%d: item=%+v visible=%v sounds=%d", id, mode, gauge, at, item, view.Visible, len(sounds))
					}
				}
				threshold := 100.0
				if id == toahSkillID {
					threshold = 95
				}
				observe(threshold-0.01, 100000)
				check(100000, gauge, 0)
				observe(threshold, 100888)
				check(100888, true, 1)
				observe(100, 101400)
				check(101887, true, 1)
				check(101888, mode == "hold", 1)
				r.resetSettingsDependentState()
				observe(100, 121000)
				check(121000, mode == "hold", 1)
				observe(0, 122000)
				check(122000, gauge, 1)
				observe(100, 123000)
				check(123000, true, 2)
				r.onEvent(&event.EventLocalEntity{EventBase: event.EventBase{Id: "43"}, Reset: true})
				check(123001, gauge, 2)
			}
		}
	}
}

func TestFullEnergyAfterCooldownAndLegacySettings(t *testing.T) {
	rules := map[uint16]nativeSkillCooldownRule{
		toahSkillID:       {SkillID: toahSkillID, Enabled: true, ProgressThresholdPercent: 95},
		darkEnergySkillID: {SkillID: darkEnergySkillID, Enabled: true, FullEnergyMode: "once", CooldownSeconds: 5, SoundMode: "default"},
		holyEnergySkillID: {SkillID: holyEnergySkillID, Enabled: true, FullEnergyMode: "once", ProgressThresholdPercent: 82},
	}
	var sounds []nativeReminderSoundRequest
	r := newNativeReminderRuntimeForTest(nativeReminderSettings{SkillCooldowns: nativeSkillCooldownSettings{Rules: rules}}, &sounds)
	normalized := r.settings.SkillCooldowns.Rules
	if normalized[toahSkillID].FullEnergyMode != "hold" || normalized[toahSkillID].ProgressThresholdPercent != 95 || normalized[holyEnergySkillID].FullEnergyMode != "" || normalized[holyEnergySkillID].ProgressThresholdPercent != 82 {
		t.Fatal(normalized)
	}
	r.darkEnergy = event.EventSkillEnergy{Active: true, Percent: 100}
	r.evaluateEnergySkills(time.UnixMilli(100000))
	r.evaluateEnergySkills(time.UnixMilli(100000))
	if len(sounds) != 1 || r.darkReadyAtMs != 100000 || !r.energyReady[darkEnergySkillID] {
		t.Fatal("first full gauge should flash once")
	}
	r.observeSkillCooldown(darkEnergySkillID, 100000, false)
	r.evaluateEnergySkills(time.UnixMilli(104999))
	if len(sounds) != 1 || r.energyReady[darkEnergySkillID] {
		t.Fatal("incomplete cooldown triggered another flash")
	}
	r.evaluateEnergySkills(time.UnixMilli(105000))
	r.evaluateEnergySkills(time.UnixMilli(112000))
	if len(sounds) != 2 || r.darkReadyAtMs != 105000 {
		t.Fatal("must only flash at CD completion")
	}
}

func TestToahConfiguredPercentage(t *testing.T) {
	for _, percent := range []float64{1, 73, 100} {
		rules := map[uint16]nativeSkillCooldownRule{
			toahSkillID:       {Enabled: true, SkillID: toahSkillID, ProgressThresholdPercent: percent, SoundMode: "default"},
			darkEnergySkillID: {Enabled: true, SkillID: darkEnergySkillID, ProgressThresholdPercent: 50},
		}
		var sounds []nativeReminderSoundRequest
		r := newNativeReminderRuntimeForTest(nativeReminderSettings{SkillCooldowns: nativeSkillCooldownSettings{Rules: rules}}, &sounds)
		if r.settings.SkillCooldowns.Rules[darkEnergySkillID].ProgressThresholdPercent != 100 {
			t.Fatal("dark energy must still require a full gauge")
		}
		r.observeToahProgress(percent-0.01, 100000)
		if len(sounds) != 0 {
			t.Fatalf("early sound at %v", percent)
		}
		r.observeToahProgress(percent, 101000)
		if len(sounds) != 1 || r.toahFullChargeReached != (percent == 100) {
			t.Fatalf("wrong threshold or cooldown refresh at %v", percent)
		}
		r.observeToahProgress(100, 102000)
		r.observeToahProgress(90, 103000)
		if len(sounds) != 1 || r.toahReadyAtMs != 101000 {
			t.Fatalf("repeated reminder at %v", percent)
		}
		r.observeToahProgress(0, 104000)
		r.observeToahProgress(percent, 105000)
		if len(sounds) != 2 || r.toahReadyAtMs != 105000 {
			t.Fatalf("no reminder after consumption at %v", percent)
		}
	}
}
