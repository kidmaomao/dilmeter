package main

import (
	"encoding/json"
	"testing"

	"gitlab.com/prilus/mabidilmeter/lib/event"
)

func newTimelineTestRuntime() *nativeReminderRuntime {
	settings := nativeReminderSettings{
		Buff: nativeBuffSettings{Opacity: 72, OverlayEnabled: true, DPIPercent: 150},
		Timeline: timelineSettings{Enabled: true, Count: 7, Beat: 2, Labels: true, ShowResult: true, Coverage: "auto", Plan: []timelineSkill{
			{ID: 59040, Key: "Q", Name: "Dragon", Type: "variable", CD: 8, Priority: 1},
			{ID: 30102, Key: "W", Name: "Thunder", Type: "fixed", Priority: 2, Link: true, Repeat: 2},
			{ID: 30202, Key: "E", Name: "Fire", Type: "fixed", Priority: 2},
			{ID: 53101, Key: "Z", Name: "Song", Type: "buff", Priority: 3, Duration: 40, Lead: 4},
		}},
	}
	r := newNativeReminderRuntimeForTest(settings, new([]nativeReminderSoundRequest))
	r.localID = "1"
	r.syncTimeline()
	return r
}

func playTimelineTest(r *nativeReminderRuntime, id uint16, at int64) {
	r.onEvent(&event.EventSkillAction{EventBase: event.EventBase{Id: "1", At: at / 1000}, SkillId: id, IsLocal: true, AtMs: at, SourceId: "1"})
}

func TestTimelineLiveRotationAndReset(t *testing.T) {
	r := newTimelineTestRuntime()
	check := func(at int64, id uint16, round int, locked bool) {
		t.Helper()
		f := r.timelineFrame(at)
		if f == nil || f.Slots[0].ID != id || f.Slots[0].Pass != round || f.Locked != locked {
			t.Fatalf("at %d: %+v", at, f)
		}
	}
	check(100000, 59040, 1, false)
	r.onEvent(&event.EventSkillAction{SkillId: 59040, IsLocal: false, SourceId: "2", AtMs: 100000})
	check(100000, 59040, 1, false)
	playTimelineTest(r, 59040, 100000)
	playTimelineTest(r, 59040, 100004)
	check(100060, 30102, 1, false)
	playTimelineTest(r, 30102, 100520)
	check(100520, 30202, 1, true)
	r.onEvent(&event.EventSkillCooldown{EventBase: event.EventBase{Id: "2"}, SkillId: 59040, Reset: true, AtMs: 100800})
	if r.timeline.timers[59040].ready != 108000 {
		t.Fatal("other actor changed timer")
	}
	r.onEvent(&event.EventSkillCooldown{EventBase: event.EventBase{Id: "1"}, SkillId: 59040, ReduceMs: 5000, AtMs: 100801})
	if r.timeline.timers[59040].ready != 103000 {
		t.Fatal("reduction ignored")
	}
	r.onEvent(&event.EventSkillCooldown{EventBase: event.EventBase{Id: "1"}, SkillId: 59040, Reset: true, AtMs: 100802})
	r.settings.Timeline.X = 920
	r.settings.Buff.Opacity = 50
	r.syncTimeline()
	check(100803, 30202, 1, true)
	playTimelineTest(r, 30202, 101000)
	check(101000, 59040, 1, false)
	playTimelineTest(r, 59040, 101350)
	check(101350, 30102, 2, false)
	playTimelineTest(r, 30102, 101700)
	check(101700, 30202, 2, true)
	playTimelineTest(r, 30202, 102100)
	check(102100, 30102, 1, false)
	playTimelineTest(r, 53101, 102500)
	f := r.timelineFrame(102600)
	if f.Buff == nil || f.Buff.EndsAtMs != 142500 || f.X != 920 || len(r.skillCooldowns) > 0 {
		t.Fatalf("buff or regular CD interaction %+v", f)
	}
	check(102650, 30102, 1, false)
	r.onEvent(&event.EventLocalEntity{EventBase: event.EventBase{Id: "1"}, Reset: true})
	check(102660, 59040, 1, false)
	if r.timelineFrame(102660).Buff != nil {
		t.Fatal("previous session leaked")
	}
}

