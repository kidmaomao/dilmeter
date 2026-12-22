package main

import (
	"context"
	"os"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

func TestReplayCooldownReductionCapture(t *testing.T) {
	file := os.Getenv("DILMETER_COOLDOWN_REDUCE_PCAP")
	if file == "" {
		t.Skip("set DILMETER_COOLDOWN_REDUCE_PCAP to replay the Burning Soul capture")
	}
	replayCooldownCapture(t, file, func(adjustment *event.EventSkillCooldown) bool {
		return adjustment.Signal == "27069" && adjustment.SkillId == 59180 && adjustment.ReduceMs == 1800
	})
}

func TestReplayCooldownResetCapture(t *testing.T) {
	file := os.Getenv("DILMETER_COOLDOWN_RESET_PCAP")
	if file == "" {
		t.Skip("set DILMETER_COOLDOWN_RESET_PCAP to replay a 27049 reset capture")
	}
	replayCooldownCapture(t, file, func(adjustment *event.EventSkillCooldown) bool {
		return adjustment.Signal == "27049" && adjustment.SkillId == 26002 && adjustment.Reset
	})
}

func TestReplayAstrologyCooldownCapture(t *testing.T) {
	file := os.Getenv("DILMETER_ASTROLOGY_COOLDOWN_PCAP")
	if file == "" {
		t.Skip("set DILMETER_ASTROLOGY_COOLDOWN_PCAP to replay the SLST capture")
	}
	replayCooldownCapture(t, file, func(adjustment *event.EventSkillCooldown) bool {
		return adjustment.Signal == "SLST" && adjustment.SkillId == 27203 && adjustment.ReduceMs == 2000
	})
}

func replayCooldownCapture(t *testing.T, file string, matches func(*event.EventSkillCooldown) bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	reader, err := packet.NewGameServerPacketReader(&packet.GameServerPacketReaderOpt{
		Ctx: ctx, LogDir: t.TempDir(), DisableCaptureLog: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	publisher := newEventPublisher(ctx, reader)
	eventCh := make(chan []event.IEvent, 1000)
	publisher.addClient(ctx, eventCh)
	if err := reader.OpenFile(file); err != nil {
		t.Fatal(err)
	}
	for {
		select {
		case events := <-eventCh:
			for _, raw := range events {
				if adjustment, ok := raw.(*event.EventSkillCooldown); ok && matches(adjustment) {
					return
				}
			}
		case <-ctx.Done():
			t.Fatal("capture did not publish the expected skill cooldown adjustment")
		}
	}
}

func TestParseSkillCooldownResetAndReductions(t *testing.T) {
	skillID, err := parseSkillCooldownReset(packet.Message{
		packet.NewMessageElemShort(26002),
		packet.NewMessageElemByte(0),
	})
	if err != nil || skillID != 26002 {
		t.Fatalf("reset = %d, %v; want skill 26002", skillID, err)
	}

	reductions, err := parseSkillCooldownReductions(packet.Message{
		packet.NewMessageElemInt(3),
		packet.NewMessageElemShort(24101), packet.NewMessageElemInt(800),
		packet.NewMessageElemShort(24301), packet.NewMessageElemInt(1000),
		packet.NewMessageElemShort(59180), packet.NewMessageElemInt(1800),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []skillCooldownReduction{
		{SkillID: 24101, ReduceMs: 800},
		{SkillID: 24301, ReduceMs: 1000},
		{SkillID: 59180, ReduceMs: 1800},
	}
	if len(reductions) != len(want) {
		t.Fatalf("reductions = %#v", reductions)
	}
	for index := range want {
		if reductions[index] != want[index] {
			t.Fatalf("reduction %d = %#v, want %#v", index, reductions[index], want[index])
		}
	}
}

func TestParseAstrologyCooldownSignalUsesConfiguredSkillSeconds(t *testing.T) {
	for skillID, wantMs := range map[uint16]uint32{27201: 3000, 27202: 2000, 27203: 2000, 27204: 3000} {
		msg := packet.Message{
			packet.NewMessageElemByte(2),
			packet.NewMessageElemShort(1),
			packet.NewMessageElemByte(1),
			packet.NewMessageElemString("SLST" + formatSkillID(skillID)),
			packet.NewMessageElemByte(4),
			packet.NewMessageElemLong(1788267450123),
		}
		gotSkillID, token, reduceMs, ok := parseAstrologyCooldownSignal(msg)
		if !ok || gotSkillID != skillID || token != 1788267450123 || reduceMs != wantMs {
			t.Fatalf("SLST%d = (%d, %d, %d, %t), want reduction %d", skillID, gotSkillID, token, reduceMs, ok, wantMs)
		}
	}
	unknown := packet.Message{
		packet.NewMessageElemByte(2), packet.NewMessageElemShort(1), packet.NewMessageElemByte(1),
		packet.NewMessageElemString("SLST27205"), packet.NewMessageElemByte(4), packet.NewMessageElemLong(1),
	}
	if _, _, _, ok := parseAstrologyCooldownSignal(unknown); ok {
		t.Fatal("an unconfigured astrology skill emitted a cooldown reduction")
	}
}

func TestPublishAstrologyCooldownSignalDeduplicatesToken(t *testing.T) {
	publisher := &eventPublisher{
		localEntityId:         99,
		recentCooldownSignals: make(map[uint16]uint64),
		lastSentEventAt:       time.Now(),
		pendingEvents:         make([]event.IEvent, 0, 4),
	}
	packet_ := &packet.GamePacket{
		At: time.UnixMilli(1788267450123), Id: 99,
		Msg: packet.Message{
			packet.NewMessageElemByte(2), packet.NewMessageElemShort(1), packet.NewMessageElemByte(1),
			packet.NewMessageElemString("SLST27203"), packet.NewMessageElemByte(4), packet.NewMessageElemLong(1788267450123),
		},
	}
	if err := publisher.publishAstrologyCooldownPacket(packet_); err != nil {
		t.Fatal(err)
	}
	if err := publisher.publishAstrologyCooldownPacket(packet_); err != nil {
		t.Fatal(err)
	}
	if len(publisher.pendingEvents) != 1 {
		t.Fatalf("published %d events, want one", len(publisher.pendingEvents))
	}
	adjustment, ok := publisher.pendingEvents[0].(*event.EventSkillCooldown)
	if !ok || adjustment.SkillId != 27203 || adjustment.ReduceMs != 2000 || adjustment.Reset || adjustment.Signal != "SLST" {
		t.Fatalf("astrology adjustment = %#v", publisher.pendingEvents[0])
	}
}

func formatSkillID(skillID uint16) string {
	return string([]byte{
		byte('0' + skillID/10000),
		byte('0' + skillID/1000%10),
		byte('0' + skillID/100%10),
		byte('0' + skillID/10%10),
		byte('0' + skillID%10),
	})
}

func TestEchoCooldownPacketUpdatesBothTimers(t *testing.T) {
	const id = 59001
	start := int64(1796904039544)
	r := newNativeReminderRuntimeForTest(nativeReminderSettings{
		SkillCooldowns: nativeSkillCooldownSettings{Rules: map[uint16]nativeSkillCooldownRule{id: {SkillID: id, Enabled: true, CooldownSeconds: 5}}},
		Timeline:       timelineSettings{Enabled: true, Count: 3, Plan: []timelineSkill{{ID: id, Name: "Echo", Key: "Q", Type: "variable", CD: 5}}},
	}, new([]nativeReminderSoundRequest))
	r.localID = "1"
	r.syncTimeline()
	playTimelineTest(r, id, start)
	pub := &eventPublisher{localEntityId: 1, lastSentEventAt: time.Now(), pendingEvents: make([]event.IEvent, 0, 8)}
	send := func(actor uint64, after int64, amount uint32) {
		t.Helper()
		p := &packet.GamePacket{Id: actor, Op: packet.OpcodeSkillCooldownReduceAlt, At: time.UnixMilli(start + after),
			Msg: packet.Message{packet.NewMessageElemInt(1), packet.NewMessageElemShort(id), packet.NewMessageElemInt(amount)}}
		if err := pub.publishSkillCooldownReducePacket(p); err != nil {
			t.Fatal(err)
		}
		for _, ev := range pub.pendingEvents {
			change := ev.(*event.EventSkillCooldown)
			if change.Signal != "27070" || change.SkillId != id || change.ReduceMs != amount || change.Reset {
				t.Fatalf("bad event: %+v", change)
			}
			r.onEvent(ev)
		}
		pub.pendingEvents = pub.pendingEvents[:0]
	}
	check := func(after, want int64) {
		t.Helper()
		a, b := r.skillCooldowns[id].ReadyAtMs, r.timelineFrame(start + after).Slots[0].ReadyAtMs
		if a != start+want || b != a {
			t.Fatalf("normal=%d timeline=%d expected=%d", a-start, b-start, want)
		}
	}
	send(2, 1000, 1500)
	check(1000, 5000)
	send(1, 1687, 1500)
	check(1687, 3500)
	send(1, 2766, 1500)
	check(2766, 2766)
	playTimelineTest(r, id, start+3565)
	send(1, 4200, 2000)
	check(4200, 6565)
	r.settings.Timeline.Plan[0].Type = "fixed"
	r.syncTimeline()
	playTimelineTest(r, id, start+9000)
	send(1, 10000, 2000)
	if r.timelineFrame(start + 10000).Slots[0].ReadyAtMs != start+14000 {
		t.Fatal("fixed cooldown changed")
	}
}
