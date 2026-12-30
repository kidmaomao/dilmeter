package main

import (
	"encoding/binary"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

func TestScoreNoticeRecordsOnlyPersonalConfirmedEffect(t *testing.T) {
	p := newSkillTestPublisher()
	p.localEntityId = 10
	p.lastSentEventAt = time.Now().Add(time.Second)
	const notice = "示例角色演奏的“战场的震慑”响彻在我军战场上。\n最大攻击力增加35%。\n最小攻击力增加35%。\n"
	send := func(op packet.OpCode, id uint64, kind uint8, msg string, at int64) {
		p.publishScoreNotice(&packet.GamePacket{Op: op, Id: id, At: time.UnixMilli(at), Msg: packet.Message{
			packet.NewMessageElemByte(kind), packet.NewMessageElemString(msg),
		}})
	}
	send(packet.OpcodeChat, 10, 4, notice, 90000)
	send(packet.OpcodeNotice, 11, 4, notice, 90000)
	send(packet.OpcodeNotice, 10, 3, notice, 90000)
	for _, invalid := range []string{"最大攻击力增加35%。", "发挥了增加战争序曲增益效果效果。", strings.ReplaceAll(notice, "35%", "0%"), strings.ReplaceAll(notice, "35%", "35")} {
		send(packet.OpcodeNotice, 10, 4, invalid, 90000)
	}
	if len(p.pendingEvents) != 0 || parseScoreNotice(packet.Message{packet.NewMessageElemInt(4)}) != nil {
		t.Fatal("unrelated notice or malformed packet created a score")
	}
	send(packet.OpcodeNotice, 10, 4, notice, 100456)
	send(packet.OpcodeNotice, 10, 4, notice, 100462)
	send(packet.OpcodeNotice, 10, 4, "角色演奏的「戰場的震懾」響徹在我軍戰場上。\r\n最大攻擊力增加 27.5％。\r\n", 120098)
	if len(p.pendingEvents) != 2 {
		t.Fatalf("wanted two distinct applications, got %d", len(p.pendingEvents))
	}
	first := p.pendingEvents[0].(*event.EventMusicPerformance)
	if first.EventId != event.EventIdMusicPerformance || first.Id != "10" || first.AtMs != 100456 || first.At != 100 ||
		first.CCId != 0 || first.DisableAtMs != 0 || first.DurationMs != 0 || first.AttackerId != "" ||
		*first.Score != (event.ScoreEffect{Performer: "示例角色", Name: "战场的震慑", MaxAttackPercent: 35, MinAttackPercent: 35}) {
		t.Fatalf("invalid performance evidence: %+v", first)
	}
	raw, err := json.Marshal(first)
	if err != nil || strings.Contains(string(raw), "示例角色") {
		t.Fatal("unexpected notice content in the event")
	}
	second := p.pendingEvents[1].(*event.EventMusicPerformance)
	if second.Score.MaxAttackPercent != 27.5 || second.Score.MinAttackPercent != 0 {
		t.Fatal("percentages must come from this notice only")
	}
}

func TestRegionalBattleScoreNotices(t *testing.T) {
	parse := func(text string) *event.ScoreEffect {
		return parseScoreNotice(packet.Message{packet.NewMessageElemByte(4), packet.NewMessageElemString(text)})
	}
	for _, name := range []string{"戰場上的狂吼", "戰場的狂吼", "戰場的震懾"} {
		// Synthetic variants. A localized name must also enable renewals and the timer.
		for _, text := range []string{
			"隊友演奏的「" + name + "」響徹在我軍戰場上。\n最大攻擊力增加34%。\n最小攻擊力增加34%。",
			"隊友所演奏的『" + name + "』在戰場上迴響.\r\n最小攻擊力增加 34%.\r\n最大攻擊力增加 34％.",
		} {
			score := parse(text)
			if score == nil || score.Performer != "隊友" || score.Name != name || !battleScore(score.Name) ||
				score.MaxAttackPercent != 34 || score.MinAttackPercent != 34 {
				t.Fatalf("unrecognized regional score %q: %+v", name, score)
			}
		}
	}
	for _, text := range []string{
		"隊友天籟之音的戰場的序曲發出迴響.\n最小攻擊力增加95.82%.\n最大攻擊力增加 95.82%.\n暴擊率增加 46.47%.",
		"隊友演奏的「戰場的序曲」在戰場上迴響.\n最大攻擊力增加 34%.",
		"隊友演奏的「戰場上的狂吼」在戰場上迴響.\n最小攻擊力增加 34%.",
		"隊友演奏的「戰場上的狂吼」在戰場上迴響.\n最大攻擊力增加 0%.",
	} {
		if parse(text) != nil {
			t.Fatalf("unconfirmed effect accepted: %q", text)
		}
	}
}

func TestTWBattleScoreApplicationAndEnd(t *testing.T) {
	p := newSkillTestPublisher()
	p.localEntityId = 10
	p.lastSentEventAt = time.Now().Add(time.Second)
	const applied = "範例隊友 向敵軍演奏非常響亮的戰場上的狂吼.\n最大攻擊力增加了 35% .\n最小攻擊力增加了 35% .\n"
	notice := func(at int64, text string) {
		p.publishScoreNotice(&packet.GamePacket{Op: packet.OpcodeNotice, Id: 10, At: time.UnixMilli(at),
			Msg: packet.Message{packet.NewMessageElemByte(4), packet.NewMessageElemString(text)}})
	}
	notice(98000, strings.Replace(applied, "戰場上的狂吼", "戰場的序曲", 1))
	notice(99000, strings.Replace(applied, "35%", "35", 1))
	p.publishScoreCue(&packet.GamePacket{Op: 37011, Id: 20, At: time.UnixMilli(100020),
		Msg: packet.Message{packet.NewMessageElemInt(21), packet.NewMessageElemByte(7),
			packet.NewMessageElemLong(20), packet.NewMessageElemLong(10), packet.NewMessageElemLong(30)}})
	notice(100021, applied)
	notice(100022, applied)
	notice(110000, "戰場的序曲 效果消失.")
	notice(120042, "演奏的效果消失.")
	if len(p.pendingEvents) != 2 {
		t.Fatalf("expected only application and expiry, got %d events", len(p.pendingEvents))
	}
	start, end := p.pendingEvents[0].(*event.EventMusicPerformance), p.pendingEvents[1].(*event.EventMusicPerformance)
	if start.Score == nil || *start.Score != (event.ScoreEffect{Performer: "範例隊友", Name: "戰場上的狂吼", MaxAttackPercent: 35, MinAttackPercent: 35}) ||
		start.Id != "10" || start.AttackerId != "20" || strings.Join(start.ScoreRecipients, ",") != "20,10,30" ||
		end.ScoreEndForMs != start.AtMs || end.AtMs-start.AtMs != 20021 {
		t.Fatal("TW notice must retain the actual performer, recipients and duration")
	}
}

func TestScoreNoticeAttributionWithoutRoster(t *testing.T) {
	p := newSkillTestPublisher()
	p.localEntityId = 10
	p.lastSentEventAt = time.Now().Add(time.Second)
	notice := func(at int64) *event.EventMusicPerformance {
		p.publishScoreNotice(&packet.GamePacket{Op: packet.OpcodeNotice, At: time.Unix(at, 0), Id: 10,
			Msg: packet.Message{packet.NewMessageElemByte(4), packet.NewMessageElemString("队友演奏的“战场的震慑”响彻在我军战场上。\n最大攻击力增加34%。")}})
		return p.pendingEvents[len(p.pendingEvents)-1].(*event.EventMusicPerformance)
	}
	for _, actor := range []*packet.EntityInfo{
		{Id: 20, Name: "队友", RaceId: 8001},
		{Id: 21, Name: "队友", RaceId: 8001, OwnerId: 20},
		{Id: 22, Name: "队友", RaceId: 7601},
	} {
		p.entityCache.add(actor, time.Unix(99, 0))
	}
	first := notice(100)
	if first.AttackerId != "20" || first.Id != "10" || len(first.ScoreRecipients) != 0 {
		t.Fatal("unique performer should be recorded without inferring any other recipients")
	}
	if raw, err := json.Marshal(first); err != nil || strings.Contains(string(raw), "队友") {
		t.Fatal("performer names must stay out of the event log")
	}
	p.entityCache.add(&packet.EntityInfo{Id: 30, Name: "队友", RaceId: 9001}, time.Unix(101, 0))
	if notice(130).AttackerId != "" {
		t.Fatal("ambiguous name assigned to a performer")
	}
	p.entityCache.disappear(20, time.Unix(131, 0))
	if notice(160).AttackerId != "30" {
		t.Fatal("departed player blocked unique attribution")
	}
}

func TestScoreNoticeCheckpointRetainsRecentHistoryOnly(t *testing.T) {
	s := &liveBattleIndex{actors: make(map[string]*liveBattleActorState)}
	s.observe(&event.EventLocalEntity{EventBase: event.EventBase{EventId: event.EventIdLocalEntity, Id: "10"}})
	v := &event.EventMusicPerformance{
		EventCharacterConditionEnable: event.EventCharacterConditionEnable{
			EventBase: event.EventBase{EventId: event.EventIdMusicPerformance, At: 100, Id: "10", Sequence: 21},
			AtMs:      100111,
		},
		Score: &event.ScoreEffect{Name: "战场的震慑", MaxAttackPercent: 35},
	}
	s.observe(v)
	check := func(at int64, expected int) {
		t.Helper()
		seed, err := s.checkpoint(at)
		if err != nil || strings.Count(string(seed), "\"Score\"") != expected || strings.Contains(string(seed), "\"Sequence\":21") {
			t.Fatalf("score checkpoint %d: %s (%v)", at, seed, err)
		}
	}
	check(110, 1)
	if v.Sequence != 21 || len(s.actor("10").conditions) != 0 {
		t.Fatal("a score must not mutate its original sequence or create a condition")
	}
	check(101+liveBattleIdleSeconds, 0)
	s.observe(&event.EventLocalEntity{EventBase: event.EventBase{EventId: event.EventIdLocalEntity, Id: "20"}})
	check(111, 0)
}

func TestAwakeningBeforeFirstDamagePreservesOriginalTimeAndRemoval(t *testing.T) {
	s := &liveBattleIndex{actors: make(map[string]*liveBattleActorState)}
	for _, scope := range []string{"prepare", "burst-effect"} {
		s.observe(&event.EventSkillState{EventBase: event.EventBase{EventId: event.EventIdSkillState, At: 100, Id: "10", Sequence: 21},
			AtMs: 100111, SkillId: 58014, Scope: scope, Active: true})
	}
	s.observe(&event.EventCharacterConditionDisable{EventBase: event.EventBase{EventId: event.EventIdCharacterConditionDisable, At: 102, Id: "10"}, CCId: 516})
	seed, err := s.checkpoint(105)
	text := string(seed)
	if err != nil || strings.Contains(text, "prepare") || strings.Contains(text, "\"Sequence\":21") ||
		!strings.Contains(text, "\"AtMs\":100111") || strings.Index(text, "burst-effect") < 0 ||
		strings.Index(text, "burst-effect") >= strings.Index(text, "\"CCId\":516") {
		t.Fatalf("bad Awakening checkpoint %s (%v)", text, err)
	}
}

func sampleScoreAlert(name string, at int64) *event.EventMusicPerformance {
	return &event.EventMusicPerformance{
		EventCharacterConditionEnable: event.EventCharacterConditionEnable{
			EventBase: event.EventBase{EventId: event.EventIdMusicPerformance, At: at / 1000, Id: "self"},
			AtMs:      at,
		},
		Score: parseScoreNotice(packet.Message{packet.NewMessageElemByte(4), packet.NewMessageElemString(name + "演奏的“战场的震慑”响彻在我军战场上。\n最大攻击力增加32.5%。\n")}),
	}
}

func TestScoreReminderSelectedPerformerAndSound(t *testing.T) {
	r, sounds := partyFixture(t)
	b := &r.settings.Burst
	b.Enabled, b.IncludeSelf, b.IncludeTeammates, b.Volume = true, false, true, 63
	if b.Score.Enabled || b.Score.AllPerformers || b.Score.DisplaySeconds != 5 {
		t.Fatal("existing settings must not opt into a new notification", b.Score)
	}
	r.onEvent(sampleScoreAlert("队友", 99400))
	if err := json.Unmarshal([]byte(`{"enabled":true,"x":-150,"y":60,"soundEnabled":true,"scalePercent":125,"displaySeconds":4}`), &b.Score); err != nil {
		t.Fatal(err)
	}
	check := func(at int64, count, played int) []nativeBossMechanicOverlayItem {
		t.Helper()
		items, _ := r.burstOverlay(time.UnixMilli(at))
		if len(items) != count || len(*sounds) != played {
			t.Fatalf("at=%d items=%+v sounds=%d", at, items, len(*sounds))
		}
		return items
	}
	r.onEvent(liveTestAppear("other", "未选队友", 10001, 100))
	r.onEvent(partyUse("ally", 10003, 100000, false, 1))
	r.onEvent(sampleScoreAlert("自己", 100000))
	r.onEvent(sampleScoreAlert("未选队友", 100000))
	r.onEvent(sampleScoreAlert("队友甲", 100000))
	remote := sampleScoreAlert("队友", 100000)
	remote.Id = "ally"
	r.onEvent(remote)
	snapshot := sampleScoreAlert("队友", 100000)
	snapshot.Snapshot = true
	r.onEvent(snapshot)
	check(100001, 0, 0)
	r.onEvent(sampleScoreAlert("队友", 100123))
	popup := check(100123, 1, 1)[0]
	if popup.ActorID != "ally" || popup.ActorName != "队友" || popup.TargetID != "self" || popup.SkillName != "战场的震慑" ||
		popup.Name != "+32.5%" || !strings.Contains(popup.Label, "最大攻擊力 +32.5%") || popup.X != -150 || popup.Y != 60 || popup.ScalePercent != 125 || popup.EndsAtMs != 104123 ||
		!popup.TimingUnknown || !popup.HideCountdown || (*sounds)[0].Volume != 63 {
		t.Fatalf("incorrect attribution or presentation: %+v", popup)
	}
	r.onEvent(sampleScoreAlert("队友", 100129))
	check(104122, 1, 1)
	check(104123, 0, 1)
	r.onEvent(sampleScoreAlert("队友", 106000))
	check(106000, 1, 2)
	r.healer.settings.Members[0].Included = false
	check(106010, 0, 2)
}

func TestScoreReminderUnmatchedNamesAndReset(t *testing.T) {
	r, sounds := partyFixture(t)
	b := &r.settings.Burst
	b.Enabled, b.IncludeSelf, b.IncludeTeammates, b.Volume = true, true, true, 0
	b.Score.Enabled, b.Score.SoundEnabled = true, true
	r.onEvent(liveTestAppear("other", "队友", 10001, 100))
	r.onEvent(sampleScoreAlert("队友", 100100))
	r.onEvent(sampleScoreAlert("不在名单", 100200))
	r.onEvent(sampleScoreAlert("自己", 100300))
	items, _ := r.burstOverlay(time.UnixMilli(100400))
	if len(items) != 1 || items[0].ActorID != "self" {
		t.Fatal("ambiguous or unmatched name", items)
	}
	b.Score.AllPerformers = true
	r.onEvent(sampleScoreAlert("不在名单", 100500))
	items, _ = r.burstOverlay(time.UnixMilli(100501))
	if len(items) != 2 || items[0].Y == items[1].Y || len(*sounds) != 0 {
		t.Fatal("roster, placement or volume", items)
	}
	for _, item := range items {
		if item.ActorName == "不在名单" && item.ActorID != "" {
			t.Fatal("attributed an unknown name")
		}
	}
	r.onEvent(&event.EventLocalEntity{EventBase: event.EventBase{Id: "self", At: 101}, Reset: true})
	items, _ = r.burstOverlay(time.UnixMilli(101001))
	if len(items) != 0 {
		t.Fatal("old score survived reset")
	}
}

func testScoreProp(id, actor uint64, sheet string) packet.Message {
	raw := make([]byte, 72)
	binary.LittleEndian.PutUint32(raw, 45528)
	binary.LittleEndian.PutUint32(raw[4:], 42)
	m := packet.Message{
		packet.NewMessageElemLong(id), packet.NewMessageElemInt(45528), packet.NewMessageElemString(""), packet.NewMessageElemString(""),
		packet.NewMessageElemBin(raw), packet.NewMessageElemString("normal"), packet.NewMessageElemLong(0), packet.NewMessageElemByte(0),
		packet.NewMessageElemInt(0), packet.NewMessageElemShort(0), packet.NewMessageElemByte(1), packet.NewMessageElemString(sheet),
	}
	for len(m) < 33 {
		m = append(m, packet.NewMessageElemByte(0))
	}
	m[27], m[32] = packet.NewMessageElemLong(actor), packet.NewMessageElemInt(60000)
	return m
}

func TestTWScoreRosterBeforeLocalNotice(t *testing.T) {
	p := newSkillTestPublisher()
	p.localEntityId = 10
	p.lastSentEventAt = time.Now().Add(time.Second)
	prop := testScoreProp(5, 20, "3010;synthetic")
	prop[13], prop[14], prop[19] = packet.NewMessageElemInt(11), packet.NewMessageElemShort(1), packet.NewMessageElemByte(100)
	p.publishScoreCue(&packet.GamePacket{Op: 21200, At: time.Unix(98, 0), Msg: prop})
	if len(p.pendingEvents) != 0 {
		t.Fatal("a shared prefix on an ordinary prop should not start a special score")
	}
	prop[13], prop[14], prop[19] = packet.NewMessageElemInt(2), packet.NewMessageElemShort(0), packet.NewMessageElemByte(60)
	p.publishScoreCue(&packet.GamePacket{Op: 21200, At: time.Unix(100, 0), Msg: prop})
	pulse := func(at int64, member uint64) {
		p.publishScoreCue(&packet.GamePacket{Op: 37011, Id: 20, At: time.Unix(at, 0),
			Msg: packet.Message{packet.NewMessageElemInt(21), packet.NewMessageElemByte(7),
				packet.NewMessageElemLong(20), packet.NewMessageElemLong(member)}})
	}
	pulse(110, 30)
	pulse(110, 30)
	if len(p.pendingEvents) != 2 || p.pendingEvents[0].(*event.EventMusicPerformance).ScoreCue != "start" || p.lastScore != nil {
		t.Fatal("a roster excluding the local player must not generate a personal application")
	}
	roster := p.pendingEvents[1].(*event.EventMusicPerformance)
	if roster.Score != nil || roster.ScoreCastAtMs != 100000 || roster.AtMs != 110000 ||
		roster.AttackerId != "20" || strings.Join(roster.ScoreRecipients, ",") != "20,30" {
		t.Fatal("missing performer or exact team-only recipients")
	}
	index := &liveBattleIndex{actors: make(map[string]*liveBattleActorState)}
	index.observe(&event.EventLocalEntity{EventBase: event.EventBase{EventId: event.EventIdLocalEntity, Id: "10"}})
	index.observe(roster)
	seed, err := index.checkpoint(115)
	if err != nil || !strings.Contains(string(seed), `"ScoreCastAtMs":100000`) ||
		!strings.Contains(string(seed), `"ScoreRecipients":["20","30"]`) || strings.Contains(string(seed), `"Score":`) {
		t.Fatalf("checkpoint must preserve the team pulse without creating a personal bonus: %s (%v)", seed, err)
	}
	pulse(120, 10)
	p.publishScoreNotice(&packet.GamePacket{Op: packet.OpcodeNotice, Id: 10, At: time.Unix(120, 0),
		Msg: packet.Message{packet.NewMessageElemByte(4), packet.NewMessageElemString("隊友 向敵軍演奏非常響亮的戰場上的狂吼.\n最大攻擊力增加了 35% .\n最小攻擊力增加了 35% .\n")}})
	pulse(130, 10)
	if len(p.pendingEvents) != 4 || p.pendingEvents[2].(*event.EventMusicPerformance).ScoreCastAtMs != roster.ScoreCastAtMs ||
		p.pendingEvents[3].(*event.EventMusicPerformance).ScoreRefreshForMs != 120000 {
		t.Fatal("renewal must reference the confirmed application")
	}
	pulse(170, 30)
	if len(p.pendingEvents) != 4 {
		t.Fatal("an expired prop cannot qualify more recipients")
	}
}

func TestScoreCuesAndMatchedPulses(t *testing.T) {
	pub := newSkillTestPublisher()
	pub.localEntityId = 10
	pub.lastSentEventAt = time.Now().Add(time.Second)
	cue := func(op packet.OpCode, id uint64, at int64, m packet.Message) {
		pub.publishScoreCue(&packet.GamePacket{Op: op, At: time.UnixMilli(at), Id: id, Msg: m})
	}
	notice := func(at int64, txt string) {
		pub.publishScoreNotice(&packet.GamePacket{Op: packet.OpcodeNotice, At: time.UnixMilli(at), Id: 10,
			Msg: packet.Message{packet.NewMessageElemByte(4), packet.NewMessageElemString(txt)}})
	}
	pulse := func(actor, recipient uint64, at int64) {
		cue(37011, actor, at, packet.Message{packet.NewMessageElemInt(21), packet.NewMessageElemByte(7), packet.NewMessageElemLong(actor), packet.NewMessageElemLong(recipient)})
	}
	const end = "演奏效果消失了。"
	const applied = "队友演奏的“战场的震慑”响彻在我军战场上。\n最大攻击力增加34%。\n"
	for _, m := range []packet.Message{testScoreProp(5, 20, ""), testScoreProp(5, 20, "other;sample"), testScoreProp(5, 20, "1830;sample")[:29], testScoreProp(5, 0, "1830;sample")} {
		cue(21200, 0, 98000, m)
	}
	notice(99000, end)
	if len(pub.pendingEvents) != 0 {
		t.Fatal("bad or ordinary performance generated a cue")
	}
	for range 2 {
		cue(21200, 0, 100000, testScoreProp(5, 20, "1830;synthetic"))
	}
	pulse(20, 10, 110060)
	notice(110060, applied)
	pulse(20, 10, 110061)
	pulse(20, 30, 120000)
	pulse(30, 40, 120001) // no matching special performance
	pulse(30, 10, 120010)
	pulse(20, 10, 120115)
	pulse(20, 10, 130210)
	cue(21201, 0, 133200, packet.Message{packet.NewMessageElemLong(5)})
	pulse(20, 30, 140100) // the performer stopped
	pulse(20, 10, 140300)
	notice(150215, end)
	notice(150218, end)
	if len(pub.pendingEvents) != 7 {
		t.Fatalf("got %d events", len(pub.pendingEvents))
	}
	var rows []*event.EventMusicPerformance
	for _, e := range pub.pendingEvents {
		rows = append(rows, e.(*event.EventMusicPerformance))
	}
	if rows[0].ScoreCue != "start" || rows[0].Id != "20" || rows[1].AttackerId != "20" || rows[1].Id != "10" ||
		rows[1].ScoreCastAtMs != 100000 || rows[2].ScoreCastAtMs != 100000 || rows[2].Score != nil ||
		rows[2].ScoreRefreshForMs != 0 || strings.Join(rows[2].ScoreRecipients, ",") != "20,30" ||
		rows[3].ScoreRefreshForMs != 110060 || rows[4].ScoreRefreshForMs != 110060 || rows[5].ScoreCue != "stop" ||
		rows[6].ScoreEndForMs != 110060 || rows[6].AtMs-rows[4].AtMs != 20005 {
		t.Fatal("bad lifecycle")
	}
	for _, row := range []*event.EventMusicPerformance{rows[1], rows[3], rows[4]} {
		if len(row.ScoreRecipients) != 2 || row.ScoreRecipients[0] != "20" || row.ScoreRecipients[1] != "10" {
			t.Fatal("lost per-pulse recipients")
		}
	}
}

func TestScoreLeadCancelRenewalAndStop(t *testing.T) {
	r, sounds := partyFixture(t)
	b := &r.settings.Burst
	b.Enabled, b.IncludeTeammates, b.Volume = true, true, 60
	b.Score.Enabled, b.Score.LeadEnabled, b.Score.LeadSound, b.Score.Countdown, b.Score.SoundEnabled = true, true, true, true, true
	fire := func(id, cue string, at, refresh, end int64) {
		r.onEvent(&event.EventMusicPerformance{EventCharacterConditionEnable: event.EventCharacterConditionEnable{
			EventBase: event.EventBase{EventId: event.EventIdMusicPerformance, Id: id, At: at / 1000}, AtMs: at},
			ScoreCue: cue, ScoreRefreshForMs: refresh, ScoreEndForMs: end})
	}
	check := func(at int64, phase string, estimate int64, count int) {
		t.Helper()
		items, _ := r.burstOverlay(time.UnixMilli(at))
		if len(*sounds) != count || phase == "" && len(items) != 0 || phase != "" && (len(items) != 1 || items[0].Phase != phase || items[0].ScoreEstimateMs != estimate) {
			t.Fatalf("at=%d items=%+v tones=%d", at, items, len(*sounds))
		}
	}
	fire("other", "start", 99000, 0, 0)
	check(99000, "", 0, 0)
	fire("ally", "start", 100000, 0, 0)
	check(100010, "cast", 110000, 1)
	fire("ally", "stop", 103800, 0, 0)
	check(103801, "", 0, 1)
	fire("ally", "start", 110000, 0, 0)
	check(110010, "cast", 120000, 2)
	check(120010, "cast", 120000, 2)
	r.onEvent(sampleScoreAlert("队友", 120060))
	check(120060, "effect", 140060, 3)
	fire("self", "", 130140, 120060, 0)
	check(130140, "effect", 150140, 3)
	fire("ally", "stop", 133460, 0, 0)
	check(133460, "effect", 150140, 3)
	r.onEvent(&event.EventEntityDisappear{EventBase: event.EventBase{Id: "ally", At: 135}})
	check(144000, "effect", 150140, 3)
	fire("self", "", 149998, 0, 120060)
	check(149998, "", 0, 3)
}
