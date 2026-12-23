package main

import (
	"strconv"
	"strings"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

const festivalFoodKey = "festival-food"

type festivalFoodSettings struct {
	AssumeEcho   bool `json:"assumeEcho,omitempty"` // Read old +10 minute presets.
	EchoSeconds  int  `json:"echoSeconds"`
	Manual       bool `json:"manual"`
	Enabled      bool `json:"enabled"`
	Minutes      int  `json:"minutes"`
	ScalePercent int  `json:"scalePercent"`
	X            int  `json:"x"`
	Y            int  `json:"y"`
}

func (s festivalFoodSettings) echoSeconds() int {
	if s.EchoSeconds == 0 && s.AssumeEcho {
		return 600
	}
	return max(0, min(600, s.EchoSeconds))
}
func (s *festivalFoodSettings) normalize() {
	s.EchoSeconds = s.echoSeconds()
	s.AssumeEcho = false
	if s.Minutes < 5 || s.Minutes > 1440 {
		s.Minutes = 30
	} else if s.Minutes != 20 && s.Minutes != 30 {
		s.Manual = true
	}
	if !s.Manual {
		s.Minutes = 30
	}
	s.ScalePercent = clampNativeReminderInt(s.ScalePercent, 50, 200, 100)
	s.X = clampNativeReminderInt(s.X, -32000, 32000, 600)
	s.Y = clampNativeReminderInt(s.Y, -32000, 32000, 260)
}

// A placement can feed someone else. Only the recipient's type 4 notice
// confirms a meal. Chat repeats it, and the tier on removal belongs to the
// previous meal. Do not infer a tier from the size of stat changes.
func (p *eventPublisher) publishFestivalFoodNotice(pkt *packet.GamePacket) {
	if pkt.Op != packet.OpcodeNotice || pkt.Id == 0 || pkt.Id != p.localEntityId || len(pkt.Msg) != 2 ||
		pkt.Msg[0] == nil || pkt.Msg[1] == nil || pkt.Msg[0].Type() != packet.MessageElemTypeByte ||
		pkt.Msg[0].Data().(uint8) != 4 || pkt.Msg[1].Type() != packet.MessageElemTypeString {
		return
	}
	text := strings.TrimSpace(pkt.Msg[1].Data().(string))
	kind := festivalFoodNotice(text)
	if kind == "" {
		return
	}
	e := &event.EventFestivalFood{
		EventBase: event.EventBase{EventId: event.EventIdFestivalFood, At: pkt.At.Unix(), Id: strconv.FormatUint(pkt.Id, 10)},
		Kind:      kind, AtMs: pkt.At.UnixMilli(),
	}
	p.festivalTracker.applyNotice(e, text)
	p.publish(e)
}

func festivalFoodNotice(text string) string {
	heading, body, _ := strings.Cut(strings.TrimSpace(text), "\n")
	heading = strings.TrimRight(strings.TrimSpace(heading), "。.")
	for _, prefix := range []string{"高级", "高級"} {
		heading = strings.TrimPrefix(heading, prefix)
	}
	for _, name := range []string{"庆典料理", "慶典料理", "辦桌料理", "办桌料理"} {
		if suffix, ok := strings.CutPrefix(heading, name); ok {
			switch suffix {
			case "效果":
				if strings.TrimSpace(body) != "" {
					return "applied"
				}
			case "的料理效果消失了":
				return "expiring"
			case "的作用已消失":
				return "removed"
			}
			break
		}
	}
	return ""
}

type festivalFoodState struct {
	SecondBiteHint  bool
	BaseSeconds     int
	DurationSeconds int
	Estimated       bool
	LastMs          int64
	StartedMs       int64
	WarningMs       int64
}

func (s *festivalFoodState) observe(e *event.EventFestivalFood) {
	at := nativeEventAtMs(e.At, e.AtMs)
	if at <= 0 || at < s.LastMs {
		return
	}
	switch e.Kind {
	case "applied":
		s.StartedMs, s.WarningMs = at, 0
		s.SecondBiteHint = e.SecondBiteHint && !e.SelfPlaced
		s.BaseSeconds = e.BaseSeconds
		s.DurationSeconds, s.Estimated = e.DurationSeconds, e.Estimated || e.DurationSeconds == 0
	case "revised":
		if e.Estimated || e.StartedMs != s.StartedMs || s.StartedMs == 0 || s.WarningMs != 0 || !s.Estimated || e.DurationSeconds <= s.DurationSeconds || e.DurationSeconds > 2400 {
			return
		}
		s.DurationSeconds = e.DurationSeconds
		s.BaseSeconds = e.BaseSeconds
		s.Estimated = false
	case "expiring":
		// In both full captures this message precedes the actual stat loss
		// by 60 s. It can also be the first signal after opening the app.
		if s.WarningMs > 0 && at-s.WarningMs < 60000 {
			return
		}
		s.WarningMs = at
	case "removed":
		*s = festivalFoodState{}
	default:
		return
	}
	s.LastMs = at
}

func (s festivalFoodState) overlay(rule festivalFoodSettings, now int64) (nativeEffectTimerOverlayItem, bool) {
	if !rule.Enabled || (s.StartedMs == 0 && s.WarningMs == 0) {
		return nativeEffectTimerOverlayItem{}, false
	}
	estimated := !rule.Manual && s.Estimated && s.WarningMs == 0
	duration := int64(rule.Minutes) * 60000
	echoHint := 0
	if !rule.Manual {
		seconds := s.DurationSeconds
		if s.Estimated || seconds == 0 {
			// Never extend a base duration with an unverified estimate.
			seconds = s.BaseSeconds
			if seconds == 0 {
				seconds = 1800
			}
		}
		if estimated {
			echoHint = rule.echoSeconds()
		}
		duration = int64(seconds) * 1000
	}
	begin := s.StartedMs
	end := begin + duration
	if s.WarningMs > 0 {
		end = s.WarningMs + 60000
		if begin == 0 {
			begin = s.WarningMs
		}
	}
	if end <= now {
		return nativeEffectTimerOverlayItem{}, false
	}
	return nativeEffectTimerOverlayItem{
		Estimated: estimated, SecondBiteHint: estimated && s.SecondBiteHint, EchoHintSeconds: echoHint,
		Key: festivalFoodKey, SourceType: festivalFoodKey, Enabled: true, Name: "庆典料理", TargetMode: "self", Orientation: "horizontal",
		DurationSeconds: float64(duration) / 1000, StartedAtMs: begin, EndsAtMs: end, Generation: uint64(begin),
		ScalePercent: rule.ScalePercent, OpacityPercent: 100, X: rule.X, Y: rule.Y,
	}, true
}
