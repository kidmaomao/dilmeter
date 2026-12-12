package main

import "gitlab.com/prilus/mabidilmeter/lib/packet"

// Verified against Oct 20 and December captures. The Dec 11 CN capture
// changes several Miel and Perlon effect IDs without changing their layouts.
// Only complete, typed startup layouts are accepted; completion phases and
// generic motion/effect IDs are not evidence of a new cast.
// Wire types below are Byte=1, Short=2, Int=3, Long=4, Float=5.
func (publisher *eventPublisher) additionalBossSkillStartup(p *packet.GamePacket) (uint16, bool) {
	entity := publisher.entityCache[p.Id]
	if entity == nil || entity.EntityInfo == nil {
		return 0, false
	}
	m := p.Msg
	if p.Op == 28002 && bossSkillMessageTypes(m, 3, 3, 1, 2, 2) && m[3].Data().(uint16) == 0 && m[4].Data().(uint16) == 0 {
		marker, step, flag := m[0].Data().(uint32), m[1].Data().(uint32), m[2].Data().(uint8)
		switch entity.RaceId {
		case 7600, 7601:
			if marker == 119 && step == 0 && flag == 0 {
				return 52306, true
			}
			if marker == 277 && flag == 1 {
				switch step {
				case 4:
					return 52301, true
				case 6:
					return 52302, true
				case 9, 10, 11, 12:
					return 52305, true
				}
			}
		case 7602:
			if marker == 279 && flag == 0 && step >= 4 && step <= 8 {
				return uint16(52351 + step - 4), true
			}
		case 193809: // The current evidence is for the Abyss variant.
			if marker == 240 {
				switch {
				case step == 2 && flag == 0:
					return 52153, true
				case step == 5 && flag == 1:
					return 52154, true
				case step == 7 && flag == 1:
					return 52155, true
				case step == 10 && flag == 1:
					return 52156, true
				}
			}
		}
	}
	if p.Op != 37011 || len(m) < 2 || m[0] == nil || m[0].Type() != packet.MessageElemTypeInt {
		return 0, false
	}
	marker := m[0].Data().(uint32)
	switch entity.RaceId {
	case 7600, 7601:
		if marker == 869 && bossSkillMessageTypes(m, 3, 3, 5, 5, 3, 3) && m[1].Data().(uint32) == 1 {
			return 52300, true
		}
		if bossSkillMessageTypes(m, 3, 3) && m[1].Data().(uint32) == 1 {
			switch marker {
			case 867:
				return 52304, true
			case 871:
				return 52306, true
			}
		}
	case 7602:
		if marker == 874 {
			if bossSkillMessageTypes(m, 3, 2, 1, 1) && m[1].Data().(uint16) == 52358 && m[2].Data().(uint8) == 1 && m[3].Data().(uint8) == 0 {
				return 52358, true
			}
			if bossSkillMessageTypes(m, 3, 2, 1, 1, 1, 1, 1, 3, 3, 5, 5) && m[1].Data().(uint16) == 52359 &&
				m[2].Data().(uint8) == 0 && m[3].Data().(uint8) == 1 && m[4].Data().(uint8) == 0 && m[5].Data().(uint8) == 0 && m[6].Data().(uint8) == 1 {
				return 52359, true
			}
		}
	case 7603, 7615:
		if (marker == 895 || marker == 896) && bossSkillMessageTypes(m, 3, 3, 3, 5, 2, 5) && m[1].Data().(uint32) == 0 {
			return 52403, true
		}
		if (marker == 897 || marker == 898) && bossSkillMessageTypes(m, 3, 3, 1, 1, 1, 5, 5, 5, 5, 5, 3) &&
			m[1].Data().(uint32) == 0 && m[2].Data().(uint8) == 1 && m[3].Data().(uint8) == 1 && m[4].Data().(uint8) == 0 {
			return 52406, true
		}
	case 193810:
		if (marker == 966 || marker == 967) && bossSkillMessageTypes(m, 3, 3, 4, 3, 5, 5, 5, 5, 4, 3) && m[1].Data().(uint32) == 2 && m[2].Data().(uint64) != 0 {
			return 52418, true
		}
	}
	return 0, false
}

// Keep confirmation suppression local to the audited cast duration. In
// particular, Vertrag's final spin hit is >2 seconds after the preceding hit;
// the generic quiet-gap fallback used to mistake it for another cast.
func bossSkillConfirmationWindow(race uint32, skill uint16) int64 {
	switch race {
	case 7600, 7601:
		switch skill {
		case 52300:
			return 8000
		case 52301:
			return 15000
		case 52302:
			return 7000
		case 52304, 52306:
			return 5000
		case 52305:
			return 1500
		}
	case 7602:
		switch skill {
		case 52351, 52352, 52353, 52354, 52355, 52359:
			return 6000
		case 52358:
			return 12000
		}
	case 7603, 7615:
		switch skill {
		case 52402, 52403, 52404, 52414:
			return 6000
		case 52406:
			return 12000
		}
	case 193809:
		if skill >= 52153 && skill <= 52156 {
			return 10000
		}
	case 193810:
		if skill == 52418 {
			return 6000
		}
	}
	return 300000 // Preserve existing behavior for signals outside this audit.
}
