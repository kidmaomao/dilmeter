package main

import (
	"math"
	"strings"
)

// Presentation is stored with the profile, but is not part of the rotation identity.
type timelineSoundChoice struct {
	SoundMode       string `json:"soundMode"`
	CustomSoundID   string `json:"customSoundId,omitempty"`
	CustomSoundName string `json:"customSoundName,omitempty"`
}

type timelinePresentation struct {
	CastSound  timelineSoundChoice `json:"castSound"`
	ReadySound timelineSoundChoice `json:"readySound"`
	WarnSound  timelineSoundChoice `json:"warnSound"`
	RenewSound timelineSoundChoice `json:"renewSound"`
	ReadyLead  float64             `json:"readyLead"`
	BuffStyle  string              `json:"buffStyle,omitempty"`
	BuffColor  string              `json:"buffColor,omitempty"`
}

type timelineAudioSettings struct {
	Enabled      bool    `json:"enabled"`
	Volume       int     `json:"volume"`
	QuietSeconds float64 `json:"quietSeconds"`
}

func normalizeTimelineAudio(src *timelineAudioSettings) *timelineAudioSettings {
	if src == nil {
		return &timelineAudioSettings{Enabled: true, Volume: 55, QuietSeconds: 3}
	}
	a := *src
	a.Volume = max(0, min(100, a.Volume))
	a.QuietSeconds = max(0, min(86400, a.QuietSeconds))
	return &a
}

func sameTimelineStep(a, b timelineSkill) bool {
	a.timelinePresentation, b.timelinePresentation = timelinePresentation{}, timelinePresentation{}
	return a == b
}

func timelineTone(kind string) bool {
	switch kind {
	case "glide", "tap", "finish", "ready", "recall", "bloom", "harp":
		return true
	}
	return false
}

func (c *timelineSoundChoice) normalize(fallback string) {
	if c.SoundMode == "" {
		c.SoundMode = fallback
	}
	if !timelineTone(c.SoundMode) && c.SoundMode != "auto" && c.SoundMode != "default" && c.SoundMode != "custom" {
		c.SoundMode = "none"
	}
	if !isValidCustomSoundID(c.CustomSoundID) {
		c.CustomSoundID, c.CustomSoundName = "", ""
	}
	if len(c.CustomSoundName) > 512 {
		c.CustomSoundName = ""
	}
}

func (s *timelineSkill) normalizePresentation() {
	s.CastSound.normalize("auto")
	s.ReadySound.normalize("none")
	s.WarnSound.normalize("auto")
	s.RenewSound.normalize("auto")
	s.ReadyLead = math.Round(max(0, min(60, s.ReadyLead))*10) / 10
	switch s.BuffStyle {
	case "song", "bow", "mage", "armor", "plain":
	default:
		s.BuffStyle = "plain"
		if s.ID == 59002 {
			s.BuffStyle = "song"
		}
	}
	if len(s.BuffColor) != 7 || s.BuffColor[0] != '#' || strings.Trim(strings.ToLower(s.BuffColor[1:]), "0123456789abcdef") != "" {
		s.BuffColor = ""
	}
}

func (t *timelineRun) castEffect(tm *timelinePosition) string {
	if g := tm.group; g != nil && tm.idleSince == 0 {
		repeating := tm.Repeat > 1 || g.steps[0].GroupRepeat > 1
		if (len(g.steps) > 1 || repeating) && tm.step == len(g.steps)-1 && tm.done+1 >= tm.Repeat && g.round >= g.steps[0].GroupRepeat {
			return "finish"
		}
	}
	if t.lastID == tm.skill.ID && !tm.skill.Reserve {
		return "tap"
	}
	return "glide"
}

// Consume every deadline once, including when muted. A later settings change
// must not replay old casts or discharge a backlog of completed cooldowns.
func (r *nativeReminderRuntime) timelineCues(now int64) {
	t, a := r.timeline, r.settings.Timeline.Audio
	var selected nativeReminderSoundRequest
	best := 0
	offer := func(s timelineSkill, choice timelineSoundChoice, autoTone string, priority int) {
		if a == nil || !a.Enabled || a.Volume <= 0 || priority <= best {
			return
		}
		tone := choice.SoundMode
		if tone == "auto" {
			if s.CD <= a.QuietSeconds {
				return
			}
			tone = autoTone
		}
		if !timelineTone(tone) && tone != "default" && !(tone == "custom" && choice.CustomSoundID != "") {
			return
		}
		best = priority
		selected = nativeReminderSoundRequest{Kind: "timeline-" + tone, Volume: a.Volume, SoundID: choice.CustomSoundID}
	}
	if t.castPending && now >= t.lastAtMs {
		t.castPending = false
		if now-t.lastAtMs <= 650 {
			s := t.timers[t.lastID].skill
			offer(s, s.CastSound, t.lastEffect, 1)
		}
	}
	for _, p := range t.positions {
		tm := p.timelineTimer
		if tm.positions[0] != p {
			continue
		}
		s := tm.skill
		if s.Type == "buff" {
			if tm.renewalPending {
				tm.renewalPending = false
				if tm.untimed || tm.expires > now {
					tm.renewedAt = now
					offer(s, s.RenewSound, "bloom", 3)
				}
			}
			if !tm.warned && tm.expires > 0 && !tm.untimed && now >= tm.expires-timelineMs(s.Lead) {
				tm.warned = true
				if tm.expires-now >= -500 {
					offer(s, s.WarnSound, "recall", 4)
				}
			}
			continue
		}
		if tm.energy != nil {
			// Ready cues follow the actual transition, never a predicted lead.
			if !tm.readyNotified && tm.available(now) {
				tm.readyNotified = true
				offer(s, s.ReadySound, "ready", 2)
			}
			continue
		}
		if tm.used == 0 || tm.readyNotified {
			continue
		}
		// A lead longer than the actual CD must never chime on the cast itself.
		lead := timelineMs(s.ReadyLead)
		if lead >= tm.ready-tm.used {
			lead = 0
		}
		if now < tm.ready-lead {
			continue
		}
		tm.readyNotified = true
		if now-tm.ready <= 800 {
			if a != nil && s.ReadySound.SoundMode == "auto" && tm.ready-tm.used <= timelineMs(a.QuietSeconds) {
				continue
			}
			offer(s, s.ReadySound, "ready", 2)
		}
	}
	if best > 0 && r.playSound != nil {
		r.playSound(selected)
	}
}