func TestTimelineCoverageAndDuplicateHits(t *testing.T) {
	r := newTimelineTestRuntime()
	r.settings.Timeline.Plan[3].CCID = 77
	r.syncTimeline()
	r.onEvent(&event.EventCharacterConditionEnable{EventBase: event.EventBase{Id: "1", At: 100}, CCId: 77, DisableAtMs: 143210})
	if b := r.timelineFrame(100000).Buff; b == nil || b.EndsAtMs != 143210 {
		t.Fatalf("server expiry %+v", b)
	}
	r.onEvent(&event.EventCharacterConditionDisable{EventBase: event.EventBase{Id: "1", At: 105}, CCId: 77})
	if r.timelineFrame(105000).Buff != nil {
		t.Fatal("removed buff visible")
	}
	hit := &event.EventDamage{EventBase: event.EventBase{Id: "1", At: 105}, TargetId: "2", SkillId: 59040, AtMs: 105000, Damage: 1}
	r.onEvent(hit)
	hit.AtMs += 2000
	r.onEvent(hit)
	if tm := r.timeline.timers[59040]; tm.casts != 1 || tm.ready != 113000 {
		t.Fatalf("duplicate %+v", tm)
	}
	playTimelineTest(r, 30102, 107800)
	hit.SkillId = 30102
	hit.AtMs = 110000
	r.onEvent(hit)
	hit.SkillId, hit.IsDelayed = 30202, true
	r.onEvent(hit)
	if r.timeline.timers[30102].casts != 1 || r.timeline.timers[30202].casts != 0 {
		t.Fatal("damage replayed a confirmed or delayed cast")
	}
	r.settings.Timeline.Enabled = false
	r.syncTimeline()
	if r.timelineFrame(110000) != nil {
		t.Fatal("disabled overlay active")
	}
}

func TestTimelineResultRequiresDefeatedBoss(t *testing.T) {
	r := newTimelineTestRuntime()
	r.entities["3"] = &nativeReminderEntity{Known: true, Active: true, ID: "3", RaceID: 7603, MaximumHealth: nativeBossMinimumHealth}
	r.selectedTargetID = "3"
	playTimelineTest(r, 59040, 100000)
	playTimelineTest(r, 30102, 101000)
	r.onEvent(&event.EventFinish{EventBase: event.EventBase{Id: "2", At: 102}})
	if r.timelineFrame(102000).Result != nil {
		t.Fatal("normal mob awarded score")
	}
	r.onEvent(&event.EventFinish{EventBase: event.EventBase{Id: "3", At: 103}})
	f := r.timelineFrame(103100)
	if f.Result == nil || f.Result.Hits != 2 || f.Result.Peak != 2 || f.Result.Total != 2 {
		t.Fatalf("bad score: %+v", f.Result)
	}
	r.onEvent(&event.EventFinish{EventBase: event.EventBase{Id: "3", At: 105}})
	if r.timelineFrame(106200).Result != nil {
		t.Fatal("repeated death extended result")
	}
}

func TestTimelinePreviewRestoresLiveAndSharesAppearance(t *testing.T) {
	preserveBurstPreviewState(t)
	r := newTimelineTestRuntime()
	live := nativeSkillOverlayMessage{Type: "skill-cooldown-state", Timeline: r.timelineFrame(100000), Settings: nativeSkillOverlaySettings{Opacity: 72, DPIPercent: 150, OverlayEnabled: true}}
	raw, err := json.Marshal(live)
	if err != nil || !setSkillOverlayStateAt(raw, 100000) {
		t.Fatal("cannot set timeline")
	}
	f, ok := currentNativeSkillOverlayFrame(100000)
	if !ok || f.Settings.Opacity != 72 || f.Settings.DPIPercent != 150 || f.Timeline.Slots[0].ID != 59040 {
		t.Fatal("missing timeline or appearance")
	}
	preview := r.timelineFrame(100000)
	preview.X = 777
	setReminderPreview(reminderPreviewRequest{AtMs: 100000, DurationMs: 1000, Timeline: preview}, 100000)
	live.Settings.OverlayEnabled = false
	raw, _ = json.Marshal(live)
	setSkillOverlayStateAt(raw, 100500)
	if f, ok := currentNativeSkillOverlayFrame(100500); !ok || f.Timeline.X != 777 {
		t.Fatal("preview was overwritten")
	}
	setSkillOverlayStateAt(raw, 101100)
	if _, ok := currentNativeSkillOverlayFrame(101100); ok {
		t.Fatal("hidden timeline revived after preview")
	}
	if !applyNativeReminderPosition(&r.settings, nativeReminderPositionUpdate{Kind: "timeline", X: -12, Y: 56}) || r.settings.Timeline.X != -12 || r.settings.Timeline.Y != 56 {
		t.Fatal("drag failed")
	}
}

