package main

import (
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"gitlab.com/prilus/mabidilmeter/lib/event"
)

// Timeline keys are labels. Only game events can advance the live rotation.
type timelineSkill struct {
	Reserve  bool    `json:"reserve,omitempty"`
	ID       uint16  `json:"id"`
	Name     string  `json:"name"`
	Key      string  `json:"key"`
	Type     string  `json:"type"`
	CD       float64 `json:"cd"`
	Duration float64 `json:"duration"`
	Lead     float64 `json:"lead"`
	CCID     uint32  `json:"ccId,omitempty"`
	Priority int     `json:"priority"`
	Link     bool    `json:"link"`
	Repeat   int     `json:"repeat"`
}

type timelineSettings struct {
	Enabled    bool            `json:"enabled"`
	X          int             `json:"x"`
	Y          int             `json:"y"`
	Count      int             `json:"count"`
	Labels     bool            `json:"labels"`
	Direction  string          `json:"direction"`
	Coverage   string          `json:"coverage"`
	Beat       float64         `json:"beat"`
	ShowResult bool            `json:"showResult"`
	Plan       []timelineSkill `json:"plan"`
}

func (c *timelineSettings) normalize() {
	c.X, c.Y = max(-32000, min(32000, c.X)), max(-32000, min(32000, c.Y))
	c.Count = max(3, min(8, c.Count))
	switch c.Direction {
	case "up", "down", "left", "right":
	default:
		c.Direction = "right"
	}
	c.Beat = max(.25, min(10, c.Beat))
	if len(c.Plan) == 0 || len(c.Plan) > 36 {
		c.Enabled = false
		c.Plan = nil
		return
	}
	ids, keys := map[uint16]bool{}, map[string]bool{}
	coverageOK := c.Coverage == "off"
	for i := range c.Plan {
		s := &c.Plan[i]
		s.Key = strings.ToUpper(strings.TrimSpace(s.Key))
		s.Name = strings.TrimSpace(s.Name)
		invalidKey := s.Key != "" && (keys[s.Key] || len(s.Key) != 1 || !strings.Contains("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", s.Key))
		if s.ID == 0 || ids[s.ID] || invalidKey || s.Name == "" || utf8.RuneCountInString(s.Name) > 12 {
			c.Enabled = false
			c.Plan = nil
			return
		}
		ids[s.ID] = true
		if s.Key != "" {
			keys[s.Key] = true
		}
		if s.Type != "variable" && s.Type != "buff" {
			s.Type = "fixed"
		}
		s.CD = max(0, min(86400, s.CD))
		s.Duration = max(.1, min(86400, s.Duration))
		leadMax := s.Duration - .1
		if s.Type == "buff" && s.CCID != 0 {
			leadMax = 86400
		}
		s.Lead = max(0, min(leadMax, s.Lead))
		s.Priority = max(1, min(3, s.Priority))
		s.Repeat = max(1, min(99, s.Repeat))
		if s.Type == "buff" {
			s.Reserve = false
		}
		if s.Type == "buff" || s.Reserve {
			s.Link, s.Repeat = false, 1
			if i > 0 {
				c.Plan[i-1].Link = false
			}
		}
		if s.Type == "buff" && c.Coverage == strconv.Itoa(int(s.ID)) {
			coverageOK = true
		}
	}
	c.Plan[len(c.Plan)-1].Link = false
	if !coverageOK {
		c.Coverage = "auto"
	}
}

