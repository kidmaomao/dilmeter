package main

import (
	"regexp"
	"strconv"
	"strings"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

// Only the battle music system notice confirms a personal bonus. A 10003 cast,
// a scroll in hand, or a pair of stat changes can all occur without it.
const battleScoreTitles = `(?:战场的震慑|戰場的震懾|戰場(?:上)?的狂吼)`

var (
	battleScoreName = regexp.MustCompile(`^` + battleScoreTitles + `$`)
	scoreHeader     = regexp.MustCompile(`^([^\r\n]{1,80})演奏的[“「『"]([^”」』"\r\n]{1,80})[”」』"][响響][彻徹]在我[军軍][战戰][场場]上[。.]?$`)
	// Allow localized wording only for a known special score. Ordinary
	// overture notifications also have maximum and minimum attack lines.
	regionalScoreHeader = regexp.MustCompile(`^([^\r\n]{1,80}?)(?:所)?(?:演奏|彈奏)(?:的|了)?[ 　]*[“「『"']?(` + battleScoreTitles + `)(?:[”」』"' 　.。!！響在於發][^\r\n]{0,80})?$`)
	// TW sends an unquoted title after a fixed sentence, with a space before the period.
	twScoreHeader   = regexp.MustCompile(`^([^\r\n]{1,80}?)[ 　]+向敵軍演奏非常響亮的(` + battleScoreTitles + `)[。.]?$`)
	scoreAttackLine = regexp.MustCompile(`^最([大小])攻[击擊]力增加了?[ 　]*([0-9]+(?:\.[0-9]+)?)[ 　]*[%％][ 　]*[。.]?$`)
)

func battleScore(name string) bool { return battleScoreName.MatchString(name) }

func parseScoreNotice(msg packet.Message) *event.ScoreEffect {
	if len(msg) < 2 || msg[0] == nil || msg[1] == nil || msg[0].Type() != packet.MessageElemTypeByte || msg[0].Data().(uint8) != 4 ||
		msg[1].Type() != packet.MessageElemTypeString {
		return nil
	}
	text := strings.ReplaceAll(strings.TrimSpace(msg[1].Data().(string)), "\r\n", "\n")
	lines := strings.SplitN(text, "\n", 4)
	if len(lines) < 2 || len(lines) > 3 {
		return nil
	}
	match := scoreHeader.FindStringSubmatch(lines[0])
	if match == nil {
		match = twScoreHeader.FindStringSubmatch(lines[0])
	}
	if match == nil {
		match = regionalScoreHeader.FindStringSubmatch(lines[0])
	}
	if match == nil || strings.TrimSpace(match[1]) == "" {
		return nil
	}
	score := &event.ScoreEffect{Performer: strings.TrimSpace(match[1]), Name: strings.TrimSpace(match[2])}
	var previous string
	for _, line := range lines[1:] {
		stat := scoreAttackLine.FindStringSubmatch(strings.TrimSpace(line))
		if stat == nil || stat[1] == previous {
			return nil
		}
		previous = stat[1]
		value, err := strconv.ParseFloat(stat[2], 64)
		if err != nil {
			return nil
		}
		if stat[1] == "大" {
			score.MaxAttackPercent = value
		} else {
			score.MinAttackPercent = value
		}
	}
	if score.MaxAttackPercent <= 0 || score.Name == "" {
		return nil
	}
	return score
}

// A notice without a paired pulse still identifies its performer by name.
// Persist only the ID of a unique visible player, never the name or a guessed roster.
func (t *eventPublisher) scorePerformerID(name string) string {
	t.Lock()
	defer t.Unlock()
	var match string
	for id, entity := range t.entityCache {
		if id == 0 || entity == nil || entity.EntityInfo == nil || entity.disappearAt != 0 ||
			entity.Name != name || entity.OwnerId != 0 || !battleRecordPCRace(entity.RaceId) {
			continue
		}
		if match != "" {
			return ""
		}
		match = strconv.FormatUint(id, 10)
	}
	return match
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
	} else {
		t.lastScore.AttackerId = t.scorePerformerID(score.Performer)
	}
	if actor, err := strconv.ParseUint(t.lastScore.AttackerId, 10, 64); err == nil && battleScore(score.Name) {
		if prop := t.activeScoreProp(actor, at); prop != nil {
			t.lastScore.ScoreCastAtMs = prop.startMs
		}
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
	case "演奏效果消失了", "演奏的效果消失":
		return true
	}
	return false
}