func TestTimelineHoldAndCatchUp(t *testing.T) {
	r := newTimelineTestRuntime()
	r.entities["3"] = &nativeReminderEntity{Known: true, Active: true, ID: "3", RaceID: 7603, MaximumHealth: nativeBossMinimumHealth}
	r.selectedTargetID = "3"
	playTimelineTest(r, 30102, 100000) // W before Q
	playTimelineTest(r, 53101, 100500) // Z in the middle of a combo
	r.settings.Timeline.Direction = "up"
	r.syncTimeline()
	f := r.timelineFrame(101000)
	if f.Direction != "up" || !f.Locked || f.Slots[0].ID != 30202 || len(f.Held) != 1 || f.Held[0].ID != 59040 || f.Held[0].SinceMs != 100000 || len(f.Buffs) != 1 || f.Buffs[0].EndsAtMs != 140500 || r.timeline.score.Total != 1 {
		t.Fatalf("skip or buff changed combo: %+v", f)
	}
	playTimelineTest(r, 30202, 101200)
	playTimelineTest(r, 30102, 102500)
	f = r.timelineFrame(102600)
	if f.Slots[0].Pass != 2 || f.Slots[0].ID != 30202 || f.Held[0].SinceMs != 100000 {
		t.Fatalf("held clock or next pass: %+v", f)
	}
	playTimelineTest(r, 59040, 103400)
	f = r.timelineFrame(103500)
	if len(f.Held) != 0 || f.Slots[0].ID != 30202 || !f.Locked || f.Slots[1].ReadyAtMs != 111400 || r.timeline.score.Hits != 4 || r.timeline.score.Total != 4 {
		t.Fatalf("catch up reset active combo or cooldown: %+v", f)
	}
	playTimelineTest(r, 30202, 103700)
	playTimelineTest(r, 30102, 104000)
	if len(r.timelineFrame(104100).Held) != 0 {
		t.Fatal("cooling skill marked held")
	}
	playTimelineTest(r, 30202, 104500)
	playTimelineTest(r, 30102, 111500)
	if f := r.timelineFrame(111600); len(f.Held) != 1 || f.Held[0].SinceMs != 111500 {
		t.Fatalf("new hold did not restart: %+v", f)
	}
	r.onEvent(&event.EventFinish{EventBase: event.EventBase{Id: "3", At: 112}})
	if len(r.timelineFrame(112000).Held) != 0 {
		t.Fatal("hold leaked after boss defeat")
	}
}
func TestTimelineSkipInsideRepeatedGroup(t *testing.T) {
	r := newTimelineTestRuntime()
	playTimelineTest(r, 30202, 100000)
	f := r.timelineFrame(100100)
	if len(f.Held) != 2 || f.Held[0].Key != "Q" || f.Held[1].Key != "W" || len(f.Slots) != 1 || f.Slots[0].Key != "E" || f.Slots[0].Pass != 2 || f.Feedback == "wrong" {
		t.Fatalf("did not advance within combo: %+v", f)
	}
	playTimelineTest(r, 30202, 100800)
	if f := r.timelineFrame(100900); f.Slots[0].Pass != 1 || f.Held[1].SinceMs != 100000 {
		t.Fatalf("stalled repeat: %+v", f)
	}
	playTimelineTest(r, 30102, 101100)
	if f := r.timelineFrame(101200); len(f.Held) != 1 || !f.Locked || f.Slots[0].Key != "E" {
		t.Fatalf("resume group: %+v", f)
	}
	r.onEvent(&event.EventLocalEntity{EventBase: event.EventBase{Id: "1"}, Reset: true})
	if len(r.timelineFrame(101500).Held) != 0 {
		t.Fatal("hold leaked on character reset")
	}
}
func TestTimelineConditionIgnoresManualDuration(t *testing.T) {
	r := newTimelineTestRuntime()
	s := &r.settings.Timeline.Plan[3]
	s.CCID, s.Duration, s.Lead = 77, 1, 5
	r.settings.Timeline.normalize()
	r.syncTimeline()
	r.onEvent(&event.EventCharacterConditionEnable{EventBase: event.EventBase{Id: "1", At: 100}, CCId: 77})
	f := r.timelineFrame(102000)
	if len(f.Buffs) != 1 || !f.Buffs[0].Untimed || f.Buffs[0].EndsAtMs > 0 || f.Buffs[0].Lead != 5 || f.Buff != nil {
		t.Fatalf("manual duration leaked into state tracking: %+v", f)
	}
	r.onEvent(&event.EventCharacterConditionDisable{EventBase: event.EventBase{Id: "1", At: 103}, CCId: 77})
	if r.timelineFrame(103000).Buffs[0].Untimed {
		t.Fatal("disabled state still visible")
	}
}
func TestTimelineReserveIndependentOfFillerAndScore(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan[2].Reserve = true
	cfg.Plan[2].CD = 10
	cfg.normalize()
	r.syncTimeline()
	r.entities["3"] = &nativeReminderEntity{Known: true, Active: true, ID: "3", RaceID: 7603, MaximumHealth: nativeBossMinimumHealth}
	r.selectedTargetID = "3"
	f := r.timelineFrame(100000)
	if cfg.Plan[1].Link || len(f.Reserves) != 1 || f.Reserves[0].Key != "E" || len(f.Slots) != 2 {
		t.Fatalf("reserve linked to attack: %+v", f)
	}
	playTimelineTest(r, 59040, 100000)
	playTimelineTest(r, 30202, 101000)
	f = r.timelineFrame(101050)
	if f.Reserves[0].ReadyAtMs != 111000 || f.Slots[0].Key != "W" || len(f.Held) != 0 || r.timeline.score.Total != 1 {
		t.Fatalf("reserve modified main lane: %+v", f)
	}
	playTimelineTest(r, 30102, 103000)
	playTimelineTest(r, 30102, 106000)
	playTimelineTest(r, 30102, 109000)
	f = r.timelineFrame(111000)
	if f.Reserves[0].ReadyAtMs > 111000 || f.Slots[0].Key != "W" || len(f.Held) != 1 || f.Held[0].Key != "Q" {
		t.Fatalf("zero-CD filler or idle blocked reserve: %+v", f)
	}
	if x, y := f.offset(); x != -94 || y != 0 {
		t.Fatalf("slot zero shifted active anchor: %d %d", x, y)
	}
	cfg.Plan[2].Reserve = false
	r.syncTimeline()
	if len(r.timelineFrame(112000).Slots) != 3 {
		t.Fatal("reserve did not rejoin rotation")
	}
}

