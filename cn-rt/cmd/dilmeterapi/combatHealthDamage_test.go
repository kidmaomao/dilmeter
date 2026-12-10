package main

import (
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

func TestCombatHealthHitAttribution(t *testing.T) {
	const target = uint64(1)
	now := time.Unix(100, 0)
	hp := func(value float64) []packet.StatUpdateEntry {
		return []packet.StatUpdateEntry{{StatId: combatHealthStatID, Value: value}}
	}

	t.Run("consume only the matching target HP update", func(t *testing.T) {
		var publisher eventPublisher
		publisher.filterChangedStats(target, hp(1000))
		damage := &event.EventDamage{SkillId: 59009, IsCritical: true, FromHealthDelta: true}
		publisher.trackHealthHit(target, now, damage)
		if got := publisher.resolveHealthHit(target+1, now, hp(700)); got != nil {
			t.Fatalf("credited another target's HP loss: %+v", got)
		}
		if got := publisher.resolveHealthHit(target, now, []packet.StatUpdateEntry{{StatId: 32, Value: 700}}); got != nil {
			t.Fatalf("credited MP loss: %+v", got)
		}
		if got := publisher.resolveHealthHit(target, now.Add(time.Millisecond), hp(700)); got != damage || got.Damage != 300 {
			t.Fatalf("expected the original hit with 300 damage, got %+v", got)
		}
		if got := publisher.resolveHealthHit(target, now, hp(700)); got != nil {
			t.Fatalf("credited a duplicate HP update: %+v", got)
		}
	})

	for _, tc := range []struct {
		name    string
		noHP    bool
		delayed bool
		overlap bool
		stale   bool
		hp      float64
	}{
		{name: "no prior HP", noHP: true, hp: 700},
		{name: "overlapping delayed damage", delayed: true, hp: 700},
		{name: "multiple hits", overlap: true, hp: 700},
		{name: "expired hit", stale: true, hp: 700},
		{name: "healing", hp: 1200},
		{name: "no HP loss", hp: 1000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var publisher eventPublisher
			if !tc.noHP {
				publisher.filterChangedStats(target, hp(1000))
			}
			if tc.delayed {
				publisher.trackHealthHit(target, now, nil)
			}
			if tc.overlap {
				publisher.trackHealthHit(target, now, &event.EventDamage{})
			}
			publisher.trackHealthHit(target, now, &event.EventDamage{})
			updateAt := now
			if tc.stale {
				updateAt = now.Add(healthHitWindow + time.Millisecond)
			}
			if got := publisher.resolveHealthHit(target, updateAt, hp(tc.hp)); got != nil {
				t.Fatalf("unexpected attribution: %+v", got)
			}
		})
	}
}

// Use the local CN capture supplied for the December 9 format change.
