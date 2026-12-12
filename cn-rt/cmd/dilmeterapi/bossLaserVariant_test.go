package main

import (
	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
	"testing"
	"time"
)

func laserDeployment(at int64, id uint64, effectID uint32, flag uint8) *packet.GamePacket {
	return &packet.GamePacket{Id: id, At: time.UnixMilli(at), Op: 37011, Msg: packet.Message{
		packet.NewMessageElemInt(effectID), packet.NewMessageElemInt(0), packet.NewMessageElemLong(999),
		packet.NewMessageElemInt(5000), packet.NewMessageElemInt(2106), packet.NewMessageElemByte(flag),
		packet.NewMessageElemInt(1000),
	}}
}
func TestBossLaserDeploymentVariantsAndDedup(t *testing.T) {
	p := newSkillTestPublisher()
	p.lastSentEventAt = time.Now()
	p.entityCache[1] = &entityInfoExtend{EntityInfo: &packet.EntityInfo{Id: 1, RaceId: 7615}}
	for id := uint64(2); id < 7; id++ {
		p.entityCache[id] = &entityInfoExtend{EntityInfo: &packet.EntityInfo{Id: id, RaceId: uint32(7614 + id), OwnerId: 1}}
	}
	for i, effectID := range []uint32{893, 894} {
		for flag := uint8(0); flag <= 1; flag++ {
			at := int64(100000) + int64(i*2+int(flag))*10000
			for id := uint64(2); id < 7; id++ {
				p.publishBossLaserPacket(laserDeployment(at, id, effectID, flag))
				generic := divineSwordDeployPacket(time.UnixMilli(at+10), id)
				if effectID == 894 {
					generic.Op = 45042
				}
				p.publishBossLaserPacket(generic)
			}
		}
	}
	if len(p.pendingEvents) != 4 {
		t.Fatalf("one event per cast: %d", len(p.pendingEvents))
	}
	for i, e := range p.pendingEvents {
		a := e.(*event.EventSkillAction)
		if a.BossLaserHits != uint8(i%2+1) || a.SkillId != 52401 || a.AtMs != 100000+int64(i)*10000 || a.IsFallback {
			t.Fatalf("bad variant: %+v", a)
		}
	}
	for _, mutate := range []func(*packet.GamePacket){
		func(p *packet.GamePacket) { p.Msg[0] = packet.NewMessageElemInt(895) },
		func(p *packet.GamePacket) { p.Msg[1] = packet.NewMessageElemInt(1) },
		func(p *packet.GamePacket) { p.Msg[5] = packet.NewMessageElemByte(2) },
		func(p *packet.GamePacket) { p.Msg[5] = packet.NewMessageElemInt(1) },
		func(p *packet.GamePacket) { p.Msg = p.Msg[:4] },
		func(p *packet.GamePacket) { p.Id = 8 },
	} {
		v := laserDeployment(140000, 2, 894, 1)
		mutate(v)
		p.publishBossLaserPacket(v)
	}
	p.entityCache[1].RaceId = 7603
	p.publishBossLaserPacket(laserDeployment(150000, 2, 894, 1))
	if len(p.pendingEvents) != 4 {
		t.Fatal("unverified effect/color/owner was accepted")
	}
}

func TestBossLaserCurrentGenericSignal(t *testing.T) {
	p := newSkillTestPublisher()
	p.lastSentEventAt = time.Now()
	p.entityCache[1] = &entityInfoExtend{EntityInfo: &packet.EntityInfo{Id: 1, RaceId: 7615}}
	p.entityCache[2] = &entityInfoExtend{EntityInfo: &packet.EntityInfo{Id: 2, RaceId: 7616, OwnerId: 1}}
	wire := divineSwordDeployPacket(time.UnixMilli(100000), 2)
	wire.Op = 45042

	wire.Msg[0] = packet.NewMessageElemShort(52402)
	p.publishBossLaserPacket(wire)
	wire.Msg[0] = packet.NewMessageElemShort(52401)
	wire.Msg[1] = packet.NewMessageElemByte(1)
	p.publishBossLaserPacket(wire)
	wire.Msg[1] = packet.NewMessageElemByte(0)
	msg := wire.Msg
	wire.Msg = msg[:2]
	p.publishBossLaserPacket(wire)
	wire.Msg = msg
	wire.At = time.UnixMilli(101000)
	p.publishBossLaserPacket(wire)

	if len(p.pendingEvents) != 1 {
		t.Fatalf("generic current signal produced %d actions, want one", len(p.pendingEvents))
	}
	got := p.pendingEvents[0].(*event.EventSkillAction)
	if got.SkillId != 52401 || got.BossLaserHits != 0 || got.AtMs != 101000 || got.IsFallback {
		t.Fatalf("generic signal must trigger a beam with unknown color: %+v", got)
	}
}

func TestBossLaserRuntimeKeepsSecondHitAndUsesVariantSound(t *testing.T) {
	var sounds []nativeReminderSoundRequest
	r := newNativeReminderRuntimeForTest(nativeReminderSettings{BossMechanics: nativeBossMechanicSettings{Volume: 66, Rules: map[string]nativeBossMechanicRule{"miel-laser": {Key: "miel-laser", BossRaceIDs: []uint32{7615}, TriggerRaceIDs: []uint32{7616}, Trigger: "skill-action", SkillID: 52401, Enabled: true, CountdownSeconds: 5, ShowCountdown: true, SoundMode: "dedicated"}}}}, &sounds)
	r.entities["1"] = &nativeReminderEntity{ID: "1", RaceID: 7615, Active: true}
	r.entities["2"] = &nativeReminderEntity{ID: "2", RaceID: 7616, OwnerID: "1", Active: true}
	r.observeBossMechanic(&event.EventSkillAction{EventBase: event.EventBase{Id: "2", At: 100}, AtMs: 100000, SkillId: 52401, SourceId: "2", BossLaserHits: 2})
	r.observeBossMechanic(&event.EventSkillAction{EventBase: event.EventBase{Id: "2", At: 100}, AtMs: 100010, SkillId: 52401, SourceId: "2"})
	s := r.bossMechanics["miel-laser"]
	if s.EndsAtMs != 105800 || s.LaserFirstAtMs != 105000 || len(sounds) != 1 || sounds[0].Kind != "boss-miel-laser-2" {
		t.Fatalf("state=%+v sounds=%+v", s, sounds)
	}
	item := nativeBossMechanicOverlayItem{Key: "miel-laser", LaserHits: 2, LaserFirstAtMs: s.LaserFirstAtMs, StartedAtMs: s.StartedAtMs, EndsAtMs: s.EndsAtMs}
	applyMielLaserOverlay(&item, 104000)
	if item.Name != "神剑·蓝光两次" || item.EndsAtMs != 105000 {
		t.Fatal(item)
	}
	applyMielLaserOverlay(&item, 105100)
	if item.Name != "蓝光·再躲一次" || item.EndsAtMs != 105800 || item.StartedAtMs != 105000 {
		t.Fatal(item)
	}
}