func TestTimelineReserveFan(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan[0].Reserve = true
	cfg.Plan[1].Reserve = true
	cfg.Plan[1].CD = 17
	cfg.normalize()
	r.syncTimeline()
	playTimelineTest(r, 59040, 100000)
	playTimelineTest(r, 30102, 101000)
	f := r.timelineFrame(109000)
	if len(f.Slots) != 1 || len(f.Reserves) != 2 || f.Reserves[0].ReadyAtMs != 108000 || f.Reserves[1].ReadyAtMs != 118000 || len(f.Held) != 0 {
		t.Fatalf("shared cooldown: %+v", f)
	}
	if w, h := f.dimensions(); w != 166 || h != 104 {
		t.Fatalf("fan dimensions %dx%d", w, h)
	}
	f.Direction = "down"
	if w, h := f.dimensions(); w != 160 || h != 166 {
		t.Fatalf("vertical fan %dx%d", w, h)
	}
	cfg.Plan[2].Reserve = true
	cfg.Plan = cfg.Plan[:3]
	r.syncTimeline()
	f = r.timelineFrame(110000)
	if len(f.Slots) != 0 || len(f.Reserves) != 3 || !f.visible(nativeSkillOverlaySettings{OverlayEnabled: true}, 110000) {
		t.Fatalf("reserve-only setup: %+v", f)
	}
}
func TestTimelineDarkEnergyPriority(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan = []timelineSkill{{ID: 59047, Name: "Ignition", Key: "4", Priority: 2, CD: 36}, {ID: 30102, Name: "Thunder", Key: "1", Priority: 3}}
	cfg.normalize()
	r.syncTimeline()
	energy := func(percent float64) {
		r.onEvent(&event.EventSkillEnergy{EventBase: event.EventBase{Id: "1", At: 100}, SkillId: 59047, Active: true, Percent: percent})
	}
	energy(70)
	playTimelineTest(r, 30102, 100100)
	if f := r.timelineFrame(100200); f.Slots[0].ID != 30102 || len(f.Held) != 0 {
		t.Fatalf("charging skill occupied current: %+v", f)
	}
	energy(100)
	if f := r.timelineFrame(100300); f.Slots[0].ID != 59047 {
		t.Fatalf("full skill not prioritized: %+v", f)
	}
	playTimelineTest(r, 59047, 101000)
	if f := r.timelineFrame(101100); f.Slots[0].ID != 30102 || f.Slots[1].ReadyAtMs != 137000 {
		t.Fatalf("priority skipped cooldown: %+v", f)
	}
}

