package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

// Optional private capture replay. Raw packets remain outside the repository.
func TestBossSkillCaptureReplay(t *testing.T) {
	path := os.Getenv("DILMETER_BOSS_SKILL_PACKETS")
	if path == "" {
		t.Skip("set DILMETER_BOSS_SKILL_PACKETS to an exported raw-packet NDJSON capture")
	}
	packets, casts := replayBossSkillCapture(t, path)
	seen := map[uint16]int{}
	for _, cast := range casts {
		seen[cast.SkillId]++
		if cast.SkillId == 52401 || cast.SkillId == 52407 || cast.SkillId == 52419 || cast.SkillId == 23002 {
			t.Fatalf("excluded skill fired: %d", cast.SkillId)
		}
	}
	if len(seen) < 20 || len(casts) < 100 {
		t.Fatalf("insufficient execution recognition: %d skills / %d casts", len(seen), len(casts))
	}
	t.Logf("replayed %d relevant packets: %d distinct skills / %d grouped executions", packets, len(seen), len(casts))
}

// The expected times are independently correlated from startup/impact pairs
// in the private capture. They are not calculated with the production parser.
func TestMielStartupCaptureReplay(t *testing.T) {
	path, expectedPath := os.Getenv("DILMETER_MIEL_STARTUP_PACKETS"), os.Getenv("DILMETER_MIEL_STARTUP_EXPECTED")
	if path == "" || expectedPath == "" {
		t.Skip("set DILMETER_MIEL_STARTUP_PACKETS and DILMETER_MIEL_STARTUP_EXPECTED")
	}
	data, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]struct {
		Pairs []struct {
			Start int64
			ID    uint64
		}
	}
	if err := json.Unmarshal(data, &expected); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for skill, entry := range expected {
		for _, pair := range entry.Pairs {
			want[fmt.Sprintf("%d:%s:%d", pair.ID, skill, pair.Start)] = true
		}
	}
	if len(want) == 0 {
		t.Fatal("empty startup evidence")
	}
	count := len(want)
	packets, casts := replayBossSkillCapture(t, path)
	for _, cast := range casts {
		if cast.SkillId != 52402 && cast.SkillId != 52404 {
			continue
		}
		key := fmt.Sprintf("%s:%d:%d", cast.Id, cast.SkillId, cast.AtMs)
		if !want[key] {
			t.Fatalf("late, duplicate or unexpected cast: %s", key)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("missing %d startup events", len(want))
	}
	t.Logf("replayed %d packets: all %d Divine Spear/Advent casts emitted at startup, no impact retriggers", packets, count)
}

func replayBossSkillCapture(t *testing.T, path string) (int, []*event.EventBossSkillCast) {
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
	casts := []*event.EventBossSkillCast{}
	packets := 0
	collect := func(events []event.IEvent) {
		for _, raw := range events {
			if cast, ok := raw.(*event.EventBossSkillCast); ok {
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
			publisher.publishBossSkillCombat(p, pack)
		default:
			publisher.publishBossSkillPacket(p)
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

func TestBossStartupCaptureReplay(t *testing.T) {
	path, expectedPath := os.Getenv("DILMETER_STARTUP_PACKETS"), os.Getenv("DILMETER_STARTUP_EXPECTED")
	if path == "" || expectedPath == "" {
		t.Skip("set DILMETER_STARTUP_PACKETS and DILMETER_STARTUP_EXPECTED")
	}
	data, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatal(err)
	}
	var expected []struct {
		ID                        uint64
		Skill                     uint16
		Start, Attack, LastAttack int64
	}
	if err := json.Unmarshal(data, &expected); err != nil {
		t.Fatal(err)
	}
	if len(expected) == 0 {
		t.Fatal("empty expected startup list")
	}
	_, casts := replayBossSkillCapture(t, path)
	actual := map[string]int{}
	for _, c := range casts {
		actual[fmt.Sprintf("%s:%d:%d", c.Id, c.SkillId, c.AtMs)]++
	}
	for _, e := range expected {
		key := fmt.Sprintf("%d:%d:%d", e.ID, e.Skill, e.Start)
		if actual[key] != 1 {
			t.Fatalf("missing or repeated startup %s: %d", key, actual[key])
		}
		for _, c := range casts {
			if c.Id == strconv.FormatUint(e.ID, 10) && c.SkillId == e.Skill && c.AtMs > e.Start && c.AtMs <= e.LastAttack {
				t.Fatalf("attack confirmation restarted skill %d at %d after startup %d", e.Skill, c.AtMs, e.Start)
			}
		}
	}
	t.Logf("verified %d startup times and no hit-confirmation retriggers", len(expected))
}
