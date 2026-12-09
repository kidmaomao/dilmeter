package main

import (
	"context"
	"os"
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
func TestReplayDecember9CombatDamage(t *testing.T) {
	file := os.Getenv("DILMETER_DEC09_DAMAGE_PCAP")
	if file == "" {
		t.Skip("set DILMETER_DEC09_DAMAGE_PCAP to the December 9 capture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	reader, err := packet.NewGameServerPacketReader(&packet.GameServerPacketReaderOpt{
		Ctx: ctx, LogDir: t.TempDir(), DisableCaptureLog: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	publisher := newEventPublisher(ctx, reader)
	events := make(chan []event.IEvent, 1000)
	publisher.addClient(ctx, events)
	if err := reader.OpenFile(file); err != nil {
		t.Fatal(err)
	}

	var ordinaryCount, delayedCount, multiHitActions int
	var ordinaryTotal, delayedTotal float64
	var targetID, localID string
	idle := time.NewTimer(8 * time.Second)
	defer idle.Stop()
	for {
		select {
		case batch := <-events:
			for _, e := range batch {
				switch v := e.(type) {
				case *event.EventLocalEntity:
					if v.Reliable {
						localID = v.Id
					}
				case *event.EventDamage:
					if targetID == "" {
						targetID = v.TargetId
					}
					if v.TargetId != targetID || v.Id == "" || v.Id == "0" || v.Damage <= 0 {
						t.Fatalf("unexpected damage attribution or amount: %+v", v)
					}
					if v.IsDelayed {
						if v.FromHealthDelta || (v.SkillId != 58009 && v.SkillId != 58101) {
							t.Fatalf("unexpected delayed damage: %+v", v)
						}
						delayedCount++
						delayedTotal += float64(v.Damage)
						continue
					}
					if !v.FromHealthDelta {
						t.Fatalf("an encrypted hit was emitted as raw damage: %+v", v)
					}
					if v.SkillId == 59009 {
						if v.Id != localID {
							t.Fatalf("local skill credited to a different attacker: %+v", v)
						}
						multiHitActions++
					}
					ordinaryCount++
					ordinaryTotal += float64(v.Damage)
				}
			}
			if ordinaryCount+delayedCount > 0 {
				idle.Reset(time.Second)
			}
		case <-idle.C:
			if ordinaryCount != 22 || ordinaryTotal != 4_032_936 || multiHitActions != 4 {
				t.Errorf("ordinary hits=%d, HP loss=%.0f, skill 59009 actions=%d", ordinaryCount, ordinaryTotal, multiHitActions)
			}
			if delayedCount != 3 || delayedTotal != 533_844 {
				t.Errorf("delayed hits=%d, raw damage=%.0f", delayedCount, delayedTotal)
			}
			return
		case <-ctx.Done():
			t.Fatal("December 9 replay timed out")
		}
	}
}
