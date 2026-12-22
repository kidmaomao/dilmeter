package main

import (
	"encoding/json"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
)

func startTestMielOrb(t *testing.T, buffEnabled, showCountdown bool, sounds *[]nativeReminderSoundRequest) *nativeReminderRuntime {
	t.Helper()
	preserveBossPreviewState(t)
	r := newNativeReminderRuntimeForTest(nativeReminderSettings{
		Buff: nativeBuffSettings{OverlayEnabled: buffEnabled, Opacity: 100},
		BossMechanics: nativeBossMechanicSettings{Volume: 80, Rules: map[string]nativeBossMechanicRule{
			"miel-orb": {
				Key: "miel-orb", BossRaceIDs: []uint32{7603, 7615}, Trigger: "orb-spawn", SkillID: 52402,
				Enabled: true, ShowCountdown: showCountdown, CountdownSeconds: 20, SoundMode: "dedicated",
				X: 1170, Y: 389,
			},
		}},
	}, sounds)
	r.onEvent(&event.EventEntityAppear{EventBase: event.EventBase{Id: "boss", At: 100}, RaceId: 7603})
	r.onEvent(&event.EventSkillAction{EventBase: event.EventBase{Id: "boss", At: 100}, SkillId: 52402, AtMs: 100000, IsFallback: true})
	if len(*sounds) != 1 || (*sounds)[0].Kind != "boss-miel-orb" {
		t.Fatalf("orb sound requests = %+v", *sounds)
	}
	return r
}

func TestMielOrbIndependentCountdown(t *testing.T) {
	for _, test := range []struct {
		name            string
		buff, countdown bool
	}{
		{"ordinary", true, true},
		{"buff hidden", false, true},
		{"sound only", true, false},
		{"sound only with buff hidden", false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var sounds []nativeReminderSoundRequest
			r := startTestMielOrb(t, test.buff, test.countdown, &sounds)
			for _, at := range []int64{100000, 110000, 113500, 119999, 120000} {
				r.evaluate(time.UnixMilli(at))
				m := readBurstPreviewState(t)
				want := test.countdown && at < 120000
				if nativeSkillOverlayMessageVisible(m, at) != want || (len(m.Mechanics) == 1) != want {
					t.Fatalf("at %d want visible=%v, got %+v", at, want, m)
				}
				if want && (m.Mechanics[0].Icon != "mdi-orbit" || m.Mechanics[0].EndsAtMs != 120000) {
					t.Fatalf("orb display = %+v", m.Mechanics[0])
				}
			}
		})
	}
}

func TestMielOrbSettingsRefreshKeepsDeadlineAndContacts(t *testing.T) {
	var sounds []nativeReminderSoundRequest
	r := startTestMielOrb(t, true, true, &sounds)
	r.settings.PreferredBossID = "fragment"
	r.resetSettingsDependentState()
	r.onEvent(&event.EventSkillAction{EventBase: event.EventBase{Id: "boss", At: 100}, SkillId: 52402, AtMs: 100100, IsFallback: true})
	for i := int64(1); i <= 8; i++ {
		r.observeBossMechanicContact(&event.EventDamage{EventBase: event.EventBase{Id: "boss"}, SkillId: 52407, Damage: 100}, 100000+i*500)
		if i == 4 {
			r.resetSettingsDependentState()
		}
	}
	r.evaluate(time.UnixMilli(107999))
	m := readBurstPreviewState(t)
	if len(sounds) != 1 || len(m.Mechanics) != 1 || m.Mechanics[0].EndsAtMs != 120000 {
		t.Fatalf("sync restarted or dropped orb: sounds=%d, mechanics=%+v", len(sounds), m.Mechanics)
	}
	r.evaluate(time.UnixMilli(108000))
	if len(readBurstPreviewState(t).Mechanics) != 0 {
		t.Fatal("eight contacts should hide the orb at the checkpoint")
	}
	r.resetSettingsDependentState()
	r.evaluate(time.UnixMilli(113500))
	if len(readBurstPreviewState(t).Mechanics) != 0 {
		t.Fatal("settings refresh resurrected a cleared orb")
	}
}

func TestMielOrbFrameKeepsHiddenPlayerItemsOutOfHitRegions(t *testing.T) {
	preserveBossPreviewState(t)
	const now int64 = 100000
	data, err := json.Marshal(nativeSkillOverlayMessage{
		Settings: nativeSkillOverlaySettings{Opacity: 100},
		Mechanics: []nativeBossMechanicOverlayItem{
			{Key: "miel-orb", EndsAtMs: now + 20000},
			{Key: "miel-laser", EndsAtMs: now + 5000},
		},
		Items:        []nativeSkillOverlayItem{{AlwaysVisible: true}, {SkillID: 123, PreviewExpiresAtMs: now + 1000}},
		AimReminder:  &nativeAimReminderOverlayItem{Active: true},
		StackAlerts:  []nativeBuffStackOverlayItem{{Persistent: true}},
		EffectTimers: []nativeEffectTimerOverlayItem{{Enabled: true, AlwaysVisible: true}},
	})
	if err != nil || !setSkillOverlayStateAt(data, now) {
		t.Fatalf("could not set test frame: %v", err)
	}
	m, visible := currentNativeSkillOverlayFrame(now)
	if !visible || len(m.Mechanics) != 1 || m.Mechanics[0].Key != "miel-orb" || len(m.Items) != 1 || m.Items[0].SkillID != 123 ||
		m.AimReminder != nil || len(m.StackAlerts) != 0 || len(m.EffectTimers) != 0 {
		t.Fatalf("expected just the live orb and explicit preview, got %+v", m)
	}
	if _, visible := currentNativeSkillOverlayFrame(now + 20000); visible {
		t.Fatal("hidden player items kept the window open after orb expiry")
	}
	if len(readBurstPreviewState(t).Items) != 2 {
		t.Fatal("display filtering mutated the live state")
	}
}

func TestMielOrbCancellation(t *testing.T) {
	for _, reason := range []string{"disabled", "session reset", "new boss"} {
		t.Run(reason, func(t *testing.T) {
			var sounds []nativeReminderSoundRequest
			r := startTestMielOrb(t, true, true, &sounds)
			switch reason {
			case "disabled":
				delete(r.settings.BossMechanics.Rules, "miel-orb")
				r.resetSettingsDependentState()
			case "session reset":
				r.onEvent(&event.EventLocalEntity{Reset: true})
			case "new boss":
				r.onEvent(&event.EventEntityAppear{EventBase: event.EventBase{Id: "next", At: 101}, RaceId: 7615})
			}
			if _, ok := r.bossMechanics["miel-orb"]; ok || r.recentBossMechanicAtMs["miel-orb"] != 0 {
				t.Fatal("previous orb or its deduplication window survived cancellation")
			}
		})
	}
}