// The prop only identifies a performance in progress. It cannot confirm a
// received attack bonus. Never store the score text.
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
	// TW performances have different prefixes, and an ordinary performance
	// can share one of them. Check the extended prop fields together instead.
	twSpecial := msg[13].Type() == packet.MessageElemTypeInt && msg[13].Data().(uint32) == 2 &&
		msg[14].Type() == packet.MessageElemTypeShort && msg[14].Data().(uint16) == 0 &&
		msg[19].Type() == packet.MessageElemTypeByte && msg[19].Data().(uint8) == 60
	return prop.ID, actor, actor != 0 && len(marker) > 5 && (strings.HasPrefix(marker, "1830;") || twSpecial)
}

type scoreProp struct {
	actor                        uint64
	startMs, endMs, lastRosterMs int64
}

func (t *eventPublisher) activeScoreProp(actor uint64, at int64) *scoreProp {
	var active *scoreProp
	for _, prop := range t.scoreProps {
		if prop.actor == actor && at >= prop.startMs && at <= prop.endMs && (active == nil || prop.startMs > active.startMs) {
			active = prop
		}
	}
	return active
}

func (t *eventPublisher) publishScoreCue(p *packet.GamePacket) {
	m := p.Msg
	switch p.Op {
	case 21200:
		prop, actor, ok := scorePerformanceProp(m)
		if !ok || t.scoreProps[prop] != nil && t.scoreProps[prop].actor == actor {
			return
		}
		if t.scoreProps == nil {
			t.scoreProps = make(map[uint64]*scoreProp)
		}
		if len(t.scoreProps) >= 128 {
			clear(t.scoreProps)
		}
		start := p.At.UnixMilli()
		// Bound stale props if the stop packet is missing. Prop duration
		// never determines the duration of a recipient's attack bonus.
		t.scoreProps[prop] = &scoreProp{actor: actor, startMs: start, endMs: start + int64(m[32].Data().(uint32)) + 500}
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
		if state := t.scoreProps[prop]; state != nil {
			actor := state.actor
			delete(t.scoreProps, prop)
			if t.lastScore != nil && t.lastScore.AttackerId == strconv.FormatUint(actor, 10) {
				t.scorePulseAtMs = 0
			}
			t.publish(&event.EventMusicPerformance{EventCharacterConditionEnable: scoreBase(p, actor), ScoreCue: "stop"})
		}
	case 37011:
		// A roster describes the recipients of this pulse only. The recorder
		// can be out of range or join partway through the same performance.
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
		if len(recipients) == 0 {
			return
		}
		at := p.At.UnixMilli()
		prop := t.activeScoreProp(p.Id, at)
		if !included {
			// Without a local notice require the matching special prop and
			// a real recipient list. Never touch the local reminder or timer.
			if prop == nil || prop.lastRosterMs != 0 && at-prop.lastRosterMs < 1000 {
				return
			}
			prop.lastRosterMs = at
			base := scoreBase(p, p.Id)
			base.AttackerId = base.Id
			t.publish(&event.EventMusicPerformance{
				EventCharacterConditionEnable: base, ScoreCastAtMs: prop.startMs, ScoreRecipients: recipients,
			})
			return
		}
		t.scoreSource, t.scoreSourceAtMs, t.scoreRecipients = p.Id, at, recipients
		last := t.lastScore
		if last == nil || last.Id != strconv.FormatUint(t.localEntityId, 10) || last.AttackerId != strconv.FormatUint(p.Id, 10) ||
			!battleScore(last.Score.Name) || t.scorePulseAtMs == 0 || at-t.scorePulseAtMs < 1000 || at-t.scorePulseAtMs > scoreDurationMs {
			return
		}
		if prop != nil {
			t.scorePulseAtMs = at
			t.publish(&event.EventMusicPerformance{EventCharacterConditionEnable: scoreBase(p, t.localEntityId), ScoreRefreshForMs: last.AtMs, ScoreRecipients: recipients})
		}
	}
}
