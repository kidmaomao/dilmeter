package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

const testBossSkillKey = "boss-skill:brontas:52350"

func bossSkillTestRuntime(delays []float64, show bool) (*nativeReminderRuntime, *[]nativeReminderSoundRequest) {
	sounds := []nativeReminderSoundRequest{}
	runtime := newNativeReminderRuntimeForTest(nativeReminderSettings{BossMechanics: nativeBossMechanicSettings{Volume: 43, ScalePercent: 125, SkillRules: map[string]nativeBossSkillRule{testBossSkillKey: {Enabled: true, Show: show, X: 123, Y: 456, Sound: nativeBossSkillSound{Kind: "electronic"}, Delays: delays}}}}, &sounds)
	runtime.onEvent(liveTestAppear("boss", "布隆塔纳斯", 7602, 100))
	return runtime, &sounds
}
func bossSkillTestCast(at int64) *event.EventBossSkillCast {
	return &event.EventBossSkillCast{EventBase: event.EventBase{EventId: event.EventIdBossSkillCast, Id: "boss", At: at / 1000}, SkillId: 52350, AtMs: at}
}
func TestBossSkillAbsoluteStagesAndIndependentCasts(t *testing.T) {
	r, sounds := bossSkillTestRuntime([]float64{3, 5, 8}, true)
	r.onEvent(bossSkillTestCast(100000))
	r.onEvent(bossSkillTestCast(100100))
	for _, ms := range []int64{100000, 102999} {
		r.evaluateBossSkillReminders(time.UnixMilli(ms))
	}
	if len(*sounds) != 0 {
		t.Fatal("delayed reminder fired early")
	}
	for i, ms := range []int64{103000, 105000, 108000} {
		r.evaluateBossSkillReminders(time.UnixMilli(ms))
		r.evaluateBossSkillReminders(time.UnixMilli(ms + 1))
		if len(*sounds) != i+1 {
			t.Fatalf("stage repeated or missed at %d: %+v", ms, *sounds)
		}
		items := r.bossSkillOverlays()
		if len(items) != 1 || items[0].X != 123 || items[0].ScalePercent != 125 || items[0].Name != "大地的呼唤" || items[0].EndsAtMs != ms+3000 {
			t.Fatalf("bad overlay: %+v", items)
		}
		if (*sounds)[i].Volume != 43 {
			t.Fatal("shared volume ignored")
		}
	}
	r.evaluateBossSkillReminders(time.UnixMilli(111000))
	if len(r.bossSkillOverlays()) != 0 || len(r.bossSkills.Pending) != 0 {
		t.Fatal("expired reminders retained")
	}
	r.onEvent(bossSkillTestCast(120000))
	r.onEvent(bossSkillTestCast(122000))
	r.evaluateBossSkillReminders(time.UnixMilli(123000))
	r.evaluateBossSkillReminders(time.UnixMilli(125000))
	if len(*sounds) != 6 {
		t.Fatalf("a new cast overwrote the earlier schedule: %d", len(*sounds))
	}
}
func TestBossSkillCancellationAndStaleStages(t *testing.T) {
	for _, cancel := range []event.IEvent{
		&event.EventFinish{EventBase: event.EventBase{Id: "boss", At: 101}},
		&event.EventEntityDisappear{EventBase: event.EventBase{Id: "boss", At: 101}},
		&event.EventLocalRegion{EventBase: event.EventBase{Id: "local", At: 101}, RegionID: 1},
		&event.EventLocalEntity{EventBase: event.EventBase{Id: "local", At: 101}, Reset: true},
		&event.EventStatUpdate{EventBase: event.EventBase{Id: "boss", At: 101}, Stats: []event.EventStatUpdateEntry{{StatId: 28, Value: 0}}},
	} {
		r, sounds := bossSkillTestRuntime([]float64{3, 5}, true)
		r.onEvent(bossSkillTestCast(100000))
		r.onEvent(cancel)
		r.evaluateBossSkillReminders(time.UnixMilli(103000))
		if len(*sounds) != 0 || len(r.bossSkills.Pending) != 0 {
			t.Fatalf("cancellation failed: %T", cancel)
		}
	}
	r, sounds := bossSkillTestRuntime([]float64{0, 3, 5, 8}, false)
	r.onEvent(bossSkillTestCast(100000))
	r.evaluateBossSkillReminders(time.UnixMilli(107000))
	if len(*sounds) != 0 {
		t.Fatal("resuming replayed expired warnings")
	}
	r.evaluateBossSkillReminders(time.UnixMilli(108000))
	if len(*sounds) != 1 || len(r.bossSkillOverlays()) != 0 {
		t.Fatal("sound-only reminder or future stage lost")
	}
	r.onEvent(bossSkillTestCast(120000))
	r.resetSettingsDependentState()
	r.evaluateBossSkillReminders(time.UnixMilli(123000))
	if len(*sounds) != 1 {
		t.Fatal("saving settings retained pending schedule")
	}
}
func TestBossSkillIgnoresSyntheticAndWrongBoss(t *testing.T) {
	r, sounds := bossSkillTestRuntime([]float64{0}, true)
	r.onEvent(&event.EventSkillAction{EventBase: event.EventBase{Id: "boss", At: 100}, SkillId: 52350, AtMs: 100000, IsFallback: true})
	r.onEvent(&event.EventDamage{EventBase: event.EventBase{Id: "boss", At: 100}, SkillId: 52350, TargetId: "local"})
	r.onEvent(liveTestAppear("boss", "player", 10001, 100))
	r.onEvent(bossSkillTestCast(100000))
	r.evaluateBossSkillReminders(time.UnixMilli(100000))
	if len(*sounds) != 0 {
		t.Fatal("non-cast or wrong race triggered reminder")
	}
}