type timelineSlot struct {
	Energy *int `json:"energy,omitempty"`
	timelineSkill
	ReadyAtMs    int64   `json:"readyAtMs"`
	GroupReadyMs int64   `json:"groupReadyMs"`
	Group        uint16  `json:"group"`
	Pass         int     `json:"pass"`
	Cycle        float64 `json:"cycle"`
	Casts        int     `json:"casts"`
}
type timelineBuff struct {
	Untimed   bool    `json:"untimed,omitempty"`
	Key       string  `json:"key"`
	ReadyAtMs int64   `json:"readyAtMs"`
	ID        uint16  `json:"id"`
	Name      string  `json:"name"`
	Lead      float64 `json:"lead"`
	EndsAtMs  int64   `json:"endsAtMs"`
}
type timelineReserveCard struct {
	ID        uint16 `json:"id"`
	Name      string `json:"name"`
	Key       string `json:"key"`
	ReadyAtMs int64  `json:"readyAtMs"`
}
type timelineHeld struct {
	ID      uint16 `json:"id"`
	Name    string `json:"name"`
	Key     string `json:"key"`
	SinceMs int64  `json:"sinceMs"`
}
type timelineResult struct {
	Hits     int   `json:"hits"`
	Total    int   `json:"total"`
	Peak     int   `json:"peak"`
	EndsAtMs int64 `json:"endsAtMs"`
}
type timelineFrame struct {
	Direction          string                `json:"direction"`
	Reserves           []timelineReserveCard `json:"reserves,omitempty"`
	Buffs              []timelineBuff        `json:"buffs,omitempty"`
	Held               []timelineHeld        `json:"held,omitempty"`
	X                  int                   `json:"x"`
	Y                  int                   `json:"y"`
	Count              int                   `json:"count"`
	Labels             bool                  `json:"labels"`
	Beat               float64               `json:"beat"`
	Locked             bool                  `json:"locked"`
	Slots              []timelineSlot        `json:"slots"`
	Buff               *timelineBuff         `json:"buff,omitempty"`
	Result             *timelineResult       `json:"result,omitempty"`
	PreviewExpiresAtMs int64                 `json:"previewExpiresAtMs,omitempty"`
	Feedback           string                `json:"feedback,omitempty"`
	FeedbackUntil      int64                 `json:"feedbackUntil,omitempty"`
}

func (f *timelineFrame) visible(settings nativeSkillOverlaySettings, now int64) bool {
	if f == nil || len(f.Slots)+len(f.Buffs)+len(f.Held)+len(f.Reserves) == 0 {
		return false
	}
	if f.PreviewExpiresAtMs > 0 {
		return f.PreviewExpiresAtMs > now
	}
	return settings.playerOverlaysEnabled()
}

// Keep this in sync with timelineFan. Each held attack has a full slot.
// Only reserve cards overlap the outermost slot and each other.
func (f *timelineFrame) prefixSpan() int {
	pitch, stride := 60, 34
	if f.Direction == "up" || f.Direction == "down" {
		pitch, stride = 52, 32
	}
	held, reserves := len(f.Held), len(f.Reserves)
	if held == 0 && reserves > 0 {
		return pitch + (reserves-1)*stride
	}
	return held*pitch + reserves*stride
}

func (f *timelineFrame) dimensions() (width, height int) {
	prefix := f.prefixSpan()
	if len(f.Slots) > 0 || prefix > 0 {
		if f.Direction == "down" || f.Direction == "up" {
			width, height = 64, len(f.Slots)*52+prefix+8
			if f.Labels {
				width = 160
			}
		} else {
			width, height = len(f.Slots)*60+prefix+12, 64
			if f.Labels {
				height += 18
			}
		}
	}
	if len(f.Buffs) > 0 {
		width = max(width, 160)
		height += 22
	}
	return
}

// Extend slot zero backwards to keep the current attack anchored.
func (f *timelineFrame) offset() (x, y int) {
	if f.Count == 0 {
		return 0, 0
	}
	remaining := f.Count - len(f.Slots)
	switch f.Direction {
	case "up":
		y = remaining * 52
	case "down":
		y = -f.prefixSpan()
	case "left":
		x = remaining * 60
	default:
		x = -f.prefixSpan()
	}
	return
}

