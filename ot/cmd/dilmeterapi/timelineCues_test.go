package main

import (
	"encoding/json"
	"gitlab.com/prilus/mabidilmeter/lib/event"
	"slices"
	"strings"
	"testing"
)

func timelineSoundFixture(t *testing.T, skill timelineSkill) (*nativeReminderRuntime, *[]string) {
	t.Helper()
	r := newTimelineTestRuntime()
	r.settings.Timeline.Plan = []timelineSkill{skill}
	r.settings.Timeline.normalize()
	r.syncTimeline()
	var sounds []string
	r.playSound = func(req nativeReminderSoundRequest) bool {
		if req.Volume != 55 || req.Priority {
			t.Fatalf("unexpected gain or channel %+v", req)
		}
		sounds = append(sounds, req.Kind)
		return true
	}
	return r, &sounds
}

func TestTimelineCuesAutomaticBoundary(t *testing.T) {
	for _, tc := range []struct {
		cd   float64
		mode string
		want bool
	}{
		{0, "", false}, {1.5, "auto", false}, {3, "auto", false}, {3.1, "auto", true},
		{0, "default", true}, {3, "harp", true}, {30, "none", false}, {9, "invalid", false},
	} {
		s := timelineSkill{ID: 30102, Name: "Thunder", CD: tc.cd}
		s.CastSound.SoundMode = tc.mode
		r, heard := timelineSoundFixture(t, s)
		playTimelineTest(r, s.ID, 100000)
		f := r.timelineFrame(100015)
		r.timelineFrame(100110)
		if f.LastEffect != "glide" || f.LastID != s.ID || len(*heard) != 0 && !tc.want || len(*heard) != 1 && tc.want {
			t.Fatalf("%+v %+v %v", tc, f, *heard)
		}
	}
}
func TestTimelineCuesLiveSwitchAndProgress(t *testing.T) {
	s := timelineSkill{ID: 21002, Name: "Shot", Repeat: 3}
	s.CastSound.SoundMode = "glide"
	r, heard := timelineSoundFixture(t, s)
	for i, kind := range []string{"glide", "tap", "finish"} {
		at := int64(100000 + 600*i)
		playTimelineTest(r, s.ID, at)
		playTimelineTest(r, s.ID, at+2)
		f := r.timelineFrame(at + 20)
		if f.LastEffect != kind {
			t.Fatal(f.LastEffect)
		}
		if i == 1 {
			r.settings.Timeline.Plan[0].CastSound.SoundMode = "finish"
			r.syncTimeline()
		}
		if i == 0 {
			r.settings.Timeline.Plan[0].CastSound.SoundMode = "none"
			r.settings.Timeline.Plan[0].BuffColor = "#abcdef"
			r.syncTimeline()
			if r.timelineFrame(at + 35).Slots[0].Pass != 2 {
				t.Fatal("editing sound/style reset the rotation")
			}
		}
	}
	if !slices.Equal(*heard, []string{"timeline-glide", "timeline-finish"}) {
		t.Fatal(*heard)
	}
	r.settings.Timeline.Audio.Enabled = false
	playTimelineTest(r, s.ID, 104000)
	r.timelineFrame(104005)
	r.settings.Timeline.Audio.Enabled = true
	r.timelineFrame(104100)
	if len(*heard) != 2 {
		t.Fatal("muted casts were replayed")
	}
}
func TestTimelineCuesVariableCooldown(t *testing.T) {
	s := timelineSkill{ID: 59040, Name: "Fire", CD: 10, Type: "variable"}
	s.ReadySound.SoundMode, s.ReadyLead = "harp", .5
	s.CastSound.SoundMode = "none"
	r, heard := timelineSoundFixture(t, s)
	playTimelineTest(r, s.ID, 100000)
	r.timelineFrame(100020)
	r.timelineAdjustment(&event.EventSkillCooldown{SkillId: s.ID, AtMs: 101000, ReduceMs: 2000})
	if r.timelineFrame(107499).Slots[0].ReadyAtMs != 108000 || len(*heard) != 0 {
		t.Fatal("early cue")
	}
	r.timelineFrame(107500)
	r.timelineFrame(108001)
	r.timelineFrame(110003)
	if !slices.Equal(*heard, []string{"timeline-harp"}) {
		t.Fatal(*heard)
	}
	r.settings.Timeline.Plan[0].ReadySound.SoundMode = "auto"
	r.syncTimeline()
	playTimelineTest(r, s.ID, 112000)
	r.timelineAdjustment(&event.EventSkillCooldown{SkillId: s.ID, AtMs: 113000, Reset: true})
	r.timelineFrame(113000)
	if len(*heard) != 1 {
		t.Fatal("reduced into quiet range")
	}
	r.settings.Timeline.Plan[0].ReadySound.SoundMode = "harp"
	r.syncTimeline()
	playTimelineTest(r, s.ID, 114000)
	r.timelineAdjustment(&event.EventSkillCooldown{SkillId: s.ID, AtMs: 114500, Reset: true})
	r.timelineFrame(114500)
	if len(*heard) != 2 {
		t.Fatal("explicit enable lost on reset")
	}
}
func TestTimelineCuesBuffRenewal(t *testing.T) {
	s := timelineSkill{ID: 59002, Name: "Song", Type: "buff", Duration: 30, Lead: 5, CD: 4}
	r, heard := timelineSoundFixture(t, s)
	r.timelineFrame(90000)
	playTimelineTest(r, s.ID, 100000)
	f := r.timelineFrame(100020)
	if f.Buffs[0].BuffStyle != "song" || f.Buffs[0].RenewedAtMs != 100020 {
		t.Fatal(f)
	}
	if w, h := f.dimensions(); w != 214 || h != 38 {
		t.Fatal(w, h)
	}
	r.settings.Timeline.Plan[0].BuffStyle = "mage"
	r.syncTimeline()
	f = r.timelineFrame(124998)
	if f.Buffs[0].BuffStyle != "mage" || f.Buffs[0].EndsAtMs != 130000 || len(*heard) != 1 {
		t.Fatalf("%+v %v", f, *heard)
	}
	r.timelineFrame(125000)
	r.timelineFrame(125100)
	playTimelineTest(r, s.ID, 126000)
	r.timelineFrame(126010)
	r.timelineFrame(151000)
	if !slices.Equal(*heard, []string{"timeline-bloom", "timeline-recall", "timeline-bloom", "timeline-recall"}) {
		t.Fatal(*heard)
	}
}
func TestTimelineCuesConditionAndSnapshot(t *testing.T) {
	s := timelineSkill{ID: 59002, Name: "Song", Type: "buff", CCID: 42, Lead: 4, CD: 0}
	s.RenewSound.SoundMode = "bloom"
	s.WarnSound.SoundMode = "recall"
	r, heard := timelineSoundFixture(t, s)
	apply := func(at int64, snapshot bool) {
		r.onEvent(&event.EventCharacterConditionEnable{EventBase: event.EventBase{Id: "1", At: at}, CCId: 42, DurationMs: 30000, Snapshot: snapshot})
		r.timelineFrame(at*1000 + 12)
	}
	apply(100, true)
	apply(100, false)
	playTimelineTest(r, s.ID, 118000)
	r.timelineFrame(118010)
	if len(*heard) > 0 {
		t.Fatal("snapshot, duplicate or unconfirmed refresh played")
	}
	apply(118, false)
	apply(118, false)
	r.timelineFrame(144000)
	if !slices.Equal(*heard, []string{"timeline-bloom", "timeline-recall"}) {
		t.Fatal(*heard)
	}
}
func TestTimelineIndependentCustomAndSpeech(t *testing.T) {
	s := timelineSkill{ID: 30102, Name: "Thunder", CD: 2, Type: "fixed"}
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	s.CastSound = timelineSoundChoice{SoundMode: "custom", CustomSoundID: a, CustomSoundName: "施放.wav"}
	s.ReadySound = timelineSoundChoice{SoundMode: "custom", CustomSoundID: b, CustomSoundName: "语音"}
	s.ReadyLead = .5
	r, _ := timelineSoundFixture(t, s)
	config, err := json.Marshal(r.settings.Timeline)
	if err != nil {
		t.Fatal(err)
	}
	var restored timelineSettings
	if err = json.Unmarshal(config, &restored); err != nil {
		t.Fatal(err)
	}
	restored.normalize()
	r.settings.Timeline = restored
	r.syncTimeline()
	var ids []string
	r.playSound = func(req nativeReminderSoundRequest) bool {
		if req.Kind != "timeline-custom" {
			t.Fatal(req)
		}
		ids = append(ids, req.SoundID)
		return true
	}
	playTimelineTest(r, s.ID, 100000)
	r.timelineFrame(100010)
	r.timelineFrame(101499)
	if !slices.Equal(ids, []string{a}) {
		t.Fatal(ids)
	}
	r.timelineFrame(101500)
	r.timelineFrame(102100)
	if !slices.Equal(ids, []string{a, b}) {
		t.Fatal(ids)
	}
	r.settings.Timeline.Plan[0].CastSound.SoundMode = "none"
	r.syncTimeline()
	playTimelineTest(r, s.ID, 103000)
	r.timelineFrame(103010)
	r.timelineFrame(104500)
	if !slices.Equal(ids, []string{a, b, b}) {
		t.Fatal(ids)
	}
}

func TestTimelineCuesPersistAndSanitize(t *testing.T) {
	var c timelineSettings
	err := json.Unmarshal([]byte(`{"plan":[{"id":12,"name":"Test","readyLead":0,"readySound":{"soundMode":"harp"},"castSound":{"soundMode":"default"},"buffColor":"#abcdaa","buffStyle":"bow"}],"audio":{"enabled":false,"volume":0,"quietSeconds":0}}`), &c)
	if err != nil {
		t.Fatal(err)
	}
	c.normalize()
	b, _ := json.Marshal(c)
	var back timelineSettings
	if err = json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back.Plan[0].CastSound.SoundMode != "default" || back.Plan[0].ReadySound.SoundMode != "harp" || back.Plan[0].BuffStyle != "bow" || back.Audio.Enabled || back.Audio.Volume != 0 {
		t.Fatal(string(b))
	}
	back.Plan[0].BuffColor = "bad"
	back.Plan[0].ReadySound.SoundMode = "../bad"
	back.normalize()
	if back.Plan[0].BuffColor != "" || back.Plan[0].ReadySound.SoundMode != "none" {
		t.Fatal(back.Plan[0])
	}
}
