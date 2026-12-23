package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

func TestFestivalFoodPreviewRestoresMeal(t *testing.T) {
	preserveBurstPreviewState(t)
	const now int64 = 7000000
	live := nativeSkillOverlayMessage{Type: "skill-cooldown-state", Settings: nativeSkillOverlaySettings{OverlayEnabled: true, Opacity: 100},
		EffectTimers: []nativeEffectTimerOverlayItem{{Key: festivalFoodKey, Enabled: true, EndsAtMs: now + 682000}}}
	raw, _ := json.Marshal(live)
	setSkillOverlayStateAt(raw, now)
	const requestTime int64 = now - 900
	setReminderPreview(reminderPreviewRequest{AtMs: requestTime, DurationMs: 4000,
		EffectTimers: []nativeEffectTimerOverlayItem{{Key: festivalFoodKey, DurationSeconds: 5400, StartedAtMs: requestTime - 450000, EndsAtMs: requestTime + 4950000}}},
		now)
	for _, elapsed := range []int64{0, 2000, 4000} {
		setSkillOverlayStateAt(raw, now+elapsed)
		m := readBurstPreviewState(t)
		expected := now + 4950000
		if elapsed >= 4000 {
			expected = now + 682000
		}
		if len(m.EffectTimers) != 1 || m.EffectTimers[0].EndsAtMs != expected {
			t.Fatalf("preview at %d: %+v", elapsed, m.EffectTimers)
		}
	}
}

func TestFestivalFoodNotices(t *testing.T) {
	p := newSkillTestPublisher()
	p.localEntityId = 10
	p.lastSentEventAt = time.Now().Add(time.Minute)
	send := func(op packet.OpCode, id uint64, kind uint8, msg string) {
		p.publishFestivalFoodNotice(&packet.GamePacket{Op: op, Id: id, At: time.UnixMilli(100123), Msg: packet.Message{
			packet.NewMessageElemByte(kind), packet.NewMessageElemString(msg),
		}})
	}
	const gain = "庆典料理效果\n最大伤害 11 增加\n"
	send(packet.OpcodeChat, 10, 4, gain)
	send(packet.OpcodeNotice, 11, 4, gain)
	send(packet.OpcodeNotice, 10, 3, gain)
	for _, msg := range []string{"庆典料理效果", "庆典料理（可升至9级）", "其他人说" + gain, "高级庆典料理的作用已消失吗"} {
		send(packet.OpcodeNotice, 10, 4, msg)
	}
	if len(p.pendingEvents) != 0 {
		t.Fatal("unrelated notice triggered food")
	}
	for i, tc := range []struct{ raw, kind string }{
		{gain, "applied"}, {"慶典料理效果\r\n最大傷害 20 增加", "applied"}, {"高級辦桌料理效果\n最大傷害 38 增加", "applied"},
		{"庆典料理的料理效果消失了", "expiring"}, {"高级庆典料理的料理效果消失了。", "expiring"},
		{"庆典料理的作用已消失", "removed"}, {"高级庆典料理的作用已消失", "removed"},
	} {
		send(packet.OpcodeNotice, 10, 4, tc.raw)
		if len(p.pendingEvents) != i+1 {
			t.Fatal(tc)
		}
		e := p.pendingEvents[i].(*event.EventFestivalFood)
		b, _ := json.Marshal(e)
		if e.Kind != tc.kind || e.AtMs != 100123 || e.Id != "10" || e.EventId != event.EventIdFestivalFood || strings.Contains(string(b), "料理") {
			t.Fatal(string(b))
		}
	}
}

func TestFestivalFoodCountdown(t *testing.T) {
	preserveBurstPreviewState(t)
	var sounds []nativeReminderSoundRequest
	r := newNativeReminderRuntimeForTest(nativeReminderSettings{}, &sounds)
	r.localID = "10"
	rule := &r.settings.EffectTimers.FestivalFood
	send := func(kind string, at int64, id string) {
		r.onEvent(&event.EventFestivalFood{EventBase: event.EventBase{EventId: event.EventIdFestivalFood, Id: id}, Kind: kind, AtMs: at})
	}
	check := func(now, wantEnd int64) {
		t.Helper()
		item, ok := r.festivalFood.overlay(*rule, now)
		if ok != (wantEnd > 0) || (ok && (item.EndsAtMs != wantEnd || item.DurationSeconds <= 0 || item.Key != festivalFoodKey || item.AlwaysVisible || item.ScalePercent != 100)) {
			t.Fatalf("now %d want %d, got %+v", now, wantEnd, item)
		}
	}
	send("applied", 100000, "11")
	check(100000, 0)
	send("applied", 100000, "10")
	check(100000, 0)
	rule.Enabled = true
	check(100100, 1900000)
	send("removed", 101419, "10")
	send("applied", 101419, "10")
	send("removed", 102944, "10")
	send("applied", 102944, "10")
	check(103000, 1902944)
	rule.Minutes = 90
	rule.normalize()
	check(103000, 5502944)
	rule.Minutes = 30
	r.resetSettingsDependentState()
	check(103000, 1902944)
	send("expiring", 1843060, "10")
	send("expiring", 1843360, "10")
	check(1843361, 1903060)
	rule.Minutes = 20
	check(1903059, 1903060)
	check(1903060, 0)
	send("removed", 1903075, "10")
	send("applied", 1903033, "10")
	check(1903100, 0)
	send("expiring", 2200000, "10")
	check(2200000, 2260000)
	send("removed", 2200010, "10")
	check(2200011, 0)
	send("applied", 2300000, "10")
	if !applyNativeReminderPosition(&r.settings, nativeReminderPositionUpdate{Kind: "effect", ID: festivalFoodKey, X: 38, Y: 49}) || rule.X != 38 || rule.Y != 49 {
		t.Fatal("drag")
	}
	r.publishNativeSkillState(time.UnixMilli(2300000))
	var state nativeSkillOverlayMessage
	if err := json.Unmarshal([]byte(r.lastSkillStateKey), &state); err != nil || len(state.EffectTimers) != 1 || state.EffectTimers[0].Key != festivalFoodKey {
		t.Fatalf("frame %s", r.lastSkillStateKey)
	}
	r.onEvent(&event.EventLocalEntity{EventBase: event.EventBase{Id: "11"}})
	check(2300010, 0)
	if len(sounds) != 0 {
		t.Fatal("icon should remain silent")
	}
}
