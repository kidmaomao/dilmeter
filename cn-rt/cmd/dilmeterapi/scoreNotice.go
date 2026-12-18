package main

import (
	"regexp"
	"strconv"
	"strings"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

// Only the battle music system notice confirms an application. A 10003 cast,
// a scroll in hand, or a pair of stat changes can all occur without it.
// Use the performer's exact name only for live reminder matching.
var scoreNoticePattern = regexp.MustCompile(`^([^\r\n]{1,80})演奏的[“「『"]([^”」』"\r\n]{1,80})[”」』"][响響][彻徹]在我[军軍][战戰][场場]上[。.]?\n最大攻[击擊]力增加 *([0-9]+(?:\.[0-9]+)?) *[%％][。.]?(?:\n最小攻[击擊]力增加 *([0-9]+(?:\.[0-9]+)?) *[%％][。.]?)?$`)

func parseScoreNotice(msg packet.Message) *event.ScoreEffect {
	if len(msg) < 2 || msg[0] == nil || msg[1] == nil || msg[0].Type() != packet.MessageElemTypeByte || msg[0].Data().(uint8) != 4 ||
		msg[1].Type() != packet.MessageElemTypeString {
		return nil
	}
	text := strings.ReplaceAll(strings.TrimSpace(msg[1].Data().(string)), "\r\n", "\n")
	match := scoreNoticePattern.FindStringSubmatch(text)
	if match == nil || strings.TrimSpace(match[1]) == "" {
		return nil
	}
	maximum, err := strconv.ParseFloat(match[3], 64)
	if err != nil || maximum <= 0 {
		return nil
	}
	score := &event.ScoreEffect{Performer: strings.TrimSpace(match[1]), Name: match[2], MaxAttackPercent: maximum}
	if match[4] != "" {
		score.MinAttackPercent, err = strconv.ParseFloat(match[4], 64)
		if err != nil {
			return nil
		}
	}
	return score
}

func (t *eventPublisher) publishScoreNotice(p *packet.GamePacket) {
	if p.Op != packet.OpcodeNotice || p.Id == 0 || p.Id != t.localEntityId {
		return
	}
	if isScoreEndNotice(p.Msg) {
		last := t.lastScore
		if last == nil || last.Id != strconv.FormatUint(p.Id, 10) || p.At.UnixMilli() <= last.AtMs {
			return
		}
		t.lastScore, t.scorePulseAtMs = nil, 0
		t.publish(&event.EventMusicPerformance{
			EventCharacterConditionEnable: scoreBase(p, p.Id), ScoreEndForMs: last.AtMs,
		})
		return
	}
	score := parseScoreNotice(p.Msg)
	if score == nil {
		return
	}
	id, at := strconv.FormatUint(p.Id, 10), p.At.UnixMilli()
	if last := t.lastScore; last != nil && last.Id == id && *last.Score == *score && at >= last.AtMs && at-last.AtMs < 1000 {
		return
	}
	t.lastScore = &event.EventMusicPerformance{EventCharacterConditionEnable: scoreBase(p, p.Id), Score: score}
	if t.scoreSource != 0 && at >= t.scoreSourceAtMs && at-t.scoreSourceAtMs <= 500 {
		t.lastScore.AttackerId = strconv.FormatUint(t.scoreSource, 10)
		t.lastScore.ScoreRecipients = t.scoreRecipients
	}
	t.scoreSource, t.scoreSourceAtMs, t.scorePulseAtMs, t.scoreRecipients = 0, 0, at, nil
	t.publish(t.lastScore)
}

func scoreBase(p *packet.GamePacket, id uint64) event.EventCharacterConditionEnable {
	return event.EventCharacterConditionEnable{
		EventBase: event.EventBase{EventId: event.EventIdMusicPerformance, At: p.At.Unix(), Id: strconv.FormatUint(id, 10)},
		AtMs:      p.At.UnixMilli(),
	}
}

func isScoreEndNotice(msg packet.Message) bool {
	if !bossSkillMessageTypes(msg, packet.MessageElemTypeByte, packet.MessageElemTypeString) || msg[0].Data().(uint8) != 4 {
		return false
	}
	switch strings.TrimRight(strings.TrimSpace(msg[1].Data().(string)), "。.") {
	case "演奏效果消失了":
		return true
	}
	return false
}

// Only the extended performance prop observed with this special score.
// Ordinary performances share the prop but lack the marker. The prop lifetime
// describes playing, not the timed attack increase. Never store the score text.
func scorePerformanceProp(msg packet.Message) (uint64, uint64, bool) {
	if len(msg) != 33 {
		return 0, 0, false
	}
	for _, v := range msg {
		if v == nil {
			return 0, 0, false
		}
	}
	if msg[10].Type() != packet.MessageElemTypeByte || msg[10].Data().(uint8) != 1 ||
		msg[11].Type() != packet.MessageElemTypeString || msg[27].Type() != packet.MessageElemTypeLong ||
		msg[32].Type() != packet.MessageElemTypeInt {
		return 0, 0, false
	}
	prop, ok := packet.ParseWorldPropPacket(msg[:10])
	if !ok || prop.PropID != 45528 {
		return 0, 0, false
	}
	marker := msg[11].Data().(string)
	actor := msg[27].Data().(uint64)
	return prop.ID, actor, actor != 0 && strings.HasPrefix(marker, "1830;") && len(marker) > 5
}

func (t *eventPublisher) publishScoreCue(p *packet.GamePacket) {
	m := p.Msg
	switch p.Op {
	case 21200:
		prop, actor, ok := scorePerformanceProp(m)
		if !ok || t.scoreProps[prop] == actor {
			return
		}
		if t.scoreProps == nil {
			t.scoreProps = make(map[uint64]uint64)
		}
		if len(t.scoreProps) >= 128 {
			clear(t.scoreProps)
		}
		t.scoreProps[prop] = actor
		// A new performance must have its own confirmed application.
		if t.lastScore != nil && t.lastScore.AttackerId == strconv.FormatUint(actor, 10) {
			t.scorePulseAtMs = 0
		}
		t.publish(&event.EventMusicPerformance{EventCharacterConditionEnable: scoreBase(p, actor), ScoreCue: "start"})
	case 21201:
		if !bossSkillMessageTypes(m, packet.MessageElemTypeLong) {
			return
		}
		prop := m[0].Data().(uint64)
		if actor := t.scoreProps[prop]; actor != 0 {
			delete(t.scoreProps, prop)
			if t.lastScore != nil && t.lastScore.AttackerId == strconv.FormatUint(actor, 10) {
				t.scorePulseAtMs = 0
			}
			t.publish(&event.EventMusicPerformance{EventCharacterConditionEnable: scoreBase(p, actor), ScoreCue: "stop"})
		}
	case 37011:
		// The first pulse is paired with an explicit system notice. Subsequent
		// pulses renew that same application without repeating the notice.
		if len(m) < 3 || t.localEntityId == 0 || p.Id == 0 || !bossSkillMessageTypes(m[:2], packet.MessageElemTypeInt, packet.MessageElemTypeByte) ||
			m[0].Data().(uint32) != 21 || m[1].Data().(uint8) != 7 {
			return
		}
		included := false
		recipients := make([]string, 0, len(m)-2)
		for _, member := range m[2:] {
			if member == nil || member.Type() != packet.MessageElemTypeLong {
				return
			}
			id := member.Data().(uint64)
			if id == 0 {
				continue
			}
			recipients = append(recipients, strconv.FormatUint(id, 10))
			if id == t.localEntityId {
				included = true
			}
		}
		if !included {
			return
		}
		at := p.At.UnixMilli()
		t.scoreSource, t.scoreSourceAtMs, t.scoreRecipients = p.Id, at, recipients
		last := t.lastScore
		if last == nil || last.Id != strconv.FormatUint(t.localEntityId, 10) || last.AttackerId != strconv.FormatUint(p.Id, 10) ||
			!battleScore(last.Score.Name) || t.scorePulseAtMs == 0 || at-t.scorePulseAtMs < 1000 || at-t.scorePulseAtMs > scoreDurationMs {
			return
		}
		for _, actor := range t.scoreProps {
			if actor != p.Id {
				continue
			}
			t.scorePulseAtMs = at
			t.publish(&event.EventMusicPerformance{EventCharacterConditionEnable: scoreBase(p, t.localEntityId), ScoreRefreshForMs: last.AtMs, ScoreRecipients: recipients})
			break
		}
	}
}
