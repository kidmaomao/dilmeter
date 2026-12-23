package main

import (
	"encoding/binary"
	"encoding/json"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

const testMealGain = "庆典料理效果\n最大伤害 12 增加"

func testMealTable(id uint64, name string) packet.Message {
	m := packet.Message{
		packet.NewMessageElemLong(id), packet.NewMessageElemInt(44371),
		packet.NewMessageElemString(""), packet.NewMessageElemString(""),
		packet.NewMessageElemBin(make([]byte, 72)), packet.NewMessageElemString("step1"),
		packet.NewMessageElemLong(0),
	}
	if name != "" {
		m = append(m, packet.NewMessageElemByte(1), packet.NewMessageElemString("<xml OWNER=\"22\" FFNAME=\""+name+"\" festival_food_bonus_time=\"0\"/>"))
	} else {
		m = append(m, packet.NewMessageElemByte(0))
	}
	return append(m, packet.NewMessageElemInt(0), packet.NewMessageElemShort(0))
}

func testMealPublisher() *eventPublisher {
	p := newSkillTestPublisher()
	p.localEntityId = 10
	p.lastSentEventAt = time.Now().Add(time.Minute)
	return p
}

func testMealPacket(p *eventPublisher, at int64, id uint64, op packet.OpCode, msg packet.Message) {
	pkt := &packet.GamePacket{Op: op, At: time.UnixMilli(at), Id: id, Msg: msg}
	p.observeFestivalFoodPacket(pkt)
	if op == packet.OpcodeNotice {
		p.publishFestivalFoodNotice(pkt)
	}
}

func testMealNotice(p *eventPublisher, at int64, text string) *event.EventFestivalFood {
	testMealPacket(p, at, 10, packet.OpcodeNotice, packet.Message{packet.NewMessageElemByte(4), packet.NewMessageElemString(text)})
	return p.pendingEvents[len(p.pendingEvents)-1].(*event.EventFestivalFood)
}

func testMealBonus(seconds float32) packet.Message {
	if seconds == 0 {
		return packet.Message{packet.NewMessageElemInt(1), packet.NewMessageElemInt(festivalDurationKey - 1), packet.NewMessageElemFloat(600)}
	}
	return packet.Message{packet.NewMessageElemInt(1), packet.NewMessageElemInt(festivalDurationKey), packet.NewMessageElemFloat(seconds)}
}

func TestFestivalFoodPlacement(t *testing.T) {
	for _, c := range []struct {
		item  uint32
		bonus float32
		want  int
	}{
		{50731, 0, 1200}, {50731, 600, 1800}, {50990, 0, 1800}, {50990, 600, 2400}, {50990, 300, 2100},
	} {
		p := testMealPublisher()
		for _, level := range []float32{600, c.bonus, c.bonus} {
			testMealPacket(p, 100, 10, 43882, testMealBonus(level))
		}
		testMealPacket(p, 103, 10, 43882, testMealBonus(1)[:2])
		testMealPacket(p, 104, 11, 43882, testMealBonus(0))
		testMealPacket(p, 105, 0, 21200, testMealTable(1, ""))
		testMealPacket(p, 106, 10, 23024, packet.Message{packet.NewMessageElemByte(1), packet.NewMessageElemInt(c.item)})
		testMealPacket(p, 107, 0, 21201, packet.Message{packet.NewMessageElemLong(2)})
		testMealPacket(p, 108, 10, 43882, testMealBonus(0))
		if len(p.pendingEvents) != 0 {
			t.Fatal("placement started a meal")
		}
		testMealNotice(p, 3800, "高级庆典料理的作用已消失")
		e := testMealNotice(p, 3802, testMealGain)
		if e.Estimated || e.DurationSeconds != c.want {
			t.Fatalf("%+v: %+v", c, e)
		}
		rule := festivalFoodSettings{Enabled: true, Minutes: 20, AssumeEcho: true}
		var s festivalFoodState
		s.observe(e)
		f, ok := s.overlay(rule, 3900)
		if !ok || f.Estimated || f.EndsAtMs != 3802+int64(c.want)*1000 {
			t.Fatal("wrong duration or double bonus", f)
		}
		rule.Manual = true
		f, _ = s.overlay(rule, 4100)
		if f.EndsAtMs != 1203802 {
			t.Fatal("manual override reset start", f)
		}
	}
}

func TestFestivalFoodSharedRegion(t *testing.T) {
	p := testMealPublisher()
	testMealPacket(p, 100, 10, 43882, testMealBonus(600))
	tab := testMealTable(88, "高级庆典料理")
	raw := tab.Bytes()
	data := binary.AppendUvarint(make([]byte, 12), uint64(len(raw)))
	data = append(data, raw...)
	testMealPacket(p, 200, 0, packet.OpcodeEntitiesAppear, packet.Message{packet.NewMessageElemShort(1), packet.NewMessageElemShort(160), packet.NewMessageElemInt(uint32(len(data))), packet.NewMessageElemBin(data)})
	yellow := make([]byte, 84)
	binary.LittleEndian.PutUint32(yellow, 62)
	binary.LittleEndian.PutUint32(yellow[4:], 53936)
	testMealPacket(p, 300, 22, packet.OpcodeEquipmentChanged, packet.Message{packet.NewMessageElemBin(yellow), packet.NewMessageElemByte(1), packet.NewMessageElemLong(22), packet.NewMessageElemInt(0)})
	e := testMealNotice(p, 1000, testMealGain)
	if e.BaseSeconds != 1800 || e.DurationSeconds != 1800 || !e.Estimated {
		t.Fatal("shared table must ignore both local bonus and stone color", e)
	}
	rawEvent, _ := json.Marshal(e)
	if len(rawEvent) > 200 {
		t.Fatal("raw table in event")
	}
	testMealPacket(p, 1200, 0, packet.OpcodeEntitiesDisappear, packet.Message{packet.NewMessageElemShort(1), packet.NewMessageElemShort(161), packet.NewMessageElemLong(88)})
	testMealPacket(p, 1300, 0, 21200, testMealTable(88, ""))
	testMealNotice(p, 1600, "高级庆典料理的作用已消失")
	e = testMealNotice(p, 1601, testMealGain)
	if e.BaseSeconds != 0 || e.DurationSeconds != 1800 || !e.Estimated || !e.SecondBiteHint {
		t.Fatal("reused table inherited the previous tier", e)
	}
	testMealNotice(p, 2000, "高级庆典料理的作用已消失")
	e = testMealNotice(p, 2004, testMealGain)
	if e.BaseSeconds != 1800 || !e.Estimated {
		t.Fatal("missing repeated tier", e)
	}
}

func TestFestivalFoodEstimate(t *testing.T) {
	p := testMealPublisher()
	testMealPacket(p, 200, 0, 21200, testMealTable(88, "庆典料理"))
	var s festivalFoodState
	cfg := festivalFoodSettings{Enabled: true}
	start := int64(10123)
	s.observe(testMealNotice(p, start, testMealGain))
	f, _ := s.overlay(cfg, start)
	if !f.Estimated || f.EndsAtMs != start+1200000 || f.EchoHintSeconds != 0 {
		t.Fatal(f)
	}
	cfg.AssumeEcho = true
	f, _ = s.overlay(cfg, start)
	if !f.Estimated || f.EndsAtMs != start+1200000 || f.EchoHintSeconds != 600 {
		t.Fatal(f)
	}
	// Missing a warning is not evidence of extra time, even during play.
	testMealPacket(p, start+1139000, 10, 30002, nil)
	testMealPacket(p, start+1146000, 10, 30002, nil)
	if len(p.pendingEvents) != 1 {
		t.Fatal("unconfirmed bonus emitted a revision")
	}
	s.observe(&event.EventFestivalFood{Kind: "revised", AtMs: start + 1146000, StartedMs: start, BaseSeconds: 1200, DurationSeconds: 1800, Estimated: true})
	f, _ = s.overlay(cfg, start+1146000)
	if f.Generation != uint64(start) || f.EndsAtMs != start+1200000 || s.DurationSeconds != 1200 {
		t.Fatal("legacy estimated revision changed the clock", f)
	}
	if _, ok := s.overlay(cfg, start+1200000); ok {
		t.Fatal("timer extended past base duration")
	}
	s.observe(testMealNotice(p, start+1747000, "庆典料理的料理效果消失了"))
	f, ok := s.overlay(cfg, start+1747000)
	if !ok || f.Estimated || f.EndsAtMs != start+1807000 || f.EchoHintSeconds != 0 {
		t.Fatal("late warning", f)
	}
}

// No primary modifier snapshot at startup. A later local removal can
// supply the missing option, but neither color nor a different item can.
func TestFestivalFoodEarlyPlacementAndRemoval(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		owner, item          uint64
		skill, option, level uint16
		confirmed            bool
	}{
		{"duration", 10, 131, 10046, 155, 20, true},
		{"wrong skill", 10, 131, 10001, 155, 20, false},
		{"different option", 10, 131, 10046, 154, 20, false},
		{"unknown level", 10, 131, 10046, 155, 8, false},
		{"different instance", 10, 130, 10046, 155, 20, false},
		{"different recipient", 11, 131, 10046, 155, 20, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := testMealPublisher()
			p.localEntityId = 0
			testMealPacket(p, 10, 0, 21200, testMealTable(88, ""))
			testMealPacket(p, 11, tc.owner, 23024, packet.Message{packet.NewMessageElemByte(1), packet.NewMessageElemInt(50731)})
			p.festivalTracker.bind(0, 10)
			p.localEntityId = 10
			first := testMealNotice(p, 1500, testMealGain)
			if !first.Estimated || (first.BaseSeconds == 1200) != (tc.owner == 10) {
				t.Fatal("early receipt", first)
			}
			testMealPacket(p, 7000, 10, 23009, packet.Message{packet.NewMessageElemLong(131), packet.NewMessageElemInt(62)})
			testMealPacket(p, 7001, 10, 43882, packet.Message{packet.NewMessageElemInt(1), packet.NewMessageElemInt(festivalDurationKey), packet.NewMessageElemFloat(0)})
			item, opt := make([]byte, 84), make([]byte, 40)
			binary.LittleEndian.PutUint32(item, 62)
			binary.LittleEndian.PutUint32(item[4:], 53936)
			binary.LittleEndian.PutUint16(opt[12:], tc.option)
			binary.LittleEndian.PutUint16(opt[14:], tc.level)
			binary.LittleEndian.PutUint16(opt[16:], tc.skill)
			testMealPacket(p, 7002, 10, 23508, packet.Message{packet.NewMessageElemLong(tc.item), packet.NewMessageElemByte(2), packet.NewMessageElemBin(item), nil, nil, nil, packet.NewMessageElemByte(1), packet.NewMessageElemBin(opt)})
			if !tc.confirmed {
				if len(p.pendingEvents) != 1 {
					t.Fatal("unrelated item applied a bonus")
				}
				return
			}
			if len(p.pendingEvents) != 2 {
				t.Fatal("missing revision")
			}
			rev := p.pendingEvents[1].(*event.EventFestivalFood)
			var s festivalFoodState
			s.observe(first)
			s.observe(rev)
			f, ok := s.overlay(festivalFoodSettings{Enabled: true, Minutes: 20}, 7010)
			if !ok || f.Estimated || f.EndsAtMs != 1801500 {
				t.Fatal(f)
			}
			next := testMealNotice(p, 7500, testMealGain)
			if next.DurationSeconds != 1800 || next.Estimated {
				t.Fatal(next)
			}
			testMealPacket(p, 7990, 0, 21201, packet.Message{packet.NewMessageElemLong(88)})
			testMealPacket(p, 8000, 0, 21200, testMealTable(89, ""))
			testMealPacket(p, 8001, 10, 23024, packet.Message{packet.NewMessageElemByte(1), packet.NewMessageElemInt(50731)})
			next = testMealNotice(p, 9100, testMealGain)
			if next.DurationSeconds != 1200 || next.Estimated {
				t.Fatal("next placement retained old bonus", next)
			}
		})
	}
}