type timelineGroup struct {
	charging               bool
	steps                  []timelineSkill
	index, round, priority int
	spent                  bool
	due                    int64
}
type timelineTimer struct {
	untimed                         bool
	energy                          *int
	skill                           timelineSkill
	group                           *timelineGroup
	step                            int
	ready, expires, used, idleSince int64
	casts                           int
	confirmed                       bool
}
type timelineRun struct {
	attacks       int
	plan          []timelineSkill
	queue         []*timelineGroup
	timers        map[uint16]*timelineTimer
	feedback      string
	feedbackUntil int64
	bossID        string
	score         timelineResult
	combo         int
	waitFrom      int64
	result        *timelineResult
}

func (r *nativeReminderRuntime) syncTimeline() {
	c := r.settings.Timeline
	if !c.Enabled || len(c.Plan) == 0 {
		r.timeline = nil
		return
	}
	// Target, opacity, DPI and position updates must not restart a combo.
	if r.timeline != nil && slices.Equal(c.Plan, r.timeline.plan) {
		return
	}
	t := &timelineRun{plan: slices.Clone(c.Plan), timers: make(map[uint16]*timelineTimer)}
	for i, s := range c.Plan {
		t.timers[s.ID] = &timelineTimer{skill: s}
		if s.Type == "buff" || s.Reserve {
			continue
		}
		t.attacks++
		if i == 0 || !c.Plan[i-1].Link {
			t.queue = append(t.queue, &timelineGroup{priority: 3, round: 1})
		}
		g := t.queue[len(t.queue)-1]
		t.timers[s.ID].group, t.timers[s.ID].step = g, len(g.steps)
		g.steps = append(g.steps, s)
		g.priority = min(g.priority, s.Priority)
	}
	r.timeline = t
	r.timelineConditions()
	r.timelineEnergy()
}

func timelineMs(seconds float64) int64 { return int64(math.Round(seconds * 1000)) }

// A held skill stays out of subsequent passes until it is actually cast.
func (t *timelineRun) next(g *timelineGroup, start int) int {
	for start < len(g.steps) && t.timers[g.steps[start].ID].idleSince != 0 {
		start++
	}
	return start
}

func (t *timelineRun) order(now int64) []*timelineGroup {
	groups := make([]*timelineGroup, 0, len(t.queue))
	for _, g := range t.queue {
		first := t.next(g, g.index)
		if first == len(g.steps) {
			continue
		}
		g.due, g.charging = 0, false
		for i := first; i < len(g.steps); i = t.next(g, i+1) {
			tm := t.timers[g.steps[i].ID]
			g.due = max(g.due, tm.ready)
			g.charging = g.charging || (tm.energy != nil && *tm.energy < 100)
		}
		groups = append(groups, g)
	}
	sort.SliceStable(groups, func(i, j int) bool {
		a, b := groups[i], groups[j]
		if a.charging != b.charging {
			return b.charging
		}
		if a.due > now || b.due > now {
			return a.due < b.due
		}
		if (a.index > 0) != (b.index > 0) {
			return a.index > 0
		}
		if a.spent != b.spent {
			return b.spent
		}
		return a.priority < b.priority
	})
	return groups
}

func (t *timelineRun) advance(g *timelineGroup, played int) {
	i := slices.Index(t.queue, g)
	t.queue = append(t.queue[:i], t.queue[i+1:]...)
	g.index = t.next(g, played+1)
	if g.index == len(g.steps) {
		g.index = 0
		g.round++
	}
	if g.round <= g.steps[0].Repeat {
		t.queue = append([]*timelineGroup{g}, t.queue...)
		return
	}
	g.round = 1
	g.spent = true
	for _, s := range g.steps {
		if s.CD > 0 {
			g.spent = false
		}
	}
	t.queue = append(t.queue, g)
	if !g.spent || !slices.ContainsFunc(t.queue, func(group *timelineGroup) bool { return !group.spent }) {
		for _, group := range t.queue {
			group.spent = false
		}
	}
}

