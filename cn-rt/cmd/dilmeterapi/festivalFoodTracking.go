package main

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"strconv"
	"strings"

	"gitlab.com/prilus/mabidilmeter/lib/event"
	"gitlab.com/prilus/mabidilmeter/lib/packet"
)

const (
	festivalNormalItem  = 50731
	festivalPremiumItem = 50990
	festivalDurationKey = uint32(10046<<16 | 2)
)

type festivalTable struct {
	placedMs        int64
	base, bonus     int
	spawn, localUse bool
	bonusKnown      bool
}

type festivalFoodTracker struct {
	bonus     int
	known     bool
	candidate uint64
	removal   festivalRemoval
	tables    map[uint64]festivalTable
	// A private, short-lived comparison for consecutive portions. No text
	// or equipment information is included in logs or overlay events.
	lastTable    uint64
	lastPlacedMs int64
	lastEffect   string
	removedMs    int64
	priorSeconds int
	startedMs    int64
	pendingLocal bool
}

// 43882 is a full local modifier snapshot. A missing key in a valid
// snapshot clears the old bonus. Never accumulate repeated snapshots.
func festivalBonus(msg packet.Message) (seconds int, found, ok bool) {
	if len(msg) == 0 || msg[0] == nil || msg[0].Type() != packet.MessageElemTypeInt ||
		uint64(msg[0].Data().(uint32))*2+1 != uint64(len(msg)) {
		return 0, false, false
	}
	for i := 1; i < len(msg); i += 2 {
		if msg[i] == nil || msg[i+1] == nil || msg[i].Type() != packet.MessageElemTypeInt ||
			msg[i+1].Type() != packet.MessageElemTypeFloat {
			return 0, false, false
		}
		if msg[i].Data().(uint32) == festivalDurationKey {
			val := msg[i+1].Data().(float32)
			if !(val >= 0 && val <= 600) || val != float32(int(val)) {
				return 0, false, false
			}
			seconds, found = int(val), true
		}
	}
	return seconds, found, true
}

func (s *festivalFoodTracker) prune(now int64) {
	for id, t := range s.tables {
		ttl := int64(420000)
		if t.base == 1200 {
			ttl = 300000
		}
		if now-t.placedMs > ttl {
			delete(s.tables, id)
		}
	}
}

// A prop may arrive on its own, or inside the region snapshot when the
// player walks into range. A snapshot may have a name even when a spawn
// only carries the shared prop ID. Do not use festival_food_bonus_time:
// the value was zero even for a confirmed +600 s stone.
func (s *festivalFoodTracker) table(msg packet.Message, at int64, spawn bool) {
	if len(msg) < 10 || msg[0] == nil || msg[1] == nil || msg[0].Type() != packet.MessageElemTypeLong ||
		msg[1].Type() != packet.MessageElemTypeInt || msg[1].Data().(uint32) != 44371 {
		return
	}
	id := msg[0].Data().(uint64)
	if id == 0 {
		return
	}
	s.prune(at)
	if s.tables == nil {
		s.tables = make(map[uint64]festivalTable)
	}
	t, seen := s.tables[id]
	if !seen {
		t.placedMs, t.spawn = at, spawn
	}
	if !t.localUse && len(msg) >= 11 && msg[7] != nil && msg[7].Type() == packet.MessageElemTypeByte && msg[7].Data().(uint8) == 1 &&
		msg[8] != nil && msg[8].Type() == packet.MessageElemTypeString {
		var meta struct {
			XMLName xml.Name `xml:"xml"`
			Name    string   `xml:"FFNAME,attr"`
		}
		if xml.Unmarshal([]byte(msg[8].Data().(string)), &meta) == nil {
			switch strings.TrimSpace(meta.Name) {
			case "高级庆典料理", "高級慶典料理", "高級辦桌料理", "高级办桌料理":
				t.base = 1800
			case "庆典料理", "慶典料理", "辦桌料理", "办桌料理":
				t.base = 1200
			}
		}
	}
	s.tables[id] = t
}