func TestTimelineBuffOnlyAndGeometry(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan[2].Link = true
	cfg.Plan[3].Repeat = 3
	cfg.Direction = "invalid"
	cfg.normalize()
	if cfg.Direction != "right" || cfg.Plan[2].Link || cfg.Plan[3].Repeat != 1 {
		t.Fatalf("invalid config: %+v", cfg)
	}
	f := r.timelineFrame(100000)
	if w, h := f.dimensions(); w != 192 || h != 104 || len(f.Slots) != 3 || len(f.Buffs) != 1 {
		t.Fatalf("horizontal: %dx%d %+v", w, h, f)
	}
	f.Direction = "down"
	f.Held = []timelineHeld{{ID: 1, SinceMs: 99000}}
	if w, h := f.dimensions(); w != 160 || h != 238 {
		t.Fatalf("vertical: %dx%d", w, h)
	}
	cfg.Plan = cfg.Plan[3:]
	cfg.Coverage = "off"
	r.syncTimeline()
	playTimelineTest(r, 53101, 100000)
	f = r.timelineFrame(100001)
	if f.Slots == nil || len(f.Slots) > 0 || len(f.Buffs) != 1 || f.Buffs[0].EndsAtMs != 140000 || f.Buff != nil || !f.visible(nativeSkillOverlaySettings{OverlayEnabled: true}, 100001) {
		t.Fatalf("buff-only: %+v", f)
	}
	if w, h := f.dimensions(); w != 160 || h != 22 {
		t.Fatalf("buff-only: %dx%d", w, h)
	}
}

func TestTimelineOptionalKeysAndLongGroup(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	for i := range cfg.Plan {
		cfg.Plan[i].Key = ""
	}
	cfg.Plan[1].Repeat = 120
	cfg.normalize()
	if !cfg.Enabled || len(cfg.Plan) != 4 || cfg.Plan[1].Repeat != 99 {
		t.Fatalf("optional keys or repeats: %+v", cfg)
	}
	r.syncTimeline()
	at := int64(100000)
	for pass := 1; pass <= 99; pass++ {
		playTimelineTest(r, 30102, at)
		f := r.timelineFrame(at + 1)
		if len(f.Held) != 1 || f.Held[0].ID != 59040 || f.Held[0].Key != "" || f.Slots[0].ID != 30202 || f.Slots[0].Key != "" || f.Slots[0].Pass != pass || f.Slots[0].Repeat != 99 {
			t.Fatalf("bad group state at round %d: %+v", pass, f)
		}
		playTimelineTest(r, 30202, at+300)
		at += 600
	}
	f := r.timelineFrame(at)
	if f.Slots[0].Pass != 1 || f.Slots[0].ID != 30102 || f.Held[0].SinceMs != 100000 {
		t.Fatalf("round did not wrap: %+v", f)
	}
	cfg.Plan[1].Key, cfg.Plan[2].Key = "a", "A"
	cfg.normalize()
	if cfg.Enabled {
		t.Fatal("duplicate nonempty keys accepted")
	}
}

func TestTimelineMultipleHeldAndReserveGeometry(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan = append(cfg.Plan, timelineSkill{ID: 59042, Name: "Snow", Reserve: true}, timelineSkill{ID: 59045, Name: "Seal", Reserve: true})
	cfg.normalize()
	r.syncTimeline()
	playTimelineTest(r, 30202, 100000)
	f := r.timelineFrame(106000)
	if len(f.Held) != 2 || len(f.Slots) != 1 || len(f.Reserves) != 2 || f.Held[0].ID != 59040 || f.Held[1].ID != 30102 {
		t.Fatalf("missing held skills: %+v", f)
	}
	for _, tc := range []struct {
		dir          string
		w, h, dx, dy int
	}{
		{"right", 260, 104, -188, 0}, {"left", 260, 104, 120, 0}, {"down", 160, 250, 0, -168}, {"up", 160, 250, 0, 104},
	} {
		f.Direction = tc.dir
		w, h := f.dimensions()
		x, y := f.offset()
		if w != tc.w || h != tc.h || x != tc.dx || y != tc.dy {
			t.Errorf("%s: got %dx%d (%d,%d)", tc.dir, w, h, x, y)
		}
	}
	playTimelineTest(r, 59040, 107000)
	if f := r.timelineFrame(108000); len(f.Held) != 1 || f.Held[0].ID != 30102 || f.Held[0].SinceMs != 100000 {
		t.Fatalf("wrong skill released: %+v", f)
	}
}