// Resolve the cast against the whole rotation, including steps beyond the
// display limit. Only a later cast can start the idle clock, never a frame tick.
func (t *timelineRun) play(timer *timelineTimer, at int64) bool {
	g, played := timer.group, timer.step
	if timer.idleSince != 0 {
		// Catching up must not skip the current combo or rewind an earlier pass.
		timer.idleSince = 0
		if t.next(g, g.index) == played {
			t.advance(g, played)
		}
		return true
	}
	// Already consumed in this pass.
	if played < g.index {
		return false
	}
	for _, prior := range t.order(at) {
		end := len(prior.steps)
		if prior == g {
			end = played
		}
		for _, s := range prior.steps[prior.index:end] {
			tm := t.timers[s.ID]
			if tm.ready <= at && tm.idleSince == 0 && (tm.energy == nil || *tm.energy >= 100) {
				tm.idleSince = at
			}
		}
		if prior == g {
			break
		}
	}
	t.advance(g, played)
	return true
}

func (r *nativeReminderRuntime) timelineCast(id uint16, at int64, fallback bool) {
	t := r.timeline
	if t == nil || at <= 0 {
		return
	}
	timer := t.timers[id]
	if timer == nil {
		return
	}
	// Damage is weaker evidence. Once this skill emits confirmations, delayed
	// hits cannot play the next step, even for zero-CD or reset skills.
	if fallback && (timer.confirmed || timer.ready > at || (timer.used > 0 && at <= timer.used+1500)) {
		return
	}
	if !fallback {
		timer.confirmed = true
	}
	guard := int64(120)
	if id >= 58000 && id <= 58018 {
		guard = 1500
	}
	if timer.used > 0 && at <= timer.used+guard {
		return
	}
	played := timer.skill
	// Use the pre-cast deadlines when deciding which ready steps were passed.
	match := timer.group != nil && t.play(timer, at)
	// A confirmed recast can precede an estimated deadline.
	timer.used = at
	timer.ready = at + timelineMs(played.CD)
	timer.casts++
	if played.Reserve {
		return
	}
	if played.Type == "buff" {
		if played.CCID == 0 {
			timer.expires = at + timelineMs(played.Duration)
		}
		return
	}
	if match {
		t.feedback = "hit"
	} else {
		t.feedback = "wrong"
	}
	t.feedbackUntil = at + 1450
	if t.bossID != "" && r.timelineScoring(at) {
		t.score.Total++
		if match {
			t.score.Hits++
			t.combo++
			t.score.Peak = max(t.score.Peak, t.combo)
		} else {
			t.combo = 0
		}
		t.waitFrom = at
	}
}

func (r *nativeReminderRuntime) timelineAdjustment(v *event.EventSkillCooldown) {
	t := r.timeline
	if t == nil || (v.Id != "" && v.Id != r.localID) {
		return
	}
	tm := t.timers[v.SkillId]
	at := nativeEventAtMs(v.At, v.AtMs)
	if tm == nil || tm.skill.Type != "variable" || at < tm.used || tm.ready <= at {
		return
	}
	if v.Reset {
		tm.ready = at
	} else {
		tm.ready = max(at, tm.ready-int64(v.ReduceMs))
	}
}

func (r *nativeReminderRuntime) timelineScoring(at int64) bool {
	t := r.timeline
	boss := r.entities[t.bossID]
	if !r.settings.Timeline.ShowResult || boss == nil || !boss.Active || boss.Defeated {
		return false
	}
	for _, m := range r.bossMechanics {
		if m.BossID == t.bossID && !m.Passive && m.EndsAtMs > at {
			return false
		}
	}
	return true
}

