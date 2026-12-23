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
	timelinePresentation
	Reserve     bool    `json:"reserve,omitempty"`
	ID          uint16  `json:"id"`
	Name        string  `json:"name"`
	Key         string  `json:"key"`
	Type        string  `json:"type"`
	CD          float64 `json:"cd"`
	Duration    float64 `json:"duration"`
	Lead        float64 `json:"lead"`
	CCID        uint32  `json:"ccId,omitempty"`
	Priority    int     `json:"priority"`
	Link        bool    `json:"link"`
	Repeat      int     `json:"repeat"`
	GroupRepeat int     `json:"groupRepeat"`
}

type timelineSettings struct {
	Audio       *timelineAudioSettings `json:"audio,omitempty"`
	Enabled     bool                   `json:"enabled"`
	X           int                    `json:"x"`
	Y           int                    `json:"y"`
	Count       int                    `json:"count"`
	Labels      bool                   `json:"labels"`
	QueueLabels bool                   `json:"queueLabels,omitempty"`
	Direction   string                 `json:"direction"`
	Coverage    string                 `json:"coverage"`
	Beat        float64                `json:"beat"`
	ShowResult  bool                   `json:"showResult"`
	Plan        []timelineSkill        `json:"plan"`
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
	c.Audio = normalizeTimelineAudio(c.Audio)
	if len(c.Plan) == 0 || len(c.Plan) > 36 {
		c.Enabled = false
		c.Plan = nil
		return
	}
	ids, keys := map[uint16]int{}, map[string]bool{}
	coverageOK := c.Coverage == "off"
	for i := range c.Plan {
		s := &c.Plan[i]
		if first, repeated := ids[s.ID]; repeated {
			base := c.Plan[first]
			if s.Reserve || base.Reserve || s.Type == "buff" || base.Type == "buff" {
				c.Enabled, c.Plan = false, nil
				return
			}
			// Positions share one skill definition. Only links and counts vary.
			base.Link, base.Repeat, base.GroupRepeat = s.Link, max(1, min(99, s.Repeat)), s.GroupRepeat
			*s = base
			continue
		}
		s.Key = strings.ToUpper(strings.TrimSpace(s.Key))
		s.Name = strings.TrimSpace(s.Name)
		invalidKey := s.Key != "" && (keys[s.Key] || len(s.Key) != 1 || !strings.Contains("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", s.Key))
		if s.ID == 0 || invalidKey || s.Name == "" || utf8.RuneCountInString(s.Name) > 12 {
			c.Enabled = false
			c.Plan = nil
			return
		}
		ids[s.ID] = i
		if s.Key != "" {
			keys[s.Key] = true
		}
		if s.Type != "variable" && s.Type != "buff" {
			s.Type = "fixed"
		}
		s.CD = max(0, min(86400, s.CD))
		s.normalizePresentation()
		if s.Type != "buff" {
			switch s.ID {
			case holyEnergySkillID:
				s.CD, s.ReadyLead, s.Type = 0, 0, "fixed"
			case darkEnergySkillID:
				if s.CD <= 0 {
					s.CD = 36
				}
				s.ReadyLead = 0
			}
		}
		s.Duration = max(.1, min(86400, s.Duration))
		leadMax := s.Duration - .1
		if s.Type == "buff" && s.CCID != 0 {
			leadMax = 86400
		}
		s.Lead = max(0, min(leadMax, s.Lead))
		s.Priority = max(1, min(36, s.Priority))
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
	for i := range c.Plan {
		s := &c.Plan[i]
		head := s.Link && (i == 0 || !c.Plan[i-1].Link)
		// v1.7.0 stored whole-chain rounds in the first skill's repeat field.
		if s.GroupRepeat == 0 && head {
			s.GroupRepeat, s.Repeat = s.Repeat, 1
		}
		if !head {
			s.GroupRepeat = 1
		}
		s.GroupRepeat = max(1, min(99, s.GroupRepeat))
	}
	if !coverageOK {
		c.Coverage = "auto"
	}
}

type timelineSlot struct {
	Position uint16 `json:"position,omitempty"`
	Energy   *int   `json:"energy,omitempty"`
	timelineSkill
	ReadyAtMs    int64   `json:"readyAtMs"`
	GroupReadyMs int64   `json:"groupReadyMs"`
	Group        uint16  `json:"group"`
	Pass         int     `json:"pass"`
	Round        int     `json:"round,omitempty"`
	Cycle        float64 `json:"cycle"`
	Casts        int     `json:"casts"`
}
type timelineBuff struct {
	BuffStyle   string  `json:"buffStyle,omitempty"`
	BuffColor   string  `json:"buffColor,omitempty"`
	RenewedAtMs int64   `json:"renewedAtMs,omitempty"`
	Untimed     bool    `json:"untimed,omitempty"`
	Key         string  `json:"key"`
	ReadyAtMs   int64   `json:"readyAtMs"`
	ID          uint16  `json:"id"`
	Name        string  `json:"name"`
	Lead        float64 `json:"lead"`
	EndsAtMs    int64   `json:"endsAtMs"`
}
type timelineReserveCard struct {
	Energy    *int   `json:"energy,omitempty"`
	ID        uint16 `json:"id"`
	Name      string `json:"name"`
	Key       string `json:"key"`
	ReadyAtMs int64  `json:"readyAtMs"`
}
type timelineHeld struct {
	Position uint16 `json:"position,omitempty"`
	ID       uint16 `json:"id"`
	Name     string `json:"name"`
	Key      string `json:"key"`
	SinceMs  int64  `json:"sinceMs"`
}
type timelineResult struct {
	Hits     int   `json:"hits"`
	Total    int   `json:"total"`
	Peak     int   `json:"peak"`
	EndsAtMs int64 `json:"endsAtMs"`
}
type timelineFrame struct {
	LastPosition       uint16                `json:"lastPosition,omitempty"`
	LastEffect         string                `json:"lastEffect,omitempty"`
	LastID             uint16                `json:"lastId,omitempty"`
	LastAtMs           int64                 `json:"lastAtMs,omitempty"`
	Direction          string                `json:"direction"`
	Reserves           []timelineReserveCard `json:"reserves,omitempty"`
	Buffs              []timelineBuff        `json:"buffs,omitempty"`
	Held               []timelineHeld        `json:"held,omitempty"`
	X                  int                   `json:"x"`
	Y                  int                   `json:"y"`
	Count              int                   `json:"count"`
	Labels             bool                  `json:"labels"`
	QueueLabels        bool                  `json:"queueLabels,omitempty"`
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

// Mirror timelineFan in the overlay. The current icon's center is always
// (X+36, Y+42) in logical pixels, including when the prefix or tail changes.
func (f *timelineFrame) layout() (width, height, dx, dy int) {
	held, reserves, tail := len(f.Held), len(f.Reserves), max(0, len(f.Slots)-1)
	fan, prefix := 0, 0
	if reserves > 0 {
		fan = 54 + (reserves-1)*22
	}
	if len(f.Slots)+held+reserves > 0 {
		if f.Direction == "up" || f.Direction == "down" {
			if held > 0 {
				prefix += 64
			}
			if reserves > 0 {
				prefix += 78
			}
			width, height = max(76, fan, 66+(held-1)*25), 86+prefix+tail*46
			if f.Labels {
				width = max(width, 160)
			}
			dy = -prefix
			if f.Direction == "up" {
				dy = -tail * 46
			}
		} else {
			prefix = fan
			if held > 0 {
				prefix += 48
			}
			after := tail * 42
			if tail > 0 {
				after += 6
			}
			width, height = 72+prefix+after, 86+max(0, held-1)*29
			dx = -prefix
			if f.Direction == "left" {
				dx = -after
			}
		}
	}
	if len(f.Buffs) > 0 {
		buffHeight, buffWidth := 22, 160
		for _, b := range f.Buffs {
			if b.BuffStyle != "" && b.BuffStyle != "plain" {
				buffHeight, buffWidth = 38, 214
				break
			}
		}
		width = max(width, buffWidth)
		if height > 0 {
			dy -= buffHeight
		}
		height += buffHeight
	}
	return
}

func (f *timelineFrame) dimensions() (int, int) {
	w, h, _, _ := f.layout()
	return w, h
}

func (f *timelineFrame) offset() (int, int) {
	_, _, x, y := f.layout()
	return x, y
}

type timelineGroup struct {
	charging               bool
	steps                  []*timelinePosition
	reusesSkill            bool
	index, round, priority int
	spent                  bool
	due                    int64
}
type timelineTimer struct {
	readyNotified, warned, renewalPending bool
	renewedAt                             int64
	untimed                               bool
	energy                                *int
	chargedAt                             int64
	skill                                 timelineSkill
	positions                             []*timelinePosition
	ready, expires, used                  int64
	casts                                 int
	confirmed                             bool
}

// The game reports a skill ID, not the position in a rotation. Each position
// owns its repeat/hold state but refers to the same real cooldown and energy.
type timelinePosition struct {
	timelineSkill
	*timelineTimer
	row        uint16
	group      *timelineGroup
	step, done int
	idleSince  int64
}
type timelineRun struct {
	positions     []*timelinePosition
	lastPosition  uint16
	resumeAt      int64
	resumeID      uint16
	lastEffect    string
	castPending   bool
	lastID        uint16
	lastAtMs      int64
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
	if r.timeline != nil && slices.EqualFunc(c.Plan, r.timeline.plan, sameTimelineStep) {
		// Editing presentation must preserve cooldowns, held steps and combo progress.
		for i, s := range c.Plan {
			r.timeline.plan[i] = s
			p := r.timeline.positions[i]
			p.timelineSkill = s
			if p.positions[0] == p {
				p.skill = s
			}
		}
		return
	}
	t := &timelineRun{plan: slices.Clone(c.Plan), timers: make(map[uint16]*timelineTimer)}
	for i, s := range c.Plan {
		tm := t.timers[s.ID]
		if tm == nil {
			tm = &timelineTimer{skill: s}
			t.timers[s.ID] = tm
		}
		p := &timelinePosition{timelineSkill: s, timelineTimer: tm, row: uint16(i + 1)}
		t.positions = append(t.positions, p)
		tm.positions = append(tm.positions, p)
		if s.Type == "buff" || s.Reserve {
			continue
		}
		t.attacks++
		if i == 0 || !c.Plan[i-1].Link {
			t.queue = append(t.queue, &timelineGroup{round: 1})
		}
		g := t.queue[len(t.queue)-1]
		p.group, p.step = g, len(g.steps)
		g.steps = append(g.steps, p)
		if len(tm.positions) > 1 {
			g.reusesSkill = true
			tm.positions[0].group.reusesSkill = true
		}
	}
	previous := r.timeline
	r.timeline = t
	r.timelineConditions(false)
	r.initTimelineEnergy(previous)
}

func timelineMs(seconds float64) int64 { return int64(math.Round(seconds * 1000)) }

func (tm *timelineTimer) available(now int64) bool {
	return tm.ready <= now && !tm.waitingForCharge()
}

// Skip held steps while the rotation still has a playable continuation.
func (t *timelineRun) next(g *timelineGroup, start int) int {
	for start < len(g.steps) && g.steps[start].idleSince != 0 {
		start++
	}
	return start
}

// Allow the next cast of a short repeating skill before calling a new hold
// back. An already parked skill can return as soon as a continuation ends.
const timelineHoldPauseMs int64 = 1200

// If every group would wait, put one playable hold back in the rotation.
// Only consider the skipped prefix of each pending group. A later step must
// not jump its opener, and catching up must not rewind a chain in progress.
func (t *timelineRun) resumeHeld(now int64) {
	if t.resumeAt > now {
		return
	}
	t.resumeAt, t.resumeID = 0, 0
	var best *timelinePosition
	for _, g := range t.queue {
		for _, tm := range g.steps[g.index:] {
			if tm.idleSince == 0 {
				if tm.available(now) {
					return
				}
				break
			}
			if tm.available(now) && (best == nil || tm.Priority < best.Priority) {
				best = tm
			}
		}
	}
	if best != nil {
		if best.idleSince == now {
			t.resumeAt, t.resumeID = now+timelineHoldPauseMs, best.ID
			return
		}
		best.idleSince = 0
	}
}

func (t *timelineRun) checkHeld(now int64) {
	if t.resumeAt != 0 && now >= t.resumeAt {
		t.resumeHeld(now)
	}
}

func (t *timelineRun) beforeMainCast(id uint16, at int64) {
	t.checkHeld(at)
	if t.resumeID == id {
		// The player used the pending hold. Other holds keep their age.
		t.resumeAt, t.resumeID = 0, 0
	} else if t.resumeAt != 0 {
		// Keep the same hold visible while the player keeps casting.
		t.resumeAt = at + timelineHoldPauseMs
	}
}

func (t *timelineRun) order(now int64, cast *timelineTimer) []*timelineGroup {
	groups := make([]*timelineGroup, 0, len(t.queue))
	for _, g := range t.queue {
		first := t.next(g, g.index)
		if first == len(g.steps) {
			continue
		}
		tm := g.steps[first]
		g.due, g.priority = tm.ready, tm.Priority
		g.charging = tm.waitingForCharge()
		// The charge spend can arrive before the cast. A successful cast
		// proves this skill was available for pre-cast ordering only.
		if tm.timelineTimer == cast && tm.energy != nil {
			g.charging = false
			g.due = min(g.due, now)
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
		if t.inProgress(a) != t.inProgress(b) {
			return t.inProgress(a)
		}
		if a.spent != b.spent {
			return b.spent
		}
		return a.priority < b.priority
	})
	return groups
}

func (t *timelineRun) inProgress(g *timelineGroup) bool {
	return g.index > 0 || g.steps[0].done > 0
}

func (t *timelineRun) advance(g *timelineGroup, played int) {
	tm := g.steps[played]
	tm.done++
	if tm.done < tm.Repeat {
		g.index = played
		return
	}
	tm.done = 0
	i := slices.Index(t.queue, g)
	t.queue = append(t.queue[:i], t.queue[i+1:]...)
	g.index = t.next(g, played+1)
	if g.index == len(g.steps) {
		g.index = 0
		g.round++
	}
	if g.round <= max(1, g.steps[0].GroupRepeat) {
		t.queue = append([]*timelineGroup{g}, t.queue...)
		return
	}
	g.round = 1
	g.spent = true
	for _, s := range g.steps {
		if s.CD > 0 || s.energy != nil {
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

func (tm *timelineTimer) hasHold() bool {
	for _, p := range tm.positions {
		if p.idleSince != 0 {
			return true
		}
	}
	return false
}

// Match a cast to one position only. Prefer the expected step, then a
// catch-up, then the first upcoming match before considering a restart.
func (t *timelineRun) positionFor(tm *timelineTimer, at int64) *timelinePosition {
	if len(tm.positions) == 1 {
		return tm.positions[0]
	}
	groups := t.order(at, tm)
	for _, g := range groups {
		p := g.steps[t.next(g, g.index)]
		if p.timelineTimer == tm {
			return p
		}
	}
	for _, p := range tm.positions {
		if p.idleSince != 0 {
			return p
		}
	}
	for _, g := range groups {
		for _, p := range g.steps[g.index:] {
			if p.timelineTimer == tm {
				return p
			}
		}
	}
	return tm.positions[0]
}

// Resolve the cast against the whole rotation, including steps beyond the
// display limit. Only a later cast can start the idle clock, never a frame tick.
func (t *timelineRun) play(timer *timelinePosition, at int64) {
	g, played := timer.group, timer.step
	if timer.idleSince != 0 {
		// Catching up never rewinds another step already in progress.
		timer.idleSince = 0
		if t.next(g, g.index) == played {
			t.advance(g, played)
		} else {
			timer.done = 0
		}
		return
	}
	restart := played < g.index
	// Extra taps of a single zero-CD opener do not restart its follow-up.
	// A new counted series or a rearmed opener does. Park the ready tail
	// before advancing the new series so its first cast is not lost.
	if restart && timer.Repeat == 1 && timer.CD == 0 && timer.energy == nil {
		return
	}
	for _, prior := range t.order(at, timer.timelineTimer) {
		end := len(prior.steps)
		if prior == g && !restart {
			end = played
		}
		for _, tm := range prior.steps[prior.index:end] {
			if tm.ID != timer.ID && tm.idleSince == 0 && tm.available(at) && !tm.hasHold() {
				tm.idleSince = at
			}
		}
		if prior == g {
			break
		}
	}
	t.advance(g, played)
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
	r.expireTimelineEnergy(at)
	played := timer.skill
	// Use the pre-cast deadlines when deciding which ready steps were passed.
	if played.Type != "buff" {
		r.timelineGap(at)
		if !played.Reserve {
			t.beforeMainCast(id, at)
		}
		position := t.positionFor(timer, at)
		t.lastPosition = position.row
		t.lastEffect = t.castEffect(position)
		t.castPending = true
		t.lastID, t.lastAtMs = id, at
		if position.group != nil {
			t.play(position, at)
			for _, other := range timer.positions {
				if other != position && other.idleSince != 0 {
					other.idleSince, other.done = 0, 0
				}
			}
		}
	}
	// A confirmed recast can precede an estimated deadline.
	timer.used = at
	if id == darkEnergySkillID && played.Type != "buff" {
		r.timelineIgnitionAt = at
	}
	timer.ready = at + timelineMs(played.CD)
	timer.readyNotified = played.CD <= 0 && timer.energy == nil
	if timer.energy != nil && *timer.energy == 100 {
		// Do not keep using the full sample that paid for this cast.
		empty := 0
		timer.energy = &empty
	}
	timer.casts++
	if played.Reserve {
		if t.waitFrom > 0 && r.timelineScoring(at) {
			t.waitFrom = at
		}
		return
	}
	if played.Type == "buff" {
		if played.CCID == 0 {
			timer.expires = at + timelineMs(played.Duration)
			timer.warned, timer.renewalPending = false, true
		}
		return
	}
	// Decide after setting the new deadline, even when no frame is drawn
	// between this cast and the next one.
	t.resumeHeld(at)
	// The rotation is advisory. A real cast still counts if a step was
	// skipped, repeated, or played early, even beyond the displayed slots.
	t.feedback, t.feedbackUntil = "hit", at+1450
	if t.bossID != "" && r.timelineScoring(at) {
		t.score.Total++
		t.score.Hits++
		t.combo++
		t.score.Peak = max(t.score.Peak, t.combo)
		t.waitFrom = at
	}
}

const timelineGapMs int64 = 4000

// Check both on frames and immediately before a cast. A single continuous
// pause costs one miss. Only a main attack starts the next scoring interval.
func (r *nativeReminderRuntime) timelineGap(now int64) {
	t := r.timeline
	if t.score.Hits == 0 || t.waitFrom < 0 {
		return
	}
	if !r.timelineScoring(now) {
		t.waitFrom = 0
		return
	}
	first := int64(math.MaxInt64)
	for _, tm := range t.timers {
		if tm.positions[0].group != nil && !tm.waitingForCharge() {
			first = min(first, max(tm.ready, tm.chargedAt))
		}
	}
	if first == math.MaxInt64 {
		t.waitFrom = 0
		return
	}
	if t.waitFrom == 0 {
		t.waitFrom = now
	}
	// Calculate from the latest of the cast and first availability, even
	// when an entire cooldown passed between two overlay frames.
	if now-max(t.waitFrom, first) >= timelineGapMs {
		t.combo, t.waitFrom = 0, -1
		t.score.Total++
		t.feedback, t.feedbackUntil = "gap", now+1450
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
	t.resumeAt, t.resumeID = 0, 0
	for _, tm := range t.positions {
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
		if v.Id == r.localID && v.SkillId == darkEnergySkillID && t.timers[v.SkillId] != nil {
			// Gauge events have whole-second timestamps, unlike casts.
			r.timelineEnergy(v.SkillId, max(t.lastAtMs, nativeEventAtMs(v.At, 0)), false)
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
			r.timelineConditions(true)
			if v.CCId == 1179 {
				r.timelineEnergy(holyEnergySkillID, max(t.lastAtMs, nativeEventAtMs(v.At, 0)), v.Snapshot)
			}
		}
	case *event.EventCharacterConditionDisable:
		if v.Id == r.localID {
			r.timelineConditions(false)
			if v.CCId == 1179 {
				r.expireTimelineEnergy(max(t.lastAtMs, nativeEventAtMs(v.At, 0)))
			}
		}
	}
}

// Ignition starts off cooldown. Restore a recorded use even when the
// timeline was toggled while the regular skill reminder was disabled.
func (r *nativeReminderRuntime) initTimelineEnergy(previous *timelineRun) {
	for _, id := range []uint16{holyEnergySkillID, darkEnergySkillID} {
		tm := r.timeline.timers[id]
		if tm == nil || tm.skill.Type == "buff" {
			continue
		}
		if previous != nil && previous.timers[id] != nil && previous.timers[id].energy != nil {
			old := previous.timers[id]
			tm.energy, tm.used, tm.ready = old.energy, old.used, old.ready
			tm.chargedAt = old.chargedAt
			tm.readyNotified, tm.confirmed = old.readyNotified, old.confirmed
			if tm.used > 0 && tm.skill.CD != old.skill.CD {
				tm.ready = tm.used + timelineMs(tm.skill.CD)
			}
			continue
		}
		if id == darkEnergySkillID {
			if last := max(r.skillCooldowns[id].UsedAtMs, r.timelineIgnitionAt); last > 0 {
				tm.used = last
				tm.ready = tm.used + timelineMs(tm.skill.CD)
			}
		}
		r.timelineEnergy(id, 0, true)
	}
}

func (tm *timelineTimer) waitingForCharge() bool {
	return tm.energy != nil && *tm.energy < 100
}

func (r *nativeReminderRuntime) timelineEnergy(id uint16, now int64, snapshot bool) {
	t := r.timeline
	tm := t.timers[id]
	if tm == nil || tm.skill.Type == "buff" {
		return
	}
	value, observed, active := r.energyState(id, now)
	pct := -1
	if active && observed && value >= 0 && value <= 100 {
		pct = int(value)
	}
	if tm.energy != nil && *tm.energy == pct {
		return
	}
	tm.energy = &pct
	if pct < 100 {
		tm.readyNotified = false
		// A skill that lost its gauge is no longer a playable hold.
		for _, p := range tm.positions {
			p.idleSince = 0
		}
		if t.resumeID == id {
			t.resumeID, t.resumeAt = 0, 0
		}
	} else {
		// Charging can span many seconds between two overlay frames.
		tm.chargedAt = now
		if snapshot && tm.available(now) {
			tm.readyNotified = true
		}
	}
	if now > 0 {
		t.resumeHeld(now)
	}
}

// Condition 1179 can expire without a disable message. Do not poll a stale
// full gauge back into a spent skill between its cast and the next update.
func (r *nativeReminderRuntime) expireTimelineEnergy(now int64) {
	tm := r.timeline.timers[holyEnergySkillID]
	if tm != nil && tm.energy != nil && *tm.energy >= 0 && !r.localConditionActiveAt(1179, now) {
		r.timelineEnergy(holyEnergySkillID, now, false)
	}
}

func (r *nativeReminderRuntime) timelineConditions(live bool) {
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
		if !active {
			timer.warned, timer.renewalPending, timer.renewedAt = false, false, 0
		} else if (!timer.untimed && timer.expires == 0) || expiry > timer.expires+500 {
			timer.warned = false
			timer.renewalPending = live && !c.Snapshot
		}
		timer.expires = expiry
		timer.untimed = active && expiry <= 0
	}
}

func (r *nativeReminderRuntime) timelineFrame(now int64) *timelineFrame {
	t, c := r.timeline, r.settings.Timeline
	if t == nil || !c.Enabled {
		return nil
	}
	r.expireTimelineEnergy(now)
	r.timelineCues(now)
	t.checkHeld(now)
	groups := t.order(now, nil)
	r.timelineGap(now)
	frame := &timelineFrame{X: c.X, Y: c.Y, Direction: c.Direction, Count: min(c.Count, t.attacks), Labels: c.Labels, QueueLabels: c.Labels && c.QueueLabels, Beat: c.Beat,
		LastPosition: t.lastPosition, LastID: t.lastID, LastAtMs: t.lastAtMs, LastEffect: t.lastEffect,
		Locked: len(groups) > 0 && t.inProgress(groups[0]), Slots: make([]timelineSlot, 0, t.attacks)}
	for _, timer := range t.positions {
		s := timer.timelineSkill
		if s.Type == "buff" {
			b := timelineBuff{ID: s.ID, Name: s.Name, Untimed: timer.untimed, Key: s.Key, Lead: s.Lead, EndsAtMs: timer.expires, ReadyAtMs: timer.ready,
				BuffStyle: s.BuffStyle, BuffColor: s.BuffColor, RenewedAtMs: timer.renewedAt}
			frame.Buffs = append(frame.Buffs, b)
			if b.EndsAtMs > now && (c.Coverage == "auto" || c.Coverage == strconv.Itoa(int(s.ID))) && (frame.Buff == nil || b.EndsAtMs < frame.Buff.EndsAtMs) {
				frame.Buff = &b
			}
		} else if s.Reserve {
			frame.Reserves = append(frame.Reserves, timelineReserveCard{Energy: timer.energy, ID: s.ID, Name: s.Name, Key: s.Key, ReadyAtMs: timer.ready})
		} else if timer.idleSince > 0 {
			frame.Held = append(frame.Held, timelineHeld{Position: timer.row, ID: s.ID, Name: s.Name, Key: s.Key, SinceMs: timer.idleSince})
		}
	}
	sort.SliceStable(frame.Held, func(i, j int) bool {
		return t.timers[frame.Held[i].ID].skill.Priority < t.timers[frame.Held[j].ID].skill.Priority
	})
	if drag := currentNativeReminderDrag(); drag.Kind == "timeline" && (drag.Dragging || drag.pending) {
		frame.X, frame.Y = drag.X, drag.Y
	}
	if t.result != nil && t.result.EndsAtMs > now && c.ShowResult {
		frame.Result = t.result
	}
	if t.feedbackUntil > now {
		frame.Feedback, frame.FeedbackUntil = t.feedback, t.feedbackUntil
	}
	ordered := 1
	for _, g := range groups {
		var cycle float64
		remaining := 0
		for _, s := range g.steps {
			if s.idleSince == 0 {
				remaining += s.Repeat
				cycle = max(cycle, s.CD)
			}
		}
		cycle = max(cycle, float64(remaining)*c.Beat)
		// Keep a spent opener in the cooldown queue while its follow-up repeats.
		for j := range g.steps {
			i := (g.index + j) % len(g.steps)
			tm := g.steps[i]
			s := tm.timelineSkill
			if tm.idleSince != 0 || (i < g.index && tm.available(now)) {
				continue
			}
			// Show the shared cooldown at its next occurrence. Once all its
			// positions were spent, leave just the last card in the CD queue.
			if i < g.index && g.reusesSkill && slices.ContainsFunc(g.steps[i+1:], func(p *timelinePosition) bool { return p.ID == s.ID }) {
				continue
			}
			if g == groups[0] && g.reusesSkill && i >= g.index {
				// Keep the active sequence readable even if its second use
				// shares a deadline with a skill already cast this round.
				ordered = len(frame.Slots) + 1
			}
			s.GroupRepeat = g.steps[0].GroupRepeat
			frame.Slots = append(frame.Slots, timelineSlot{timelineSkill: s, Position: tm.row, Group: g.steps[0].row, Pass: tm.done + 1, Round: g.round,
				Energy: tm.energy, ReadyAtMs: tm.ready, GroupReadyMs: tm.ready, Cycle: cycle, Casts: tm.casts})
		}
	}
	// Preserve the recommendation and the order of ready steps. Select the
	// nearest remaining cooldowns across the full plan before clipping it.
	if len(frame.Slots) > ordered {
		tail := frame.Slots[ordered:]
		sort.SliceStable(tail, func(i, j int) bool {
			a, b := tail[i], tail[j]
			ac, bc := t.timers[a.ID].waitingForCharge(), t.timers[b.ID].waitingForCharge()
			if ac != bc {
				return bc
			}
			return max(now, a.ReadyAtMs) < max(now, b.ReadyAtMs)
		})
	}
	frame.Slots = frame.Slots[:min(c.Count, len(frame.Slots))]
	return frame
}
