package main

import (
	"context"
	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
	"testing"
	"time"
)

func TestVertragSpinStartupAndFinalHit(t *testing.T) {
	p := &eventPublisher{ctx: context.Background(), entityCache: entityCache{900: {EntityInfo: &packet.EntityInfo{Id: 900, RaceId: 7600}}}, lastSentEventAt: time.Now()}
	raw := &packet.GamePacket{Id: 900, Op: 28002, At: time.UnixMilli(100000), Msg: packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(4), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}}
	p.publishBossSkillPacket(raw)
	sounds := []nativeReminderSoundRequest{}
	runtime := newNativeReminderRuntimeForTest(nativeReminderSettings{BossMechanics: nativeBossMechanicSettings{Volume: 43, ScalePercent: 100, SkillRules: map[string]nativeBossSkillRule{"boss-skill:vertrag:52301": {Enabled: true, Show: true, Delays: []float64{0, 1, 5}, Sound: nativeBossSkillSound{Kind: "electronic"}}}}}, &sounds)
	runtime.onEvent(liveTestAppear("900", "佩塔克", 7600, 99))
	for _, e := range p.pendingEvents {
		runtime.onEvent(e)
	}
	for _, at := range []int64{100000, 101000, 105000} {
		runtime.evaluateBossSkillReminders(time.UnixMilli(at))
	}
	if len(sounds) != 3 {
		t.Fatal("stages did not start at preparation")
	}
	for i, at := range []int64{102300, 103100, 103900, 104700, 105500, 108000} {
		raw.At = time.UnixMilli(at)
		p.publishBossSkillCast(raw, 900, 52301, uint32(i+1), false)
	}
	if len(p.pendingEvents) != 1 {
		t.Fatal("spin final hit restarted the reminder")
	}
	// A real next startup just after the last impact is still a new cast.
	raw.At = time.UnixMilli(108200)
	p.publishBossSkillPacket(raw)
	if len(p.pendingEvents) != 2 {
		t.Fatal("fresh startup lost after previous final hit")
	}
	raw.At = time.UnixMilli(130000)
	p.publishBossSkillCast(raw, 900, 52301, 99, false)
	if len(p.pendingEvents) != 3 {
		t.Fatal("fallback remained muted after cast expired")
	}
}