func (r *nativeReminderRuntime) timelineEncounter(id string) {
	t := r.timeline
	e := r.entities[id]
	if e == nil || !e.Known || !e.Active || e.Defeated || nativeReminderPCRace(e.RaceID) || e.OwnerID != "" && e.OwnerID != "0" {
		return
	}
	if e.MaximumHealth < nativeBossMinimumHealth && (e.MaximumHealth > 0 || e.TotalDamage < nativeBossMinimumHealth) && !slices.Contains(r.settings.Debuff.ForcedBossRaceIDs, e.RaceID) {
		return
	}
	if id == t.bossID {
		return
	}
	if prev := r.entities[t.bossID]; prev != nil && prev.Active && !prev.Defeated && id != r.preferredBossID {
		return
	}
	if t.bossID != "" {
		t.clearHeld()
	}
	t.bossID = id
	t.score = timelineResult{}
	t.combo, t.waitFrom = 0, 0
	t.result = nil
}

func (t *timelineRun) clearHeld() {
	for _, tm := range t.timers {
		tm.idleSince = 0
	}
}

func (r *nativeReminderRuntime) finishTimeline(id string, at int64) {
	t := r.timeline
	if t.bossID == "" || t.bossID != id {
		return
	}
	if t.score.Total > 0 && r.settings.Timeline.ShowResult {
		result := t.score
		result.EndsAtMs = at + 3200
		t.result = &result
	}
	t.clearHeld()
	t.bossID = ""
	t.combo, t.waitFrom = 0, 0
	t.score = timelineResult{}
	t.feedback = ""
}

func (r *nativeReminderRuntime) observeTimeline(ev event.IEvent) {
	t := r.timeline
	if t == nil {
		return
	}
	switch v := ev.(type) {
	case *event.EventSkillAction:
		if !v.IsLocal || v.MechanicSignal != "" {
			return
		}
		if v.SourceId != "" && v.SourceId != r.localID && !nativeMarionetteCooldownSkill(v.SkillId) {
			return
		}
		if r.selectedTargetID != "" {
			r.timelineEncounter(r.selectedTargetID)
		}
		r.timelineCast(v.SkillId, nativeEventAtMs(v.At, v.AtMs), v.IsFallback)
	case *event.EventDamage:
		if r.localID == "" || v.Id != r.localID || v.Damage <= 0 || v.FromHealthDelta || v.IsDelayed {
			return
		}
		r.timelineEncounter(v.TargetId)
		r.timelineCast(v.SkillId, nativeEventAtMs(v.At, v.AtMs), true)
	case *event.EventSkillEnergy:
		if v.Id == r.localID && v.SkillId == darkEnergySkillID {
			r.timelineEnergy()
		}
	case *event.EventSkillCooldown:
		r.timelineAdjustment(v)
	case *event.EventFinish:
		r.finishTimeline(v.Id, nativeEventAtMs(v.At, 0))
	case *event.EventStatUpdate:
		if e := r.entities[v.Id]; e != nil && e.Defeated && e.HealthKnown {
			r.finishTimeline(v.Id, nativeEventAtMs(v.At, v.AtMs))
		}
	case *event.EventEntityDisappear:
		if t.bossID != "" && v.Id == t.bossID {
			t.clearHeld()
			t.bossID = ""
		}
	case *event.EventCharacterConditionEnable:
		if v.Id == r.localID {
			r.timelineConditions()
		}
	case *event.EventCharacterConditionDisable:
		if v.Id == r.localID {
			r.timelineConditions()
		}
	}
}

// A fixed timer can finish before the gauge fills. Use the existing local
// dark-energy feed, independently of the ordinary cooldown overlay switch.
func (r *nativeReminderRuntime) timelineEnergy() {
	timer := r.timeline.timers[darkEnergySkillID]
	if timer == nil {
		return
	}
	percent := -1
	if r.darkEnergy.Active {
		percent = int(r.darkEnergy.Percent)
	}
	timer.energy = &percent
}