func (s *festivalFoodTracker) observeRegion(msg packet.Message, at int64) {
	if len(msg) == 0 || msg[0] == nil || msg[0].Type() != packet.MessageElemTypeShort ||
		len(msg) != 1+int(msg[0].Data().(uint16))*3 {
		return
	}
	for i := 1; i < len(msg); i += 3 {
		if msg[i] == nil || msg[i].Type() != packet.MessageElemTypeShort || msg[i].Data().(uint16) != 160 ||
			msg[i+1] == nil || msg[i+1].Type() != packet.MessageElemTypeInt ||
			msg[i+2] == nil || msg[i+2].Type() != packet.MessageElemTypeBin {
			continue
		}
		b := msg[i+2].Data().([]byte)
		if len(b) < 16 || int(msg[i+1].Data().(uint32)) != len(b) {
			continue
		}
		// Bound the embedded message count before allocating, and skip
		// unrelated props without decoding character or inventory data.
		_, n := binary.Uvarint(b[12:])
		if n <= 0 {
			continue
		}
		fields, m := binary.Uvarint(b[12+n:])
		off := 12 + n + m + 1
		if m <= 0 || fields < 10 || fields > 16 || len(b) < off+14 {
			continue
		}
		// Entity id (type + 8 bytes), prop type (type + 4 bytes).
		if b[off] != byte(packet.MessageElemTypeLong) || b[off+9] != byte(packet.MessageElemTypeInt) ||
			binary.BigEndian.Uint32(b[off+10:]) != 44371 {
			continue
		}
		if _, _, sub, err := packet.GamePacketBodyReader(bytes.NewReader(b)); err == nil {
			s.table(sub, at, false)
		}
	}
}

// When capture starts just before a placement, the first local stat
// packet may arrive AFTER the use receipt. Keep early data only if the
// subsequently identified player matches the private packet recipient.
func (s *festivalFoodTracker) bind(previous, current uint64) {
	if previous == current {
		return
	}
	if previous != 0 || (s.candidate != 0 && s.candidate != current) {
		*s = festivalFoodTracker{}
	}
	s.candidate = 0
}

type festivalRemoval struct {
	item, table uint64
	slot        uint32
	at          int64
	reset       bool
}

// A late start can also miss the initial modifier snapshot. Match the
// exact local item leaving an active slot with its private option and
// the simultaneous reset of the modifier. Color alone is insufficient.
func (p *eventPublisher) observeFestivalRemoval(pkt *packet.GamePacket) {
	s := &p.festivalTracker
	t, ok := s.tables[s.lastTable]
	if !ok || !t.localUse || t.bonusKnown || t.placedMs != s.lastPlacedMs {
		return
	}
	m, at := pkt.Msg, pkt.At.UnixMilli()
	if pkt.Op == 23009 {
		if s.known || at < t.placedMs || at-t.placedMs > 60000 || len(m) != 2 || m[0] == nil ||
			m[0].Type() != packet.MessageElemTypeLong || m[1] == nil || m[1].Type() != packet.MessageElemTypeInt {
			return
		}
		slot := m[1].Data().(uint32)
		if slot >= 62 && slot <= 64 {
			s.removal = festivalRemoval{item: m[0].Data().(uint64), table: s.lastTable, slot: slot, at: at}
		}
		return
	}
	r := s.removal
	if r.item == 0 || !r.reset || r.table != s.lastTable || at < r.at || at-r.at > 250 || !s.known || s.bonus != 0 || len(m) < 8 ||
		m[0] == nil || m[0].Type() != packet.MessageElemTypeLong || m[0].Data().(uint64) != r.item ||
		m[2] == nil || m[2].Type() != packet.MessageElemTypeBin || m[7] == nil || m[7].Type() != packet.MessageElemTypeBin {
		return
	}
	s.removal = festivalRemoval{}
	item, opt := m[2].Data().([]byte), m[7].Data().([]byte)
	if len(item) != 84 || binary.LittleEndian.Uint32(item) != r.slot || binary.LittleEndian.Uint32(item[4:]) != 53936 ||
		len(opt) != 40 || binary.LittleEndian.Uint16(opt[12:]) != 155 || binary.LittleEndian.Uint16(opt[14:]) != 20 ||
		binary.LittleEndian.Uint16(opt[16:]) != 10046 {
		return
	}
	t.bonus, t.bonusKnown = 600, true
	s.tables[r.table] = t
	s.pendingLocal = false
	p.publish(&event.EventFestivalFood{
		EventBase: event.EventBase{EventId: event.EventIdFestivalFood, At: pkt.At.Unix(), Id: strconv.FormatUint(p.localEntityId, 10)},
		Kind:      "revised", AtMs: pkt.At.UnixMilli(), StartedMs: s.startedMs, BaseSeconds: t.base, DurationSeconds: t.base + t.bonus, SelfPlaced: true,
	})
}

