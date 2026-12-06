package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

func mielStartupTestPacket(skill uint16, at int64) *packet.GamePacket {
	p := &packet.GamePacket{Id: 900, At: time.UnixMilli(at)}
	if skill == 52402 {
		p.Op = 28002
		p.Msg = packet.Message{packet.NewMessageElemInt(280), packet.NewMessageElemInt(4), packet.NewMessageElemByte(1), packet.NewMessageElemShort(0), packet.NewMessageElemShort(0)}
	} else {
		p.Op = 37011
		p.Msg = packet.Message{packet.NewMessageElemInt(891), packet.NewMessageElemInt(1), packet.NewMessageElemFloat(25000), packet.NewMessageElemFloat(37000), packet.NewMessageElemInt(1500), packet.NewMessageElemInt(300), packet.NewMessageElemInt(1000), packet.NewMessageElemFloat(800), packet.NewMessageElemFloat(1600)}
	}
	return p
}

func TestMielSkillStartupBeforeImpact(t *testing.T) {
	for _, race := range []uint32{7603, 7615} {
		for _, skill := range []uint16{52402, 52404} {
			publisher := &eventPublisher{ctx: context.Background(), entityCache: entityCache{900: {EntityInfo: &packet.EntityInfo{Id: 900, RaceId: race}}}, lastSentEventAt: time.Now()}
			p := mielStartupTestPacket(skill, 100000)
			publisher.publishBossSkillPacket(p)
			if len(publisher.pendingEvents) != 1 {
				t.Fatalf("race %d skill %d: startup did not fire before any combat record", race, skill)
			}
			cast := publisher.pendingEvents[0].(*event.EventBossSkillCast)
			if cast.Id != "900" || cast.SkillId != skill || cast.AtMs != 100000 {
				t.Fatalf("wrong startup event: %+v", cast)
			}
			key := fmt.Sprintf("boss-skill:miel:%d", skill)
			if race == 7615 {
				key = fmt.Sprintf("boss-skill:miel-remorse:%d", skill)
			}
			sounds := []nativeReminderSoundRequest{}
			runtime := newNativeReminderRuntimeForTest(nativeReminderSettings{BossMechanics: nativeBossMechanicSettings{Volume: 43, ScalePercent: 100, SkillRules: map[string]nativeBossSkillRule{key: {Enabled: true, Show: true, Delays: []float64{0, 1}, Sound: nativeBossSkillSound{Kind: "electronic"}}}}}, &sounds)
			runtime.onEvent(liveTestAppear("900", "米耶尔", race, 99))
			runtime.onEvent(cast)
			runtime.evaluateBossSkillReminders(time.UnixMilli(100000))
			if len(sounds) != 1 || len(runtime.bossSkillOverlays()) != 1 {
				t.Fatal("zero-delay reminder waited for impact instead of startup")
			}
			runtime.evaluateBossSkillReminders(time.UnixMilli(100999))
			if len(sounds) != 1 {
				t.Fatal("later stage fired early")
			}
			runtime.evaluateBossSkillReminders(time.UnixMilli(101000))
			if len(sounds) != 2 {
				t.Fatal("later stage was not timed from startup")
			}
			// Retransmission, landing/end phase, and the subsequent impact
			// must not start another schedule or move the original start.
			p.At = time.UnixMilli(100020)
			publisher.publishBossSkillPacket(p)
			p.At = time.UnixMilli(102500)
			publisher.publishBossSkillCombat(p, &packet.CombatActionPackPacket{CombatActionId: 1, SubPackets: []*packet.CombatActionPacket{{EntityId: 900, SkillId: skill, Type: packet.CombatActionTypeSkillActive}}})
			if len(publisher.pendingEvents) != 1 {
				t.Fatal("one cast restarted at confirmation")
			}
			p.At = time.UnixMilli(105000)
			publisher.publishBossSkillPacket(p)
			if len(publisher.pendingEvents) != 2 {
				t.Fatal("next startup was suppressed by earlier cast")
			}
			// If a later startup was not captured, retain the execution fallback.
			p.At = time.UnixMilli(115000)
			publisher.publishBossSkillCast(p, 900, skill, 2, false)
			if len(publisher.pendingEvents) != 3 {
				t.Fatal("missing startup muted a later execution fallback")
			}
		}
	}
}

func TestMielStartupRejectsOtherActionsAndEntities(t *testing.T) {
	mutations := []func(*packet.GamePacket){
		func(p *packet.GamePacket) { p.Op++ },
		func(p *packet.GamePacket) { p.Msg = p.Msg[:2] },
		func(p *packet.GamePacket) { p.Msg[0] = nil },
		func(p *packet.GamePacket) { p.Msg[0] = packet.NewMessageElemString(p.Msg[0].String()) },
		func(p *packet.GamePacket) { p.Msg = append(p.Msg, packet.NewMessageElemByte(0)) },
		func(p *packet.GamePacket) { p.Msg[1] = packet.NewMessageElemInt(3) }, // landing, not wind-up
	}
	for _, skill := range []uint16{52402, 52404} {
		publisher := &eventPublisher{entityCache: entityCache{900: {EntityInfo: &packet.EntityInfo{Id: 900, RaceId: 7615}}}}
		for _, mutate := range mutations {
			p := mielStartupTestPacket(skill, 100000)
			mutate(p)
			if _, ok := publisher.mielSkillStartup(p); ok {
				t.Fatalf("skill %d: malformed/unrelated payload accepted", skill)
			}
		}
		for _, race := range []uint32{10001, 7602, 7604, 7616, 0} {
			publisher.entityCache[900].RaceId = race
			if _, ok := publisher.mielSkillStartup(mielStartupTestPacket(skill, 100000)); ok {
				t.Fatalf("startup accepted non-boss race %d", race)
			}
		}
		delete(publisher.entityCache, 900)
		if _, ok := publisher.mielSkillStartup(mielStartupTestPacket(skill, 100000)); ok {
			t.Fatal("unknown entity accepted")
		}
	}
	publisher := &eventPublisher{ctx: context.Background(), entityCache: entityCache{900: {EntityInfo: &packet.EntityInfo{Id: 900, RaceId: 7615}}}, lastSentEventAt: time.Now()}
	p := mielStartupTestPacket(52402, 100000)
	p.Msg[2] = packet.NewMessageElemByte(0)
	publisher.publishBossSkillPacket(p)
	publisher.publishBossOrbCountdownSignal(p)
	p.Msg[1], p.Msg[2] = packet.NewMessageElemInt(5), packet.NewMessageElemByte(1)
	publisher.publishBossSkillPacket(p)
	publisher.publishBossOrbCountdownSignal(p)
	if len(publisher.pendingEvents) != 1 {
		t.Fatal("orb pair lost or emitted an actual Divine Spear cast")
	}
	if orb, ok := publisher.pendingEvents[0].(*event.EventSkillAction); !ok || !orb.IsFallback {
		t.Fatal("orb pair confused with Divine Spear")
	}
}