func TestBossStartupCompletionPhasesDoNotRestart(t *testing.T) {
	cases := []struct {
		race uint32
		op   packet.OpCode
		msg  packet.Message
	}{
		{7600, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(5), packet.NewMessageElemByte(0), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7600, 37011, packet.Message{packet.NewMessageElemInt(869), packet.NewMessageElemInt(2), packet.NewMessageElemFloat(0), packet.NewMessageElemFloat(0), packet.NewMessageElemInt(500), packet.NewMessageElemInt(0)}},
		{7601, 37011, packet.Message{packet.NewMessageElemInt(871), packet.NewMessageElemInt(2)}},
		{7600, 28002, packet.Message{packet.NewMessageElemInt(119), packet.NewMessageElemInt(13), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7602, 37011, packet.Message{packet.NewMessageElemInt(874), packet.NewMessageElemShort(52358), packet.NewMessageElemByte(2), packet.NewMessageElemByte(0), packet.NewMessageElemFloat(0), packet.NewMessageElemFloat(1)}},
		{7602, 28002, packet.Message{packet.NewMessageElemInt(279), packet.NewMessageElemInt(13), packet.NewMessageElemByte(0), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{193810, 37011, packet.Message{packet.NewMessageElemInt(966), packet.NewMessageElemInt(3), packet.NewMessageElemLong(1), packet.NewMessageElemFloat(0), packet.NewMessageElemFloat(1)}},
	}
	for _, tc := range cases {
		p := &eventPublisher{ctx: context.Background(), entityCache: entityCache{900: {EntityInfo: &packet.EntityInfo{Id: 900, RaceId: tc.race}}}, lastSentEventAt: time.Now()}
		p.publishBossSkillPacket(&packet.GamePacket{Id: 900, Op: tc.op, At: time.UnixMilli(100000), Msg: tc.msg})
		if len(p.pendingEvents) != 0 {
			t.Fatalf("completion or ambiguous phase fired: race %d", tc.race)
		}
	}
}

func TestVertragChargeUsesFirstStartup(t *testing.T) {
	p := newSkillTestPublisher()
	p.lastSentEventAt = time.Now()
	p.entityCache[900] = &entityInfoExtend{EntityInfo: &packet.EntityInfo{Id: 900, RaceId: 7601}}
	early := &packet.GamePacket{Id: 900, Op: 37011, At: time.UnixMilli(100000), Msg: packet.Message{
		packet.NewMessageElemInt(871), packet.NewMessageElemInt(1),
	}}
	pose := &packet.GamePacket{Id: 900, Op: 28002, At: time.UnixMilli(101000), Msg: packet.Message{
		packet.NewMessageElemInt(119), packet.NewMessageElemInt(0), packet.NewMessageElemByte(0),
		packet.NewMessageElemShort(0), packet.NewMessageElemShort(0),
	}}
	p.publishBossSkillPacket(early)
	p.publishBossSkillPacket(pose)
	pose.At = time.UnixMilli(101900)
	p.publishBossSkillCast(pose, 900, 52306, 1, false)
	pose.At = time.UnixMilli(104500)
	p.publishBossSkillPacket(pose)
	pose.At = time.UnixMilli(105350)
	p.publishBossSkillCast(pose, 900, 52306, 2, false)
	if len(p.pendingEvents) != 2 {
		t.Fatalf("want one warning per charge, got %d", len(p.pendingEvents))
	}
	for i, at := range []int64{100000, 104500} {
		cast := p.pendingEvents[i].(*event.EventBossSkillCast)
		if cast.SkillId != 52306 || cast.AtMs != at {
			t.Fatalf("charge missed its earliest signal: %+v", cast)
		}
	}
}

func TestAdditionalBossSkillStartupLayouts(t *testing.T) {
	cases := []struct {
		race  uint32
		skill uint16
		op    packet.OpCode
		msg   packet.Message
	}{
		{7600, 52300, 37011, packet.Message{packet.NewMessageElemInt(869), packet.NewMessageElemInt(1), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemInt(1200), packet.NewMessageElemInt(500)}},
		{7600, 52301, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(4), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7600, 52302, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(6), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7600, 52305, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(9), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7600, 52305, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(10), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7600, 52305, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(11), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7600, 52305, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(12), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7600, 52306, 37011, packet.Message{packet.NewMessageElemInt(871), packet.NewMessageElemInt(1)}},
		{7601, 52300, 37011, packet.Message{packet.NewMessageElemInt(869), packet.NewMessageElemInt(1), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemInt(1200), packet.NewMessageElemInt(183)}},
		{7601, 52301, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(4), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7601, 52302, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(6), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7601, 52304, 37011, packet.Message{packet.NewMessageElemInt(867), packet.NewMessageElemInt(1)}},
		{7601, 52305, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(9), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7601, 52305, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(10), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7601, 52305, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(11), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7601, 52305, 28002, packet.Message{packet.NewMessageElemInt(277), packet.NewMessageElemInt(12), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7601, 52306, 37011, packet.Message{packet.NewMessageElemInt(871), packet.NewMessageElemInt(1)}},
		{7600, 52306, 28002, packet.Message{packet.NewMessageElemInt(119), packet.NewMessageElemInt(0), packet.NewMessageElemByte(0), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7601, 52306, 28002, packet.Message{packet.NewMessageElemInt(119), packet.NewMessageElemInt(0), packet.NewMessageElemByte(0), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7602, 52351, 28002, packet.Message{packet.NewMessageElemInt(279), packet.NewMessageElemInt(4), packet.NewMessageElemByte(0), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7602, 52352, 28002, packet.Message{packet.NewMessageElemInt(279), packet.NewMessageElemInt(5), packet.NewMessageElemByte(0), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7602, 52353, 28002, packet.Message{packet.NewMessageElemInt(279), packet.NewMessageElemInt(6), packet.NewMessageElemByte(0), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7602, 52354, 28002, packet.Message{packet.NewMessageElemInt(279), packet.NewMessageElemInt(7), packet.NewMessageElemByte(0), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7602, 52355, 28002, packet.Message{packet.NewMessageElemInt(279), packet.NewMessageElemInt(8), packet.NewMessageElemByte(0), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{7602, 52358, 37011, packet.Message{packet.NewMessageElemInt(874), packet.NewMessageElemShort(52358), packet.NewMessageElemByte(1), packet.NewMessageElemByte(0)}},
		{7602, 52359, 37011, packet.Message{packet.NewMessageElemInt(874), packet.NewMessageElemShort(52359), packet.NewMessageElemByte(0), packet.NewMessageElemByte(1), packet.NewMessageElemByte(0), packet.NewMessageElemByte(0), packet.NewMessageElemByte(1), packet.NewMessageElemInt(150), packet.NewMessageElemInt(800), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5)}},
		{7603, 52403, 37011, packet.Message{packet.NewMessageElemInt(895), packet.NewMessageElemInt(0), packet.NewMessageElemInt(1000), packet.NewMessageElemFloat(123.5), packet.NewMessageElemShort(6), packet.NewMessageElemFloat(123.5)}},
		{7603, 52406, 37011, packet.Message{packet.NewMessageElemInt(897), packet.NewMessageElemInt(0), packet.NewMessageElemByte(1), packet.NewMessageElemByte(1), packet.NewMessageElemByte(0), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemInt(500)}},
		{7615, 52403, 37011, packet.Message{packet.NewMessageElemInt(895), packet.NewMessageElemInt(0), packet.NewMessageElemInt(1000), packet.NewMessageElemFloat(123.5), packet.NewMessageElemShort(8), packet.NewMessageElemFloat(123.5)}},
		{7615, 52403, 37011, packet.Message{packet.NewMessageElemInt(896), packet.NewMessageElemInt(0), packet.NewMessageElemInt(1000), packet.NewMessageElemFloat(123.5), packet.NewMessageElemShort(8), packet.NewMessageElemFloat(123.5)}},
		{7615, 52406, 37011, packet.Message{packet.NewMessageElemInt(897), packet.NewMessageElemInt(0), packet.NewMessageElemByte(1), packet.NewMessageElemByte(1), packet.NewMessageElemByte(0), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemInt(500)}},
		{7615, 52406, 37011, packet.Message{packet.NewMessageElemInt(898), packet.NewMessageElemInt(0), packet.NewMessageElemByte(1), packet.NewMessageElemByte(1), packet.NewMessageElemByte(0), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemInt(500)}},
		{193809, 52153, 28002, packet.Message{packet.NewMessageElemInt(240), packet.NewMessageElemInt(2), packet.NewMessageElemByte(0), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{193809, 52154, 28002, packet.Message{packet.NewMessageElemInt(240), packet.NewMessageElemInt(5), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{193809, 52155, 28002, packet.Message{packet.NewMessageElemInt(240), packet.NewMessageElemInt(7), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{193809, 52156, 28002, packet.Message{packet.NewMessageElemInt(240), packet.NewMessageElemInt(10), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}},
		{193810, 52418, 37011, packet.Message{packet.NewMessageElemInt(966), packet.NewMessageElemInt(2), packet.NewMessageElemLong(12345), packet.NewMessageElemInt(1000), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemLong(12345), packet.NewMessageElemInt(700)}},
		{193810, 52418, 37011, packet.Message{packet.NewMessageElemInt(967), packet.NewMessageElemInt(2), packet.NewMessageElemLong(12345), packet.NewMessageElemInt(1000), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemFloat(123.5), packet.NewMessageElemLong(12345), packet.NewMessageElemInt(700)}},
	}
	for _, tc := range cases {
		p := &eventPublisher{ctx: context.Background(), entityCache: entityCache{900: {EntityInfo: &packet.EntityInfo{Id: 900, RaceId: tc.race}}}, lastSentEventAt: time.Now()}
		raw := &packet.GamePacket{Id: 900, Op: tc.op, At: time.UnixMilli(100000), Msg: tc.msg}
		p.publishBossSkillPacket(raw)
		if len(p.pendingEvents) != 1 {
			t.Fatalf("race %d skill %d: missing startup", tc.race, tc.skill)
		}
		cast := p.pendingEvents[0].(*event.EventBossSkillCast)
		if cast.SkillId != tc.skill || cast.AtMs != 100000 {
			t.Fatalf("wrong cast: %+v", cast)
		}
		raw.At = time.UnixMilli(100100)
		p.publishBossSkillPacket(raw)
		if len(p.pendingEvents) != 1 {
			t.Fatal("duplicate startup")
		}
		for i := range tc.msg {
			malformed := *raw
			malformed.Msg = append(packet.Message(nil), tc.msg...)
			malformed.Msg[i] = nil
			if _, ok := p.additionalBossSkillStartup(&malformed); ok {
				t.Fatalf("nil field %d accepted for %d", i, tc.skill)
			}
			malformed.Msg[i] = packet.NewMessageElemString(tc.msg[i].String())
			if _, ok := p.additionalBossSkillStartup(&malformed); ok {
				t.Fatalf("string field %d accepted for %d", i, tc.skill)
			}
		}
		for _, race := range []uint32{10001, 7604, 7616, 0} {
			p.entityCache[900].RaceId = race
			if _, ok := p.additionalBossSkillStartup(raw); ok {
				t.Fatalf("wrong entity %d accepted", race)
			}
		}
		delete(p.entityCache, 900)
		if _, ok := p.additionalBossSkillStartup(raw); ok {
			t.Fatal("unknown entity accepted")
		}
	}
}
