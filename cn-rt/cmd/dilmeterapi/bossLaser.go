package main

import (
	"gitlab.com/prilus/mabidilmeter/lib/packet"
	"time"
)

// December 2: 47 one-hit and 22 two-hit casts. Second hits followed by
// 779–823 ms. Do not infer a color from a damage packet or the generic AFF0.
const mielLaserSecondHitMs int64 = 800

func (t *eventPublisher) publishBossLaserDeployment(p *packet.GamePacket) {
	if p == nil || p.Op != 37011 || len(p.Msg) != 7 {
		return
	}
	types := []packet.MessageElemType{packet.MessageElemTypeInt, packet.MessageElemTypeInt, packet.MessageElemTypeLong, packet.MessageElemTypeInt, packet.MessageElemTypeInt, packet.MessageElemTypeByte, packet.MessageElemTypeInt}
	for i, typ := range types {
		if p.Msg[i] == nil || p.Msg[i].Type() != typ {
			return
		}
	}
	if p.Msg[0].Data().(uint32) != 893 || p.Msg[1].Data().(uint32) != 0 || p.Msg[2].Data().(uint64) == 0 || p.Msg[3].Data().(uint32) != 5000 || p.Msg[4].Data().(uint32) != 2106 || p.Msg[5].Data().(uint8) > 1 || p.Msg[6].Data().(uint32) != 1000 {
		return
	}
	source := t.entityCache[p.Id]
	if source == nil || source.EntityInfo == nil || source.RaceId < 7616 || source.RaceId > 7620 {
		return
	}
	boss := t.entityCache[resolveEntityOwner(p.Id, t.entityCache)]
	if boss == nil || boss.EntityInfo == nil || boss.RaceId != 7615 {
		return
	}
	t.publishBossSkillActionEvidence(p, 52401, 250*time.Millisecond, false, p.Msg[5].Data().(uint8)+1)
}

func applyMielLaserOverlay(item *nativeBossMechanicOverlayItem, nowMs int64) {
	if item.Key != "miel-laser" || item.LaserFirstAtMs == 0 {
		return
	}
	if item.LaserHits == 1 {
		item.Name = "神剑·黄光一次"
		return
	}
	if item.LaserHits != 2 {
		return
	}
	if nowMs < item.LaserFirstAtMs {
		item.Name = "神剑·蓝光两次"
		item.EndsAtMs = item.LaserFirstAtMs
	} else {
		item.Name = "蓝光·再躲一次"
		item.StartedAtMs = item.LaserFirstAtMs
		item.EndsAtMs = item.LaserFirstAtMs + mielLaserSecondHitMs
	}
}
