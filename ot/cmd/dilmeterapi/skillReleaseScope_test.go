package main

import (
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

func TestReleaseIsolationBySourceSkillAndPacket(t *testing.T) {
	p := newSkillTestPublisher()
	p.localEntityId, p.lastSentEventAt = 100, time.Now()
	p.entityCache[101] = &entityInfoExtend{EntityInfo: &packet.EntityInfo{Id: 101, OwnerId: 100}}
	p.entityCache[200] = &entityInfoExtend{EntityInfo: &packet.EntityInfo{Id: 200, RaceId: 7602}}
	send := func(source uint64, at int64, skill uint16, value packet.IMessageElem, want bool) {
		t.Helper()
		before := len(p.pendingEvents)
		err := p.publishSkillExecutePacket(&packet.GamePacket{Op: packet.OpcodeSkillExecute, Id: source, At: time.UnixMilli(at), Msg: packet.Message{packet.NewMessageElemShort(skill), value, packet.NewMessageElemInt(0), packet.NewMessageElemInt(1)}})
		if err != nil || (len(p.pendingEvents) > before) != want {
			t.Fatalf("source %d skill %d at %d want release=%v err=%v", source, skill, at, want, err)
		}
		if want {
			a := p.pendingEvents[before].(*event.EventSkillAction)
			if !a.IsLocal || a.IsFallback || a.SkillId != skill || a.AtMs != at {
				t.Fatalf("bad release: %#v", a)
			}
		}
	}
	boss := packet.NewMessageElemLong(200)
	self := packet.NewMessageElemLong(100)
	send(100, 10000, 27200, boss, true)
	send(100, 10006, 27200, boss, false)
	send(100, 10006, 27205, boss, true)
	send(100, 10006, 30008, self, true)
	send(100, 10006, 58011, self, true)
	send(100, 10006, 46004, boss, true)
	send(100, 10006, 27205, self, true)
	send(101, 10006, 27205, boss, true)
	send(100, 40000, 27205, boss, true)
	send(100, 41000, 27205, boss, true)
	if !p.acceptCombatAction(100, 20018, 77) || p.acceptCombatAction(100, 20018, 77) || !p.acceptCombatAction(101, 20018, 77) || !p.acceptCombatAction(100, 20019, 77) {
		t.Fatal("combat ID scope")
	}
	send(100, 42000, 20018, packet.NewMessageElemInt(77), true)
	send(100, 45000, 20018, packet.NewMessageElemInt(77), false)
	// Two distinct 64-bit tokens that fold to the same 32-bit value.
	send(100, 60000, 35024, packet.NewMessageElemLong(1<<32|3), true)
	send(100, 60001, 35024, packet.NewMessageElemLong(2<<32), true)
	send(100, 60002, 35024, packet.NewMessageElemLong(1<<32|3), false)
}

func TestCooldownFastConfirmedRecastAndStaleDelivery(t *testing.T) {
	var sounds []nativeReminderSoundRequest
	rules := map[uint16]nativeSkillCooldownRule{}
	for _, id := range []uint16{30102, 58014} {
		rules[id] = nativeSkillCooldownRule{SkillID: id, Enabled: true, CooldownSeconds: 1}
	}
	r := newNativeReminderRuntimeForTest(nativeReminderSettings{SkillCooldowns: nativeSkillCooldownSettings{Rules: rules}}, &sounds)
	for _, id := range []uint16{30102, 58014} {
		r.observeSkillCooldown(id, 100000, false)
		r.observeSkillCooldown(id, 101030, true)
		if r.skillCooldowns[id].Generation != 1 {
			t.Fatal("same-cast hit restarted timer")
		}
		r.observeSkillCooldown(id, 101030, false)
		r.observeSkillCooldown(id, 98000, false)
	}
	if state := r.skillCooldowns[30102]; state.Generation != 2 || state.ReadyAtMs != 102030 {
		t.Fatalf("fast recast: %+v", state)
	}
	if state := r.skillCooldowns[58014]; state.Generation != 1 || state.ReadyAtMs != 101000 {
		t.Fatalf("technique double count: %+v", state)
	}
}
