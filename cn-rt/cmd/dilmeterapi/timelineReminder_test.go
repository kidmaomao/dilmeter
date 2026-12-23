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
		if f == nil || f.Slots[0].ID != id || f.Slots[0].Round != round || f.Locked != locked {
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
	if f.Slots[0].Round != 2 || f.Slots[0].ID != 30202 || f.Held[0].SinceMs != 100000 {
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
func TestTimelineHeldReturnsWhenHealingTouchCools(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	// Put the higher-ranked skill second to distinguish priority from plan order.
	cfg.Plan = []timelineSkill{
		{ID: 59009, Name: "音波洗礼", Key: "4", CD: 8, Priority: 2},
		{ID: 59001, Name: "救赎回音", Key: "2", Type: "variable", CD: 10, Priority: 1},
		{ID: 59000, Name: "治愈之手", Key: "1", CD: 3, Priority: 3},
		{ID: 59004, Name: "净化", Key: "Q", Reserve: true},
		{ID: 59002, Name: "活力", Type: "buff", Duration: 300},
	}
	cfg.normalize()
	r.syncTimeline()
	playTimelineTest(r, 59002, 99000)
	playTimelineTest(r, 59000, 100000)
	for _, at := range []int64{100000, 100200, 100000 + timelineHoldPauseMs - 1} {
		f := r.timelineFrame(at)
		if len(f.Held) != 2 || f.Held[0].ID != 59001 || f.Held[1].ID != 59009 ||
			len(f.Slots) != 1 || f.Slots[0].ID != 59000 {
			t.Fatalf("freshly skipped attacks disappeared on the same cast: %+v", f)
		}
	}
	for _, at := range []int64{100000 + timelineHoldPauseMs, 102200, 103000, 104000} {
		f := r.timelineFrame(at)
		if len(f.Slots) != 2 || f.Slots[0].ID != 59001 || f.Slots[0].Casts != 0 || f.Slots[0].ReadyAtMs > at ||
			f.Slots[1].ID != 59000 || f.Slots[1].ReadyAtMs != 103000 || f.LastID != 59000 || f.LastAtMs != 100000 ||
			len(f.Held) != 1 || f.Held[0].ID != 59009 || f.Held[0].SinceMs != 100000 || len(f.Reserves) != 1 || len(f.Buffs) != 1 {
			t.Fatalf("at %d: expected Echo before Healing Touch and only Sonic Wave held: %+v", at, f)
		}
	}
	// Skip Echo a second time, then use it before the next overlay frame.
	playTimelineTest(r, 59000, 104100)
	playTimelineTest(r, 59001, 104300)
	if f := r.timelineFrame(104500); len(f.Held) != 0 || len(f.Slots) != 3 || f.Slots[0].ID != 59009 ||
		f.Slots[1].ID != 59000 || f.Slots[2].ID != 59001 || f.Slots[2].Casts != 1 {
		t.Fatalf("next held attack did not return: %+v", f)
	}
	r.onEvent(&event.EventSkillCooldown{EventBase: event.EventBase{Id: "1"}, SkillId: 59001, Reset: true, AtMs: 104600})
	if f := r.timelineFrame(104600); f.Slots[0].ID != 59001 || f.Slots[0].ReadyAtMs != 104600 {
		t.Fatalf("variable cooldown reset lost: %+v", f)
	}
}

func TestTimelineRestartRepeatedOpenerHoldsEcho(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan = []timelineSkill{
		{ID: 59009, Name: "音波洗礼", Key: "4", CD: 1, Priority: 3, Repeat: 2, Link: true, GroupRepeat: 1},
		{ID: 59001, Name: "救赎回音", Key: "2", Type: "variable", CD: 5, Priority: 1},
		{ID: 59000, Name: "治愈之手", Key: "1", CD: 3, Priority: 2},
		{ID: 59004, Name: "净化", Key: "Q", Reserve: true},
	}
	cfg.normalize()
	r.syncTimeline()
	playTimelineTest(r, 59000, 99000)
	playTimelineTest(r, 59009, 100000)
	playTimelineTest(r, 59009, 101100)
	if f := r.timelineFrame(102150); f.Slots[0].ID != 59001 || len(f.Held) != 0 {
		t.Fatalf("Echo should be the ready follow-up: %+v", f)
	}
	// Skip Echo and keep pressing 4. Restart the pair exactly once per
	// accepted cast and preserve the original hold across subsequent pairs.
	for i := 0; i < 6; i++ {
		at := int64(102200 + i*1100)
		playTimelineTest(r, 59009, at)
		playTimelineTest(r, 59009, at+3)
		for _, delta := range []int64{50, 800, 1050} {
			f := r.timelineFrame(at + delta)
			if len(f.Held) == 0 || f.Held[0].ID != 59001 || f.Held[0].SinceMs != 102200 ||
				f.LastID != 59009 || f.LastAtMs != at || len(f.Reserves) != 1 {
				t.Fatalf("cast %d at +%d: ready Echo not held: %+v", i+1, delta, f)
			}
			found := false
			for _, s := range f.Slots {
				if s.ID == 59001 {
					t.Fatal("Echo appeared both held and in the main lane")
				}
				if s.ID == 59009 {
					found = s.Pass == 2-i%2 && s.Casts == 3+i && s.ReadyAtMs == at+1000
				}
			}
			if !found {
				t.Fatalf("opener missing or wrong repeat count after cast %d: %+v", i+1, f.Slots)
			}
		}
	}
	playTimelineTest(r, 59001, 108900)
	if tm := r.timeline.timers[59001]; tm.positions[0].idleSince != 0 || tm.casts != 1 || tm.ready != 113900 {
		t.Fatalf("catch-up cast lost: %+v", tm)
	}
}

func TestTimelineFreshHoldWhileCastingAndAfterPause(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan = []timelineSkill{
		{ID: 59001, Name: "Echo", Priority: 1, CD: 5},
		{ID: 59009, Name: "Wave", Priority: 2, CD: 1, Repeat: 2},
		{ID: 59000, Name: "Touch", Priority: 3, CD: 3},
	}
	cfg.normalize()
	r.syncTimeline()
	playTimelineTest(r, 59000, 100000)
	playTimelineTest(r, 59009, 100300)
	playTimelineTest(r, 59009, 101350)
	playTimelineTest(r, 59009, 102400)
	if f := r.timelineFrame(102700); len(f.Held) != 1 || f.Held[0].ID != 59001 || f.Held[0].SinceMs != 100000 {
		t.Fatalf("the next cast consumed the original hold: %+v", f)
	}
}

func TestTimelineHeldWaitsForReadyFollowUps(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan = []timelineSkill{
		{ID: darkEnergySkillID, Name: "Ignition", Priority: 1, CD: 36},
		{ID: 59001, Name: "Echo", Priority: 2, CD: 10},
		{ID: 10, Name: "Water", Priority: 3, CD: 9, Link: true, GroupRepeat: 1},
		{ID: 11, Name: "Pierce", Priority: 4, Repeat: 3},
	}
	cfg.normalize()
	r.skillCooldowns[darkEnergySkillID] = nativeSkillCooldownRuntime{UsedAtMs: 60000, ReadyAtMs: 96000}
	r.syncTimeline()
	energy := func(percent float64) {
		r.onEvent(&event.EventSkillEnergy{EventBase: event.EventBase{Id: "1", At: 100}, SkillId: darkEnergySkillID, Active: true, Percent: percent})
	}
	energy(100)
	playTimelineTest(r, 10, 100100)
	for i := 1; i <= 3; i++ {
		at := int64(100100 + 250*i)
		if i == 2 {
			// Energy events only have second precision. The ready repeat
			// must not appear to be cooling from a later millisecond.
			energy(60)
		}
		f := r.timelineFrame(at - 1)
		wantHeld := 1
		if i == 1 {
			wantHeld = 2
		}
		if !f.Locked || f.Slots[0].ID != 11 || f.Slots[0].Pass != i || len(f.Held) != wantHeld {
			t.Fatalf("interrupted follow-up %d: %+v", i, f)
		}
		playTimelineTest(r, 11, at)
	}
	if f := r.timelineFrame(100900); f.Locked || f.Slots[0].ID != 59001 || len(f.Held) != 0 ||
		f.Slots[3].ID != darkEnergySkillID || f.Slots[2].ReadyAtMs != 109100 {
		t.Fatalf("expected ready hold after final repeat, skipping low energy: %+v", f)
	}
}

func TestTimelineSkipInsideRepeatedGroup(t *testing.T) {
	r := newTimelineTestRuntime()
	playTimelineTest(r, 30202, 100000)
	f := r.timelineFrame(100100)
	if len(f.Held) != 2 || f.Held[0].Key != "Q" || f.Held[1].Key != "W" || len(f.Slots) != 1 || f.Slots[0].Key != "E" || f.Slots[0].Round != 2 || f.Feedback == "wrong" {
		t.Fatalf("did not advance within combo: %+v", f)
	}
	playTimelineTest(r, 30202, 100800)
	if f := r.timelineFrame(100900); f.Slots[0].Round != 1 || f.Held[1].SinceMs != 100000 {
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
	if x, y := f.offset(); x != -102 || y != -22 {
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
	if w, h := f.dimensions(); w != 160 || h != 108 {
		t.Fatalf("fan dimensions %dx%d", w, h)
	}
	f.Direction = "down"
	if w, h := f.dimensions(); w != 160 || h != 186 {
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
func TestTimelineHolyChargeOnly(t *testing.T) {
	s := timelineSkill{ID: holyEnergySkillID, Name: "牺牲之惩戒", Type: "variable", CD: 30, Priority: 1}
	s.CastSound.SoundMode = "none"
	s.ReadySound.SoundMode = "harp"
	r, heard := timelineSoundFixture(t, s)
	cfg := &r.settings.Timeline
	cfg.Plan = append(cfg.Plan, timelineSkill{ID: 30102, Name: "Thunder", Priority: 2})
	cfg.normalize()
	r.syncTimeline()
	tm := r.timeline.timers[holyEnergySkillID]
	if tm.skill.CD != 0 {
		t.Fatalf("pure energy inherited a timer: %v", tm.skill.CD)
	}
	set := func(id, metadata string, at, expiry int64) {
		r.onEvent(&event.EventCharacterConditionEnable{EventBase: event.EventBase{Id: id, At: at / 1000}, CCId: 1179, Metadata: metadata, DisableAtMs: expiry})
	}
	check := func(at int64, ready bool, n int) {
		t.Helper()
		f := r.timelineFrame(at)
		if (f.Slots[0].ID == holyEnergySkillID) != ready || tm.available(at) != ready || len(*heard) != n {
			t.Fatalf("at %d got %d available=%t sounds=%v", at, f.Slots[0].ID, tm.available(at), *heard)
		}
	}
	check(99000, false, 0)
	set("other", "MCNPGV:f:100;", 100000, 0)
	check(100010, false, 0)
	set("1", "MCNPGIPT:f:123;", 101000, 0)
	check(101010, false, 0)
	set("1", "MCNPGV:f:99.99;", 102000, 0)
	check(102010, false, 0)
	set("1", "MCNPGV:f:100;", 103000, 0)
	check(103010, true, 1)
	set("1", "MCNPGV:f:100;", 104000, 0)
	check(104010, true, 1)
	playTimelineTest(r, holyEnergySkillID, 104100)
	check(104110, false, 1)
	check(105500, false, 1)
	set("1", "MCNPGV:f:45;", 106000, 0)
	check(106010, false, 1)
	set("1", "MCNPGV:f:100;", 107000, 108010)
	check(107010, true, 2)
	check(108010, false, 2)
	set("1", "junk", 109000, 0)
	check(109010, false, 2)
	set("1", "MCNPGV:f:100;", 110000, 0)
	check(110010, true, 3)
	r.onEvent(&event.EventCharacterConditionDisable{EventBase: event.EventBase{Id: "1", At: 112}, CCId: 1179})
	check(112010, false, 3)
}

func TestTimelineChargeWaitAndRestart(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan = []timelineSkill{{ID: holyEnergySkillID, Name: "牺牲之惩戒"}}
	cfg.normalize()
	r.syncTimeline()
	r.entities["3"] = &nativeReminderEntity{Known: true, Active: true, ID: "3", RaceID: 7603, MaximumHealth: nativeBossMinimumHealth}
	r.selectedTargetID = "3"
	full := func(at int64) {
		r.onEvent(&event.EventCharacterConditionEnable{EventBase: event.EventBase{Id: "1", At: at}, CCId: 1179, Metadata: "MCNPGV:f:100;"})
	}
	full(99)
	playTimelineTest(r, holyEnergySkillID, 100000)
	// The overlay may not have drawn any frames while the gauge refilled.
	full(110)
	r.timelineFrame(113999)
	if r.timeline.score.Total != 1 {
		t.Fatalf("time spent charging was scored as a gap: %+v", r.timeline.score)
	}
	r.timelineFrame(114000)
	if r.timeline.score.Total != 2 {
		t.Fatalf("missed four seconds of actual availability: %+v", r.timeline.score)
	}
	cfg.Plan[0].Link = true
	cfg.Plan = append(cfg.Plan, timelineSkill{ID: 30102, Name: "Thunder"})
	cfg.normalize()
	r.syncTimeline()
	playTimelineTest(r, holyEnergySkillID, 115000)
	if f := r.timelineFrame(115010); len(f.Slots) != 2 || f.Slots[0].ID != 30102 || f.Slots[1].Energy == nil || *f.Slots[1].Energy != 0 {
		t.Fatalf("charging opener missing from queue: %+v", f)
	}
	full(125)
	playTimelineTest(r, holyEnergySkillID, 125100)
	if f := r.timelineFrame(125110); len(f.Held) != 1 || f.Held[0].ID != 30102 {
		t.Fatalf("recharged opener treated as spammable filler: %+v", f)
	}
}

func TestTimelineDarkBothRequirements(t *testing.T) {
	s := timelineSkill{ID: darkEnergySkillID, Name: "烬火引燃", CD: 5, Priority: 1}
	s.ReadyLead = 2
	s.CastSound.SoundMode = "none"
	s.ReadySound.SoundMode = "harp"
	r, heard := timelineSoundFixture(t, s)
	gauge := func(at int64, n float64) {
		r.onEvent(&event.EventSkillEnergy{EventBase: event.EventBase{Id: "1", At: at / 1000}, SkillId: darkEnergySkillID, Percent: n, Active: true})
	}
	check := func(at int64, ready bool, n int) {
		t.Helper()
		r.timelineFrame(at)
		if r.timeline.timers[darkEnergySkillID].available(at) != ready || len(*heard) != n {
			t.Fatalf("at %d want ready=%t sounds=%d got %t %v", at, ready, n, r.timeline.timers[darkEnergySkillID].available(at), *heard)
		}
	}
	check(97000, false, 0)
	gauge(98000, 99.99)
	check(98001, false, 0)
	gauge(99000, 100)
	check(99001, true, 1)
	gauge(99000, 100)
	check(99999, true, 1)
	playTimelineTest(r, darkEnergySkillID, 100000)
	check(100050, false, 1)
	gauge(101000, 100)
	check(103000, false, 1)
	check(104999, false, 1)
	check(105000, true, 2)
	check(105010, true, 2)
	playTimelineTest(r, darkEnergySkillID, 106000)
	check(111010, false, 2)
	gauge(112000, 96)
	check(112100, false, 2)
	gauge(113000, 100)
	check(113010, true, 3)
	gauge(114000, 100)
	check(114010, true, 3)
	r.onEvent(&event.EventLocalEntity{EventBase: event.EventBase{Id: "1", At: 115}, Reset: true})
	gauge(116000, 100)
	check(116010, true, 4)
}

func TestTimelineChargeReserves(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan = []timelineSkill{
		{ID: holyEnergySkillID, Name: "牺牲之惩戒", Reserve: true, CD: 30},
		{ID: darkEnergySkillID, Name: "烬火引燃", Reserve: true},
		{ID: 30102, Name: "Thunder"},
	}
	cfg.normalize()
	r.syncTimeline()
	check := func(at int64, holy, dark int, ready bool, deadline int64) {
		t.Helper()
		f := r.timelineFrame(at)
		if len(f.Reserves) != 2 || len(f.Held) != 0 || len(f.Slots) != 1 || f.Slots[0].ID != 30102 ||
			f.Reserves[0].Energy == nil || *f.Reserves[0].Energy != holy || f.Reserves[0].ReadyAtMs > at ||
			f.Reserves[1].Energy == nil || *f.Reserves[1].Energy != dark || r.timeline.timers[darkEnergySkillID].available(at) != ready || f.Reserves[1].ReadyAtMs != deadline {
			t.Fatalf("unexpected charge hand at %d: %+v", at, f)
		}
	}
	check(99000, -1, -1, false, 0)
	r.onEvent(&event.EventCharacterConditionEnable{EventBase: event.EventBase{Id: "1", At: 100}, CCId: 1179, Metadata: "MCNPGV:f:100;"})
	r.onEvent(&event.EventSkillEnergy{EventBase: event.EventBase{Id: "1", At: 100}, SkillId: darkEnergySkillID, Active: true, Percent: 100})
	check(100010, 100, 100, true, 0)
	playTimelineTest(r, holyEnergySkillID, 101000)
	playTimelineTest(r, darkEnergySkillID, 102000)
	check(102010, 0, 0, false, 138000)
	r.onEvent(&event.EventCharacterConditionEnable{EventBase: event.EventBase{Id: "1", At: 103}, CCId: 1179, Metadata: "MCNPGV:f:80;"})
	r.onEvent(&event.EventSkillEnergy{EventBase: event.EventBase{Id: "1", At: 103}, SkillId: darkEnergySkillID, Active: true, Percent: 100})
	check(103010, 80, 100, false, 138000)
	if r.timeline.timers[darkEnergySkillID].available(137999) || !r.timeline.timers[darkEnergySkillID].available(138000) || r.timeline.score.Total != 0 {
		t.Fatal("reserve availability or score changed")
	}
}

func TestTimelineIgnitionPreservesCast(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan = []timelineSkill{{ID: darkEnergySkillID, Name: "Ignition", CD: 5}}
	cfg.normalize()
	r.syncTimeline()
	full := func(at int64) {
		r.onEvent(&event.EventSkillEnergy{EventBase: event.EventBase{Id: "1", At: at}, SkillId: darkEnergySkillID, Active: true, Percent: 100})
	}
	full(99)
	playTimelineTest(r, darkEnergySkillID, 100000)
	full(101)
	cfg.Enabled = false
	r.syncTimeline()
	cfg.Enabled = true
	r.syncTimeline()
	tm := r.timeline.timers[darkEnergySkillID]
	if tm.available(104999) || !tm.available(105000) {
		t.Fatal("toggling the timeline lost the recorded cooldown")
	}
	playTimelineTest(r, darkEnergySkillID, 106000)
	r.onEvent(&event.EventLocalEntity{EventBase: event.EventBase{Id: "2", At: 107}, Reset: true})
	r.onEvent(&event.EventSkillEnergy{EventBase: event.EventBase{Id: "2", At: 108}, SkillId: darkEnergySkillID, Active: true, Percent: 100})
	if !r.timeline.timers[darkEnergySkillID].available(108000) {
		t.Fatal("new character inherited a previous cast")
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
	if f := r.timelineFrame(100300); f.Slots[0].ID != 59047 || f.Slots[0].ReadyAtMs != 0 {
		t.Fatalf("first full gauge did not take priority: %+v", f)
	}
	playTimelineTest(r, 59047, 101000)
	if f := r.timelineFrame(101100); f.Slots[0].ID != 30102 || f.Slots[1].ReadyAtMs != 137000 {
		t.Fatalf("priority skipped cooldown: %+v", f)
	}
	energy(100)
	if f := r.timelineFrame(136999); f.Slots[0].ID != 30102 {
		t.Fatal("early activation")
	}
	if f := r.timelineFrame(137000); f.Slots[0].ID != 59047 {
		t.Fatal("full and cooled skill not prioritized")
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
	if w, h := f.dimensions(); w != 162 || h != 108 || len(f.Slots) != 3 || len(f.Buffs) != 1 {
		t.Fatalf("horizontal: %dx%d %+v", w, h, f)
	}
	f.Direction = "down"
	f.Held = []timelineHeld{{ID: 1, SinceMs: 99000}}
	if w, h := f.dimensions(); w != 160 || h != 264 {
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
	cfg.Plan[1].GroupRepeat = 120
	cfg.normalize()
	if !cfg.Enabled || len(cfg.Plan) != 4 || cfg.Plan[1].GroupRepeat != 99 {
		t.Fatalf("optional keys or repeats: %+v", cfg)
	}
	r.syncTimeline()
	at := int64(100000)
	for pass := 1; pass <= 99; pass++ {
		playTimelineTest(r, 30102, at)
		f := r.timelineFrame(at + 1)
		if len(f.Held) != 1 || f.Held[0].ID != 59040 || f.Held[0].Key != "" || f.Slots[0].ID != 30202 || f.Slots[0].Key != "" || f.Slots[0].Round != pass || f.Slots[0].GroupRepeat != 99 {
			t.Fatalf("bad group state at round %d: %+v", pass, f)
		}
		playTimelineTest(r, 30202, at+300)
		at += 600
	}
	f := r.timelineFrame(at)
	if f.Slots[0].Round != 1 || f.Slots[0].ID != 30102 || f.Held[0].SinceMs != 100000 {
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
		{"right", 196, 137, -124, -22}, {"left", 196, 137, 0, -22}, {"down", 160, 250, 0, -164}, {"up", 160, 250, 0, -22},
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

func TestTimelineSixStepCycle(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan = []timelineSkill{
		{ID: 10, Name: "光辉之审判", Key: "1", Type: "variable", CD: 5, Link: true, GroupRepeat: 1},
		{ID: 11, Name: "无限连击", Key: "2", CD: 2, Link: true},
		{ID: 12, Name: "盾牌重装", Key: "3", Link: true},
		{ID: 10, Name: "光辉之审判", Key: "1", Link: true},
		{ID: 11, Name: "无限连击", Key: "2", Link: true},
		{ID: 13, Name: "风车", Key: "4"},
	}
	cfg.normalize()
	if !cfg.Enabled || len(cfg.Plan) != 6 || cfg.Plan[3].CD != 5 || cfg.Plan[3].Type != "variable" || cfg.Plan[4].Key != "2" {
		t.Fatalf("shared skill definitions lost: %+v", cfg.Plan)
	}
	r.syncTimeline()
	r.entities["3"] = &nativeReminderEntity{Known: true, Active: true, ID: "3", RaceID: 7603, MaximumHealth: nativeBossMinimumHealth}
	r.selectedTargetID = "3"
	ids := []uint16{10, 11, 12, 10, 11, 13}
	for n := 0; n < 12; n++ {
		i := n % len(ids)
		at := int64(100000 + 1000*n)
		f := r.timelineFrame(at)
		if len(f.Held) > 0 || len(f.Slots) < len(ids)-i {
			t.Fatalf("step %d missing: %+v", n, f)
		}
		for j, id := range ids[i:] {
			if s := f.Slots[j]; s.ID != id || s.Position != uint16(i+j+1) || s.Pass != 1 {
				t.Fatalf("step %d, slot %d got %d @%d", n, j, s.ID, s.Position)
			}
		}
		if f.Slots[0].ReadyAtMs > at {
			t.Fatalf("shared deadline not reduced on step %d: %+v", n, f.Slots[0])
		}
		playTimelineTest(r, ids[i], at)
		playTimelineTest(r, ids[i], at+5)
		after := r.timelineFrame(at + 10)
		if after.LastPosition != uint16(i+1) || after.LastID != ids[i] || after.Slots[0].Position != uint16((i+1)%6+1) || r.timeline.score.Hits != n+1 {
			t.Fatalf("cast advanced wrong position %d: %+v", n, after)
		}
		if ids[i] == 10 {
			if i == 0 && (len(after.Slots) != 5 || after.Slots[2].ReadyAtMs != at+5000) {
				t.Fatalf("second A cooldown: %+v", after.Slots)
			}
			r.onEvent(&event.EventSkillCooldown{EventBase: event.EventBase{Id: "1"}, SkillId: 10, ReduceMs: 2000, AtMs: at + 100})
			if r.timeline.timers[10].ready != at+3000 {
				t.Fatal("cooldown reduction must be applied once")
			}
		}
		if i == 2 {
			r.settings.Timeline.Labels = !r.settings.Timeline.Labels
			r.syncTimeline()
		}
	}
	if r.timeline.timers[10].casts != 4 || r.timeline.timers[11].casts != 4 || r.timeline.timers[12].casts != 2 || r.timeline.timers[13].casts != 2 {
		t.Fatal("wrong per-skill cast counts")
	}
}

func TestTimelineReusedSkillCountsPerPosition(t *testing.T) {
	r := newTimelineTestRuntime()
	c := &r.settings.Timeline
	c.Plan = []timelineSkill{
		{ID: 10, Name: "A", Repeat: 2, GroupRepeat: 2, Link: true},
		{ID: 11, Name: "B", Link: true},
		{ID: 10, Name: "A", Repeat: 3},
	}
	c.normalize()
	r.syncTimeline()
	for i, pos := range []uint16{1, 1, 2, 3, 3, 3, 1, 1, 2, 3, 3, 3, 1} {
		at := int64(100000 + 300*i)
		s := r.timelineFrame(at).Slots[0]
		if s.Position != pos || s.Pass != []int{1, 2, 1, 1, 2, 3}[i%6] || s.Round != i/6%2+1 {
			t.Fatalf("cast %d: %+v", i, s)
		}
		playTimelineTest(r, s.ID, at)
	}
}

func TestTimelineLinkedStepRepetitions(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	if cfg.Plan[1].GroupRepeat != 2 || cfg.Plan[1].Repeat != 1 {
		t.Fatal("legacy whole-chain repeat was lost")
	}
	cfg.Plan = []timelineSkill{
		{ID: 10, Name: "Water", Link: true, GroupRepeat: 1, Repeat: 1, Priority: 1, CD: 9},
		{ID: 11, Name: "Pierce", Repeat: 3, Priority: 2},
		{ID: 12, Name: "Filler", Priority: 3},
	}
	cfg.normalize()
	r.syncTimeline()
	playTimelineTest(r, 10, 100000)
	for i := 1; i <= 3; i++ {
		at := 100000 + int64(i)*400
		f := r.timelineFrame(at - 1)
		if s := f.Slots[0]; s.ID != 11 || s.Pass != i || s.Repeat != 3 || !f.Locked || f.Slots[2].ID != 10 || f.Slots[2].ReadyAtMs != 109000 {
			t.Fatalf("step %d: %+v", i, f)
		}
		playTimelineTest(r, 11, at)
		playTimelineTest(r, 11, at+2)
		if f = r.timelineFrame(at + 10); f.LastAtMs != at || f.LastID != 11 {
			t.Fatalf("animation signal: %+v", f)
		}
	}
	if f := r.timelineFrame(101300); f.Slots[0].ID != 12 || f.Locked || f.Slots[1].ID != 11 || f.Slots[2].ReadyAtMs != 109000 {
		t.Fatalf("chain did not advance: %+v", f)
	}
}

func TestTimelineScoreIndependentOfSequence(t *testing.T) {
	r := newTimelineTestRuntime()
	r.settings.Timeline.Plan = append(r.settings.Timeline.Plan, timelineSkill{ID: 22, Name: "Reserve", Reserve: true})
	r.settings.Timeline.normalize()
	r.syncTimeline()
	r.entities["3"] = &nativeReminderEntity{Known: true, Active: true, ID: "3", RaceID: 7603, MaximumHealth: nativeBossMinimumHealth}
	r.selectedTargetID = "3"
	playTimelineTest(r, 30102, 100000)
	playTimelineTest(r, 30102, 101000) // repeat the previous step
	playTimelineTest(r, 30102, 102000)
	playTimelineTest(r, 30102, 102050) // duplicate
	playTimelineTest(r, 22, 105800)
	playTimelineTest(r, 53101, 108000)
	f := r.timelineFrame(109799)
	if len(f.Held) != 1 || f.Slots[0].ID != 30202 || r.timeline.score != (timelineResult{Hits: 3, Total: 3, Peak: 3}) {
		t.Fatalf("combo/held %+v, score %+v", f, r.timeline.score)
	}
	r.timelineFrame(109800)
	r.timelineFrame(125000)
	playTimelineTest(r, 22, 126000)
	r.timelineFrame(134000)
	if r.timeline.score.Total != 4 || r.timeline.combo != 0 {
		t.Fatalf("one gap expected: %+v", r.timeline.score)
	}
	playTimelineTest(r, 30202, 135000)
	playTimelineTest(r, 30102, 139001) // no frame in between
	if r.timeline.score != (timelineResult{Hits: 5, Total: 7, Peak: 3}) || r.timeline.combo != 1 {
		t.Fatalf("sparse frames: %+v", r.timeline.score)
	}
	r.bossMechanics["test"] = nativeBossMechanicRuntime{BossID: "3", EndsAtMs: 151000}
	r.timelineFrame(141000)
	r.timelineFrame(151001)
	playTimelineTest(r, 30202, 154500)
	if r.timeline.score != (timelineResult{Hits: 6, Total: 8, Peak: 3}) {
		t.Fatalf("mechanic counted: %+v", r.timeline.score)
	}
}

func TestTimelineCooldownPauseAndOrdering(t *testing.T) {
	r := newTimelineTestRuntime()
	cfg := &r.settings.Timeline
	cfg.Plan = cfg.Plan[:1]
	cfg.normalize()
	r.syncTimeline()
	r.entities["3"] = &nativeReminderEntity{Known: true, Active: true, ID: "3", RaceID: 7603, MaximumHealth: nativeBossMinimumHealth}
	r.selectedTargetID = "3"
	playTimelineTest(r, 59040, 100000)
	r.timelineFrame(107000)
	r.timelineFrame(111999)
	if r.timeline.score.Total != 1 {
		t.Fatal("cooldown counted as a gap")
	}
	r.timelineFrame(112000)
	if r.timeline.score.Total != 2 {
		t.Fatal("ready gap not counted")
	}
	cfg.Count = 3
	cfg.Plan = nil
	for i := 1; i <= 6; i++ {
		cfg.Plan = append(cfg.Plan, timelineSkill{ID: uint16(i), Name: "Test", Priority: 7 - i})
	}
	cfg.normalize()
	r.syncTimeline()
	playTimelineTest(r, 2, 120000)
	if f := r.timelineFrame(120001); len(f.Held) != 4 || f.Held[0].ID != 6 || f.Held[3].ID != 3 {
		t.Fatalf("held rank %+v", f.Held)
	}
	r.timeline.clearHeld()
	for id, tm := range r.timeline.timers {
		tm.ready = 130000 + int64(id)*1000
	}
	if f := r.timelineFrame(130000); len(f.Slots) != 3 || f.Slots[0].ID != 1 || f.Slots[2].ID != 3 {
		t.Fatalf("cooldown sort before truncation %+v", f.Slots)
	}
}

func TestTimelineNameModesPreserveHeldAndRotation(t *testing.T) {
	r := newTimelineTestRuntime()
	playTimelineTest(r, 30102, 100000)
	for _, mode := range []struct{ labels, queue bool }{{true, false}, {true, true}, {false, true}} {
		r.settings.Timeline.Labels, r.settings.Timeline.QueueLabels = mode.labels, mode.queue
		r.syncTimeline()
		f := r.timelineFrame(347000)
		if f.Labels != mode.labels || f.QueueLabels != (mode.labels && mode.queue) || len(f.Held) != 1 || f.Held[0].Key != "Q" || f.Slots[0].Key != "E" {
			t.Fatalf("name mode should affect only labels: %+v", f)
		}
	}
}
