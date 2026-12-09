package main

import (
	"math"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

const (
	combatHealthStatID = 28
	healthHitWindow    = 100 * time.Millisecond
)

type pendingHealthHit struct {
	at     time.Time
	damage *event.EventDamage
}

// trackHealthHit pairs a V2 hit with the next HP update for its target. A nil
// damage records another possible source of HP loss, including delayed damage
// that already has its own event. Multiple sources make attribution ambiguous.
func (t *eventPublisher) trackHealthHit(target uint64, at time.Time, damage *event.EventDamage) {
	if target == 0 {
		return
	}
	t.Lock()
	defer t.Unlock()

	if t.pendingHealthHits == nil {
		t.pendingHealthHits = make(map[uint64]pendingHealthHit)
	}
	if at.Sub(t.healthHitsPrunedAt) >= time.Second {
		for id, hit := range t.pendingHealthHits {
			if at.Sub(hit.at) > healthHitWindow {
				delete(t.pendingHealthHits, id)
			}
		}
		t.healthHitsPrunedAt = at
	}

	if previous, exists := t.pendingHealthHits[target]; exists && at.Sub(previous.at).Abs() <= healthHitWindow {
		damage = nil
	}
	t.pendingHealthHits[target] = pendingHealthHit{at: at, damage: damage}
}

func (t *eventPublisher) resolveHealthHit(target uint64, at time.Time, stats []packet.StatUpdateEntry) *event.EventDamage {
	t.Lock()
	defer t.Unlock()

	hit, exists := t.pendingHealthHits[target]
	if !exists {
		return nil
	}
	if at.Sub(hit.at).Abs() > healthHitWindow {
		delete(t.pendingHealthHits, target)
		return nil
	}

	for _, stat := range stats {
		if stat.StatId != combatHealthStatID {
			continue
		}
		delete(t.pendingHealthHits, target)
		previous, known := t.statCache[target][combatHealthStatID]
		loss := previous - stat.Value
		if hit.damage != nil && known && previous > 0 && loss > 0 && loss <= math.MaxFloat32 {
			hit.damage.Damage = float32(loss)
			return hit.damage
		}
		return nil
	}
	return nil
}
