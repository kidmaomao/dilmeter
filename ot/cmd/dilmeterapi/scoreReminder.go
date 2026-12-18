package main

import (
	"slices"
	"sort"
	"strconv"

	"gitlab.com/prilus/mabidilmeter/lib/event"
)

// Use the performance icon. Ordinary uses of this skill never trigger a card.
const scorePerformanceSkill uint16 = 10003

// Only this song has a measured lead time and renewal interval. Never
// synthesize another pulse from the wall clock.
const scoreLeadMs int64 = 10000
const scoreDurationMs int64 = 20000

func battleScore(name string) bool { return name == "战场的震慑" || name == "戰場的震懾" }

type nativeScoreDisplay struct {
	LeadEnabled bool `json:"leadEnabled"`
	LeadSound   bool `json:"leadSound"`
	Countdown   bool `json:"countdown"`
	nativeBurstDisplay
	AllPerformers  bool `json:"allPerformers"`
	DisplaySeconds int  `json:"displaySeconds"`
}

func (s *nativeScoreDisplay) normalize() {
	s.X = clampNativeReminderInt(s.X, -32000, 32000, 600)
	s.Y = clampNativeReminderInt(s.Y, -32000, 32000, 590)
	s.ScalePercent = clampNativeReminderInt(s.ScalePercent, 50, 200, 100)
	s.DisplaySeconds = clampNativeReminderInt(s.DisplaySeconds, 1, 30, 5)
}

type scoreReminder struct {
	actorID   string
	atMs      int64
	pulseMs   int64
	score     event.ScoreEffect
	announced bool
}

// A notice identifies the performer by name and the recipient by ID. Only
// match an unambiguous active player. A nearby cast is not evidence of a buff.
func (r *nativeReminderRuntime) scorePerformer(name string) string {
	var match string
	for id, player := range r.entities {
		if player == nil || player.Name != name || !r.partyPlayerActive(id) {
			continue
		}
		if match != "" {
			return ""
		}
		match = id
	}
	return match
}

func (r *nativeReminderRuntime) acceptsScorePerformer(id string, actors []string) bool {
	b := r.settings.Burst
	return b.Score.AllPerformers || (id != "" && slices.Contains(actors, id) &&
		((id == r.localID && b.IncludeSelf) || (id != r.localID && b.IncludeTeammates)))
}

func (r *nativeReminderRuntime) observeScoreReminder(v *event.EventMusicPerformance) {
	b := r.settings.Burst
	if !b.Enabled || !b.Score.Enabled || v.Snapshot || v.Id == "" {
		return
	}
	at := nativeEventAtMs(v.At, v.AtMs)
	if v.ScoreCue != "" {
		if v.ScoreCue == "stop" {
			delete(r.scoreCues, v.Id)
			return
		}
		if v.ScoreCue != "start" || !b.Score.LeadEnabled || !r.acceptsScorePerformer(v.Id, r.burstActors()) {
			return
		}
		if r.scoreCues == nil {
			r.scoreCues = make(map[string]*scoreReminder)
		}
		r.scoreCues[v.Id] = &scoreReminder{actorID: v.Id, atMs: at}
		return
	}
	if v.Id != r.localID {
		return
	}
	if v.ScoreEndForMs > 0 || v.ScoreRefreshForMs > 0 {
		for name, active := range r.scoreReminders {
			if active.atMs == v.ScoreEndForMs {
				delete(r.scoreReminders, name)
			} else if active.atMs == v.ScoreRefreshForMs && at > active.pulseMs {
				active.pulseMs = at
			}
		}
		return
	}
	if v.Score == nil || v.Score.Performer == "" || v.Score.MaxAttackPercent <= 0 {
		return
	}
	actor := v.AttackerId
	if actor == "" {
		actor = r.scorePerformer(v.Score.Performer)
	}
	delete(r.scoreCues, actor)
	if !b.Score.AllPerformers && !r.acceptsScorePerformer(actor, r.burstActors()) {
		return
	}
	if r.scoreReminders == nil {
		r.scoreReminders = make(map[string]*scoreReminder)
	}
	if last := r.scoreReminders[v.Score.Performer]; last != nil && (at < last.atMs || at-last.atMs < 1000 && last.score == *v.Score) {
		return
	}
	r.scoreReminders[v.Score.Performer] = &scoreReminder{actorID: actor, atMs: at, pulseMs: at, score: *v.Score}
}

func (r *nativeReminderRuntime) appendScoreReminders(items []nativeBossMechanicOverlayItem, actors []string, nowMs int64) []nativeBossMechanicOverlayItem {
	b := r.settings.Burst
	display := b.Score
	if !display.Enabled {
		r.scoreReminders, r.scoreCues = nil, nil
		return items
	}
	for _, group := range []struct {
		entries map[string]*scoreReminder
		lead    bool
	}{{r.scoreReminders, false}, {r.scoreCues, true}} {
		if len(group.entries) == 0 {
			continue
		}
		keys := make([]string, 0, len(group.entries))
		for key := range group.entries {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			notice := group.entries[key]
			if nowMs < notice.atMs {
				continue
			}
			// A received buff can outlive the performer leaving our view.
			if !r.acceptsScorePerformer(notice.actorID, actors) && (group.lead || r.partyPlayerActive(notice.actorID) || notice.actorID == "") {
				delete(group.entries, key)
				continue
			}
			item := nativeBossMechanicOverlayItem{
				ActorID: notice.actorID, SkillID: scorePerformanceSkill, TimingUnknown: true,
				StartedAtMs: notice.atMs, Generation: uint64(notice.atMs),
				X: display.X, Y: display.Y, ScalePercent: display.ScalePercent,
			}
			sound := display.SoundEnabled
			if group.lead {
				if !display.LeadEnabled {
					delete(group.entries, key)
					continue
				}
				item.Key, item.Phase = "burst:score-start:"+key, "cast"
				item.ActorName = r.burstActorName(key)
				item.SkillName, item.Name = "特殊樂譜", "演奏中"
				item.ScoreEstimateMs = notice.atMs + scoreLeadMs
				// Allow a short gap for the notice, never mark an unconfirmed buff active.
				item.EndsAtMs = item.ScoreEstimateMs + 2000
				sound = display.LeadSound
			} else {
				item.Key, item.Phase = "burst:score:"+key, "effect"
				item.ActorName, item.SkillName, item.TargetID = key, notice.score.Name, r.localID
				item.Name = "+" + strconv.FormatFloat(notice.score.MaxAttackPercent, 'f', -1, 64) + "%"
				item.EndsAtMs = notice.atMs + int64(display.DisplaySeconds)*1000
				if display.Countdown && battleScore(notice.score.Name) {
					item.ScoreEstimateMs = notice.pulseMs + scoreDurationMs
					item.EndsAtMs = item.ScoreEstimateMs
				}
			}
			if nowMs >= item.EndsAtMs {
				delete(group.entries, key)
				continue
			}
			item.HideCountdown = item.ScoreEstimateMs == 0
			description := item.Name
			if !group.lead {
				description = "最大攻擊力 " + item.Name
			}
			item.Label = item.ActorName + " · " + item.SkillName + " · " + description
			if !notice.announced {
				notice.announced = true
				if sound && b.Volume > 0 && r.playSound != nil {
					r.playSound(nativeReminderSoundRequest{Kind: "skill-ready", Volume: b.Volume})
				}
			}
			items = append(items, separateBurstPopup(items, item))
		}
	}
	return items
}