func TestBossSkillNearbyStagesAndCaptureStop(t *testing.T) {
	r, sounds := bossSkillTestRuntime([]float64{0, .1, .2}, true)
	r.onEvent(bossSkillTestCast(100000))
	r.evaluateBossSkillReminders(time.UnixMilli(100250))
	if len(*sounds) != 3 {
		t.Fatal("nearby reminder stages were merged")
	}
	status := getAppStatus()
	defer setAppStatus(status)
	setAppStatus(appStatus{Capturing: true})
	r.onEvent(bossSkillTestCast(120000))
	r.evaluateBossSkillReminders(time.UnixMilli(120000))
	setAppStatus(appStatus{})
	r.evaluateBossSkillReminders(time.UnixMilli(120100))
	if len(*sounds) != 4 || len(r.bossSkillOverlays()) != 0 {
		t.Fatal("capture stop left pending live alerts")
	}
}
func TestBossSkillNormalizeAndCatalogParity(t *testing.T) {
	raw := nativeBossSkillRule{Enabled: true, Delays: []float64{8, 3, 5, 3, math.NaN(), -1, 301}}
	got := normalizeBossSkillRules(map[string]nativeBossSkillRule{testBossSkillKey: raw, "boss-skill:miel:52401": raw, "boss-skill:miel-remorse:52401": raw, "boss-skill:miel:52407": raw, "boss-skill:miel-remorse:52407": raw, "boss-skill:perlon:52419": raw, "boss-skill:miel:23002": raw})
	if len(got) != 1 || !reflect.DeepEqual(got[testBossSkillKey].Delays, []float64{3, 5, 8}) {
		t.Fatalf("invalid/duplicate entries survived: %+v", got)
	}
	front, err := os.ReadFile("../../front/src/bossSkillCatalog.ts")
	if err != nil {
		t.Fatal(err)
	}
	encoded := strings.TrimSuffix(strings.TrimSpace(strings.SplitN(string(front), "export default ", 2)[1]), ";")
	var catalog []bossSkillGroup
	if json.Unmarshal([]byte(encoded), &catalog) != nil || !reflect.DeepEqual(catalog, bossSkillCatalog) {
		t.Fatal("backend/frontend catalog mismatch")
	}
	for _, race := range []uint32{193357, 193364} {
		if _, ok := findBossSkillForRace(race, 52149); !ok {
			t.Fatal("difficulty variant missing")
		}
	}
	for _, race := range []uint32{5225, 7585, 7610} {
		if _, ok := findBossSkillForRace(race, 52350); ok {
			t.Fatal("story/passive entity allowed")
		}
	}
	if _, _, ok := findBossSkill("boss-skill:miel:52402"); !ok {
		t.Fatal("actual divine spear confused with synthetic orb signal")
	}
	for _, race := range []uint32{7603, 7615} {
		if _, ok := findBossSkillForRace(race, 52407); ok {
			t.Fatal("orb must use its independent mechanic reminder")
		}
	}
}
func TestBossSkillPublisherExecutionEvidence(t *testing.T) {
	p := &eventPublisher{ctx: context.Background(), entityCache: entityCache{900: &entityInfoExtend{EntityInfo: &packet.EntityInfo{Id: 900, RaceId: 7602}}}, lastSentEventAt: time.Now()}
	raw := &packet.GamePacket{Id: 900, At: time.UnixMilli(100000), Op: 0xaff0, Msg: packet.Message{packet.NewMessageElemShort(52350), packet.NewMessageElemByte(0)}}
	p.publishBossSkillPacket(raw)
	raw.At = time.UnixMilli(100100)
	p.publishBossSkillPacket(raw)
	pack := &packet.CombatActionPackPacket{CombatActionId: 12, SubPackets: []*packet.CombatActionPacket{{EntityId: 900, SkillId: 52350, Type: packet.CombatActionTypeSkillSuccess}}}
	raw.At = time.UnixMilli(103000)
	p.publishBossSkillCombat(raw, pack)
	if len(p.pendingEvents) != 1 {
		t.Fatal("cast echoes/combat confirmation restarted timer")
	}
	raw.At = time.UnixMilli(110000)
	p.publishBossSkillPacket(raw)
	raw.Msg = packet.Message{packet.NewMessageElemShort(23002), packet.NewMessageElemByte(0)}
	p.publishBossSkillPacket(raw)
	raw.Msg = packet.Message{packet.NewMessageElemShort(52350), packet.NewMessageElemByte(1)}
	p.publishBossSkillPacket(raw)
	if len(p.pendingEvents) != 2 {
		t.Fatal("passive/non-execution payload triggered")
	}
	// A different skill with lifecycle evidence works without an earlier header.
	pack.SubPackets[0].SkillId = 52351
	raw.At = time.UnixMilli(120000)
	p.publishBossSkillCombat(raw, pack)
	raw.At = time.UnixMilli(122000)
	p.publishBossSkillCombat(raw, pack)
	if len(p.pendingEvents) != 3 {
		t.Fatal("lifecycle fallback missing or repeated action counted twice")
	}
	pack.CombatActionId = 13
	pack.SubPackets[0].Type = packet.CombatActionTypeAttacker
	p.publishBossSkillCombat(raw, pack)
	pack.SubPackets[0].Type = packet.CombatActionTypeSkillSuccess
	pack.SubPackets[0].Hit = &packet.CombatActionPacketHitInfo{}
	p.publishBossSkillCombat(raw, pack)
	if len(p.pendingEvents) != 3 {
		t.Fatal("hit phase triggered a cast")
	}
	pack.SubPackets[0].Hit = nil
	pack.SubPackets[0].Type = packet.CombatActionTypeAttacker
	pack.SubPackets[0].Attacker = &packet.CombatActionPacketAttackerInfo{TargetId: 1}
	for i, ms := range []int64{130000, 131000, 132500, 134000} {
		raw.At = time.UnixMilli(ms)
		pack.CombatActionId = uint32(100 + i)
		p.publishBossSkillCombat(raw, pack)
	}
	if len(p.pendingEvents) != 4 {
		t.Fatal("continuous attacker execution restarted reminder")
	}
	raw.At = time.UnixMilli(137000)
	pack.CombatActionId = 105
	p.publishBossSkillCombat(raw, pack)
	if len(p.pendingEvents) != 5 {
		t.Fatal("new execution after quiet interval was lost")
	}
}
func TestBossSkillPreviewStopAndPosition(t *testing.T) {
	r, sounds := bossSkillTestRuntime([]float64{5}, true)
	request := bossSkillPreviewRequest{Key: testBossSkillKey, Rule: nativeBossSkillRule{Show: true, Delays: []float64{0, 2}, Sound: nativeBossSkillSound{Kind: "electronic"}}, Volume: 23, Scale: 150}
	r.previewBossSkill(request, time.UnixMilli(100000))
	r.evaluateBossSkillReminders(time.UnixMilli(100000))
	if len(*sounds) != 1 || (*sounds)[0].Volume != 23 || r.bossSkillOverlays()[0].ScalePercent != 150 {
		t.Fatal("preview ignored unsaved settings")
	}
	r.previewBossSkill(bossSkillPreviewRequest{Stop: true}, time.UnixMilli(100001))
	r.evaluateBossSkillReminders(time.UnixMilli(102000))
	if len(*sounds) != 1 || len(r.bossSkillOverlays()) != 0 {
		t.Fatal("stopped preview continued")
	}
	if !applyNativeReminderPosition(&r.settings, nativeReminderPositionUpdate{Kind: "mechanic", ID: testBossSkillKey, X: 789, Y: 321}) || r.settings.BossMechanics.SkillRules[testBossSkillKey].X != 789 {
		t.Fatal("drag did not persist skill position")
	}
	for _, body := range []string{`{"key":"boss-skill:miel:52401"}`, `{"key":"boss-skill:miel:52407"}`, `{"key":"boss-skill:miel-remorse:52407"}`, `{"key":"unknown"}`, `{broken`} {
		out := httptest.NewRecorder()
		handleBossSkillPreview(out, httptest.NewRequest(http.MethodPost, "/api/boss_skill_preview", strings.NewReader(body)))
		if out.Code != 400 {
			t.Fatalf("invalid preview accepted: %d", out.Code)
		}
	}
}