func TestFestivalFoodSecondBiteAndEcho(t *testing.T) {
	cfg := festivalFoodSettings{Enabled: true, EchoSeconds: 600}
	cfg.normalize()
	for _, example := range []struct {
		notice string
		want   int64
	}{
		{"庆典料理的作用已消失", 1200},
		{"高级庆典料理的作用已消失", 1800},
	} {
		p := testMealPublisher()
		testMealPacket(p, 5, 0, 21200, testMealTable(5, ""))
		var s festivalFoodState
		// This removal describes the earlier meal, not the new one.
		s.observe(testMealNotice(p, 900, "庆典料理的作用已消失"))
		e := testMealNotice(p, 901, testMealGain)
		s.observe(e)
		initial, ok := s.overlay(cfg, 905)
		if !ok || e.SelfPlaced || !initial.SecondBiteHint || !initial.Estimated || initial.EchoHintSeconds != 600 || initial.EndsAtMs != 1800901 {
			t.Fatal("first", initial)
		}
		s.observe(testMealNotice(p, 2450, example.notice))
		s.observe(testMealNotice(p, 2451, testMealGain))
		second, ok := s.overlay(cfg, 2452)
		if !ok || second.SecondBiteHint || second.EchoHintSeconds != 600 || second.EndsAtMs != 2451+example.want*1000 {
			t.Fatal("second", second)
		}
		s.observe(testMealNotice(p, 4000, example.notice))
		s.observe(testMealNotice(p, 4001, testMealGain))
		third, _ := s.overlay(cfg, 4005)
		if third.SecondBiteHint || third.EndsAtMs != 4001+example.want*1000 {
			t.Fatal("third", third)
		}
		s.observe(testMealNotice(p, 100000, "庆典料理的料理效果消失了"))
		near, _ := s.overlay(cfg, 100001)
		if near.Estimated || near.SecondBiteHint || near.EchoHintSeconds != 0 || near.EndsAtMs != 160000 {
			t.Fatal("warning", near)
		}
	}
}