func (p *eventPublisher) observeFestivalFoodPacket(pkt *packet.GamePacket) {
	s := &p.festivalTracker
	msg := pkt.Msg
	local := pkt.Id != 0 && pkt.Id == p.localEntityId
	if p.localEntityId == 0 && pkt.Id != 0 && (pkt.Op == 23024 || pkt.Op == 43882) {
		if s.candidate == 0 {
			s.candidate = pkt.Id
		}
		local = pkt.Id == s.candidate
	}
	switch pkt.Op {
	case 23009, 23508:
		if local && s.pendingLocal {
			p.observeFestivalRemoval(pkt)
		}
	case 43882:
		if local {
			if bonus, found, ok := festivalBonus(msg); ok {
				s.bonus, s.known = bonus, true
				if s.removal.item != 0 {
					s.removal.reset = found && bonus == 0
				}
			}
		}
	case 21200:
		s.table(msg, pkt.At.UnixMilli(), true)
	case packet.OpcodeEntitiesAppear:
		s.observeRegion(msg, pkt.At.UnixMilli())
	case packet.OpcodeEntitiesDisappear:
		if len(s.tables) > 0 {
			for i := 1; i+1 < len(msg); i++ {
				if msg[i] == nil || msg[i+1] == nil || msg[i].Type() != packet.MessageElemTypeShort ||
					msg[i+1].Type() != packet.MessageElemTypeLong {
					continue
				}
				if typ := msg[i].Data().(uint16); typ == 160 || typ == 161 {
					delete(s.tables, msg[i+1].Data().(uint64))
				}
			}
		}
	case 21201:
		if len(msg) == 1 && msg[0] != nil && msg[0].Type() == packet.MessageElemTypeLong {
			delete(s.tables, msg[0].Data().(uint64))
		}
	case 23024: // Successful item use immediately following a table spawn.
		if !local || len(msg) != 2 || msg[0] == nil || msg[1] == nil ||
			msg[0].Type() != packet.MessageElemTypeByte || msg[0].Data().(uint8) != 1 ||
			msg[1].Type() != packet.MessageElemTypeInt {
			return
		}
		base := 0
		switch msg[1].Data().(uint32) {
		case festivalNormalItem:
			base = 1200
		case festivalPremiumItem:
			base = 1800
		default:
			return
		}
		var match uint64
		for id, t := range s.tables {
			if dt := pkt.At.UnixMilli() - t.placedMs; t.spawn && dt >= 0 && dt <= 500 {
				if match != 0 {
					return
				}
				match = id
			}
		}
		if t, ok := s.tables[match]; ok && !t.localUse {
			t.base, t.bonus, t.bonusKnown, t.localUse = base, s.bonus, s.known, true
			s.tables[match] = t
		}
	}
}

func (s *festivalFoodTracker) applyNotice(e *event.EventFestivalFood, text string) {
	premium := strings.HasPrefix(text, "高级") || strings.HasPrefix(text, "高級")
	base := 1200
	if premium {
		base = 1800
	}
	s.pendingLocal = false
	s.removal = festivalRemoval{}
	switch e.Kind {
	case "expiring":
		s.lastTable, s.lastEffect = 0, ""
	case "removed":
		// This names the expired effect, never the next one.
		s.removedMs, s.priorSeconds = e.AtMs, base
	case "applied":
		s.prune(e.AtMs)
		var table uint64
		if len(s.tables) == 1 {
			for id, t := range s.tables {
				if t.placedMs <= e.AtMs {
					table = id
				}
			}
		}
		t := s.tables[table]
		// A new table can reuse an old world ID. If the spawn was missed,
		// only associate identical consecutive servings within one minute.
		same := table == s.lastTable && t.placedMs == s.lastPlacedMs && text == s.lastEffect &&
			(table != 0 || (len(s.tables) == 0 && e.AtMs-s.startedMs <= 60000)) &&
			s.startedMs > 0 && s.removedMs >= s.startedMs && e.AtMs >= s.removedMs && e.AtMs-s.removedMs <= 350
		e.SelfPlaced = t.localUse
		e.SecondBiteHint = !t.localUse && !same
		e.Estimated = true
		switch {
		case t.localUse:
			e.BaseSeconds, e.DurationSeconds, e.Estimated = t.base, t.base+t.bonus, !t.bonusKnown
		case premium:
			e.BaseSeconds, e.DurationSeconds = base, base
		case same:
			// The removal names the prior serving. Only a repeat can use it.
			e.BaseSeconds, e.DurationSeconds = s.priorSeconds, s.priorSeconds
		case t.base > 0:
			e.BaseSeconds, e.DurationSeconds = t.base, t.base
		default:
			// Keep the tier unknown until it is actually identified.
			e.DurationSeconds = 1800
		}
		s.lastTable, s.lastPlacedMs, s.lastEffect = table, t.placedMs, ""
		if !t.localUse && len(s.tables) <= 1 {
			s.lastEffect = strings.Clone(text)
		}
		s.removedMs, s.priorSeconds = 0, 0
		s.startedMs = e.AtMs
		s.pendingLocal = t.localUse && e.Estimated
	}
}
