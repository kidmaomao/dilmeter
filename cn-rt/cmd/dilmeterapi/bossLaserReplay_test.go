package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

func TestBossLaserDecemberCaptureReplay(t *testing.T) {
	path := os.Getenv("DILMETER_LASER_PACKETS")
	expectedPath := os.Getenv("DILMETER_LASER_EXPECTED")
	if path == "" || expectedPath == "" {
		t.Skip("private December 2 ray evidence")
	}
	b, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatal(err)
	}
	var expected []struct {
		Boss   uint64
		HitsAt []int64
		Signal struct{ At int64 }
	}
	if err = json.Unmarshal(b, &expected); err != nil {
		t.Fatal(err)
	}
	_, casts := replayBossLaserCapture(t, path)
	verified := 0
	for _, e := range expected {
		matches := 0
		for _, a := range casts {
			if a.AtMs == e.Signal.At {
				matches++
				if int(a.BossLaserHits) != len(e.HitsAt) {
					t.Fatalf("variant at %d: %d vs %d", a.AtMs, a.BossLaserHits, len(e.HitsAt))
				}
				if e.HitsAt[0]-a.AtMs < 4900 {
					t.Fatal("late detection")
				}
			}
		}
		if matches != 1 {
			t.Fatalf("expected one cast at %d, got %d", e.Signal.At, matches)
		}
		verified++
	}
	if verified != 69 {
		t.Fatal(verified)
	}
	counts := map[uint8]int{}
	for _, a := range casts {
		counts[a.BossLaserHits]++
	}
	t.Logf("69 verified impacts; total startup counts (including interrupted casts)=%v", counts)
}
func replayBossLaserCapture(t *testing.T, path string) (int, []*event.EventSkillAction) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	ctx := context.Background()
	batches := make(chan []event.IEvent, 10000)
	publisher := &eventPublisher{ctx: ctx, entityCache: make(entityCache), clientMap: map[uint32]*eventClient{1: {ctx: ctx, ch: batches}}, lastSentEventAt: time.Now()}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 65536), 4<<20)
	casts := []*event.EventSkillAction{}
	packets := 0
	collect := func(events []event.IEvent) {
		for _, raw := range events {
			if cast, ok := raw.(*event.EventSkillAction); ok {
				casts = append(casts, cast)
			}
		}
	}
	for scanner.Scan() {
		var row struct {
			At  int64
			Id  uint64
			Op  packet.OpCode
			Msg []struct {
				T int
				V json.RawMessage
			}
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		if row.Op != packet.OpcodeEntityAppear && row.Op != packet.OpcodeEntitiesAppear && row.Op != packet.OpcodeCombatActionPack && row.Op != 28002 && row.Op != 37011 && row.Op != 45040 {
			continue
		}
		p := &packet.GamePacket{Id: row.Id, Op: row.Op, At: time.UnixMilli(row.At)}
		for _, value := range row.Msg {
			var element packet.IMessageElem
			switch value.T {
			case 1:
				n, _ := strconv.ParseUint(string(value.V), 10, 8)
				element = packet.NewMessageElemByte(uint8(n))
			case 2:
				n, _ := strconv.ParseUint(string(value.V), 10, 16)
				element = packet.NewMessageElemShort(uint16(n))
			case 3:
				n, _ := strconv.ParseUint(string(value.V), 10, 32)
				element = packet.NewMessageElemInt(uint32(n))
			case 4:
				n, _ := strconv.ParseUint(string(value.V), 10, 64)
				element = packet.NewMessageElemLong(n)
			case 5:
				n, _ := strconv.ParseFloat(string(value.V), 32)
				element = packet.NewMessageElemFloat(float32(n))
			case 6:
				var text string
				_ = json.Unmarshal(value.V, &text)
				element = packet.NewMessageElemString(text)
			case 7:
				var text string
				_ = json.Unmarshal(value.V, &text)
				parts := strings.SplitN(text, ":", 3)
				if len(parts) == 3 {
					data, err := hex.DecodeString(parts[2])
					if err != nil {
						t.Fatal(err)
					}
					element = packet.NewMessageElemBin(data)
				}
			}
			if element == nil {
				t.Fatal("unsupported raw packet encoding")
			}
			p.Msg = append(p.Msg, element)
		}
		packets++
		switch p.Op {
		case packet.OpcodeEntityAppear:
			if entity, err := packet.ParseEntityAppearPacket(p.Msg); err == nil {
				publisher.entityCache.add(entity, p.At)
			}
		case packet.OpcodeEntitiesAppear:
			if entities, err := packet.ParseEntitiesAppearPacket(p); err == nil {
				for _, entity := range entities {
					publisher.entityCache.add(entity, p.At)
				}
			}
		case packet.OpcodeCombatActionPack:
			pack, err := packet.ParseCombatActionPackPacket(p)
			if err != nil {
				t.Fatal(err)
			}
			_ = pack
		default:
			publisher.publishBossLaserPacket(p)
		}
		for len(batches) > 0 {
			collect(<-batches)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	collect(publisher.pendingEvents)
	return packets, casts
}