func TestFestivalFoodPlacerPriority(t *testing.T) {
	for _, bonus := range []int{-1, 0, 300, 600} {
		p := testMealPublisher()
		if bonus >= 0 {
			testMealPacket(p, 1, 10, 43882, testMealBonus(float32(bonus)))
		}
		testMealPacket(p, 2, 0, 21200, testMealTable(8, ""))
		testMealPacket(p, 5, 10, 23024, packet.Message{packet.NewMessageElemByte(1), packet.NewMessageElemInt(50990)})
		applied := testMealNotice(p, 2500, testMealGain)
		var s festivalFoodState
		s.observe(applied)
		cfg := festivalFoodSettings{Enabled: true, EchoSeconds: 135}
		item, ok := s.overlay(cfg, 2600)
		expected, hint := bonus, 0
		if bonus < 0 {
			expected, hint = 0, 135
		}
		if !ok || !applied.SelfPlaced || item.SecondBiteHint || item.EchoHintSeconds != hint ||
			item.DurationSeconds != float64(1800+expected) || item.Estimated != (bonus < 0) {
			t.Fatal(bonus, item)
		}
		cfg.Manual, cfg.Minutes = true, 20
		fixed, _ := s.overlay(cfg, 2650)
		if fixed.Estimated || fixed.SecondBiteHint || fixed.EchoHintSeconds != 0 || fixed.DurationSeconds != 1200 {
			t.Fatal(fixed)
		}
	}
}

func TestFestivalFoodLateStartAndLegacy(t *testing.T) {
	legacy := festivalFoodSettings{Enabled: true, AssumeEcho: true, Minutes: 20}
	legacy.normalize()
	if legacy.EchoSeconds != 600 || legacy.AssumeEcho || legacy.Manual || legacy.Minutes != 30 {
		t.Fatal(legacy)
	}
	legacy.EchoSeconds = 0
	legacy.normalize()
	if legacy.EchoSeconds != 0 {
		t.Fatal("unable to clear old preference")
	}
	p := testMealPublisher()
	if !testMealNotice(p, 1000, testMealGain).SecondBiteHint {
		t.Fatal("missed first bite")
	}
	testMealNotice(p, 1300, "庆典料理的作用已消失")
	second := testMealNotice(p, 1301, testMealGain)
	if second.SecondBiteHint || second.BaseSeconds != 1200 || !second.Estimated {
		t.Fatal(second)
	}
	testMealNotice(p, 90000, "庆典料理的作用已消失")
	third := testMealNotice(p, 90001, testMealGain)
	if !third.SecondBiteHint || third.BaseSeconds != 0 || third.DurationSeconds != 1800 {
		t.Fatal(third)
	}
}
