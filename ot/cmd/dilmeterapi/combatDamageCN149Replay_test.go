package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"os"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

func TestReplayDecember9CombatDamage(t *testing.T) {
	file := os.Getenv("DILMETER_DEC09_DAMAGE_PCAP")
	if file == "" {
		t.Skip("set DILMETER_DEC09_DAMAGE_PCAP to the December 9 capture")
	}
	t.Run("raw", func(t *testing.T) {
		testDecember9CombatReplay(t, file, cn149DamageRaw, 4_032_932.0076293945)
	})
	t.Run("estimate", func(t *testing.T) {
		testDecember9CombatReplay(t, file, cn149DamageEstimate, 4_032_936)
	})
}

func testDecember9CombatReplay(t *testing.T, file string, mode cn149DamageMode, expectedTotal float64) {
	t.Helper()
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
	publisher.setCN149DamageMode(mode)
	events := make(chan []event.IEvent, 1000)
	publisher.addClient(ctx, events)
	if err := reader.OpenFile(file); err != nil {
		t.Fatal(err)
	}

	var ordinaryCount, delayedCount, multiHitActions int
	var ordinaryTotal, delayedTotal float64
	var targetID, localID string
	var ordinaryDamageBits []byte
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
					if v.FromHealthDelta != (mode == cn149DamageEstimate) {
						t.Fatal("a CN149 hit had the wrong source marker")
					}
					if v.SkillId == 59009 {
						if v.Id != localID {
							t.Fatalf("local skill credited to a different attacker: %+v", v)
						}
						multiHitActions++
					}
					ordinaryCount++
					ordinaryTotal += float64(v.Damage)
					ordinaryDamageBits = binary.LittleEndian.AppendUint32(ordinaryDamageBits, math.Float32bits(v.Damage))
				}
			}
			if ordinaryCount+delayedCount > 0 {
				idle.Reset(time.Second)
			}
		case <-idle.C:
			if ordinaryCount != 22 || ordinaryTotal != expectedTotal || multiHitActions != 4 {
				t.Errorf("ordinary hits=%d, decoded damage=%.8f, skill 59009 actions=%d", ordinaryCount, ordinaryTotal, multiHitActions)
			}
			// SHA-256 of the ordered float bits from the independent local PCAP decode.
			const expectedDamageBits = "41ef770b5eed3d289c6617d9cba7645cc5fad3945659f49a33c99808aae30f96"
			if got := sha256.Sum256(ordinaryDamageBits); mode == cn149DamageRaw && hex.EncodeToString(got[:]) != expectedDamageBits {
				t.Errorf("the 22 raw damage values do not match the packet values")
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