func (r *nativeReminderRuntime) timelineConditions() {
	player := r.entities[r.localID]
	if player == nil || r.timeline == nil {
		return
	}
	for _, s := range r.timeline.plan {
		if s.Type != "buff" || s.CCID == 0 {
			continue
		}
		c, active := player.Conditions[s.CCID]
		expiry := nativeBuffExpiresAtMs(c, nativeBuffRule{}, 0)
		timer := r.timeline.timers[s.ID]
		timer.expires = expiry
		timer.untimed = active && expiry <= 0
	}
}

func (r *nativeReminderRuntime) timelineFrame(now int64) *timelineFrame {
	t, c := r.timeline, r.settings.Timeline
	if t == nil || !c.Enabled {
		return nil
	}
	groups := t.order(now)
	if len(groups) == 0 || groups[0].charging || groups[0].due > now || !r.timelineScoring(now) || t.score.Total == 0 {
		t.waitFrom = 0
	} else if t.waitFrom == 0 {
		t.waitFrom = now
	} else if t.waitFrom > 0 && now-t.waitFrom >= 4000 {
		// Only one gap per pause. Keep waiting for the same skill.
		t.combo, t.waitFrom = 0, -1
		t.score.Total++
		t.feedback, t.feedbackUntil = "gap", now+1450
	}
	frame := &timelineFrame{X: c.X, Y: c.Y, Direction: c.Direction, Count: min(c.Count, t.attacks), Labels: c.Labels, Beat: c.Beat,
		Locked: len(groups) > 0 && groups[0].index > 0, Slots: make([]timelineSlot, 0, min(t.attacks, c.Count))}
	for _, s := range t.plan {
		timer := t.timers[s.ID]
		if s.Type == "buff" {
			b := timelineBuff{ID: s.ID, Name: s.Name, Untimed: timer.untimed, Key: s.Key, Lead: s.Lead, EndsAtMs: timer.expires, ReadyAtMs: timer.ready}
			frame.Buffs = append(frame.Buffs, b)
			if b.EndsAtMs > now && (c.Coverage == "auto" || c.Coverage == strconv.Itoa(int(s.ID))) && (frame.Buff == nil || b.EndsAtMs < frame.Buff.EndsAtMs) {
				frame.Buff = &b
			}
		} else if s.Reserve {
			frame.Reserves = append(frame.Reserves, timelineReserveCard{ID: s.ID, Name: s.Name, Key: s.Key, ReadyAtMs: timer.ready})
		} else if timer.idleSince > 0 {
			frame.Held = append(frame.Held, timelineHeld{ID: s.ID, Name: s.Name, Key: s.Key, SinceMs: timer.idleSince})
		}
	}
	if drag := currentNativeReminderDrag(); drag.Kind == "timeline" && (drag.Dragging || drag.pending) {
		frame.X, frame.Y = drag.X, drag.Y
	}
	if t.result != nil && t.result.EndsAtMs > now && c.ShowResult {
		frame.Result = t.result
	}
	if t.feedbackUntil > now {
		frame.Feedback, frame.FeedbackUntil = t.feedback, t.feedbackUntil
	}
	for _, g := range groups {
		var cycle float64
		remaining := 0
		for _, s := range g.steps {
			if t.timers[s.ID].idleSince == 0 {
				remaining++
				cycle = max(cycle, s.CD)
			}
		}
		cycle = max(cycle, float64(remaining)*c.Beat)
		for i := t.next(g, g.index); i < len(g.steps); i = t.next(g, i+1) {
			s := g.steps[i]
			if len(frame.Slots) >= c.Count {
				return frame
			}
			s.Repeat = g.steps[0].Repeat
			frame.Slots = append(frame.Slots, timelineSlot{timelineSkill: s, Group: g.steps[0].ID, Pass: g.round,
				Energy: t.timers[s.ID].energy, ReadyAtMs: t.timers[s.ID].ready, GroupReadyMs: g.due, Cycle: cycle, Casts: t.timers[s.ID].casts})
		}
	}
	return frame
}
