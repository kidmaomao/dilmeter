package packet

import (
	"bytes"
	"crypto/aes"
	"fmt"
)

type CombatActionPackPacket struct {
	Id                 uint64 // packet target id
	CombatActionId     uint32
	PrevCombatActionId uint32
	Hit                bool
	Type               uint8
	Unk1               uint8
	Flag               uint8

	SubPackets []*CombatActionPacket
}

type CombatActionPacket struct {
	Id             uint64 // packet target id
	CombatActionId uint32
	EntityId       uint64
	Type           CombatActionType
	Stun           uint16
	SkillId        uint16
	SubSkillId     uint16 // ?
	Unk1           uint16 // ?
	Attacker       *CombatActionPacketAttackerInfo
	Hit            *CombatActionPacketHitInfo
}

type CombatActionPacketAttackerInfo struct {
	TargetId            uint64
	Options             CombatActionAttackerOptions
	UsedWeaponSet       uint8
	WeaponParameterType uint8
	Unk1                uint32
	PosX                uint32
	PosY                uint32
}

type CombatActionPacketHitInfo struct {
	Options          CombatActionHitOptions
	Damage           float32
	Wound            float32
	ManaDamage       uint32
	MultiHitCount    uint32
	NeedsHealthDelta bool // Selected estimation mode with a CN149 encrypted hit.
}

type CombatActionType uint8

const (
	CombatActionTypeNone     = 0x00
	CombatActionTypeTakeHit  = 0x01 // 뚜둘겨 맞음
	CombatActionTypeAttacker = 0x02 // 공격했음 or 디펜스 or 카운터어택
	// CombatActionTypeUnknown = 0x04
	CombatActionTypeSkillActive          = 0x10
	CombatActionTypeSkillSuccess         = 0x20
	CombatActionTypeSkillPlayerCharacter = 0x40
)

type CombatActionAttackerOptions uint32

const (
	CombatActionAttackerOptionsUseEffect = 0x400
)

type CombatActionHitOptions uint32

const (
	CombatActionHitOptionsCritical = 0x01
	CombatActionHitOptionsMultiHit = 0x200_0000
)

func ParseCombatActionPackPacket(p *GamePacket) (*CombatActionPackPacket, error) {
	return parseCombatActionPackPacket(p, decodeLocalCN149Damage)
}

func ParseCombatActionPackPacketForHealthEstimate(p *GamePacket) (*CombatActionPackPacket, error) {
	return parseCombatActionPackPacket(p, nil)
}

func parseCombatActionPackPacket(p *GamePacket, decodeCN149 func([]byte, *CombatActionPacketHitInfo) error) (*CombatActionPackPacket, error) {
	msg := p.Msg
	if len(msg) < 7 {
		return nil, fmt.Errorf("ParseCombatActionPackPacket: incomplete header")
	}

	if msg[0].Type() != MessageElemTypeInt {
		return nil, fmt.Errorf("ParseCombatActionPacket: id has unexpected type %v", msg[0].Type())
	}
	if msg[1].Type() != MessageElemTypeInt {
		return nil, fmt.Errorf("ParseCombatActionPacket: prevId has unexpected type %v", msg[1].Type())
	}
	if msg[2].Type() != MessageElemTypeByte {
		return nil, fmt.Errorf("ParseCombatActionPacket: hit has unexpected type %v", msg[2].Type())
	}
	if msg[3].Type() != MessageElemTypeByte {
		return nil, fmt.Errorf("ParseCombatActionPacket: ttype has unexpected type %v", msg[3].Type())
	}
	if msg[4].Type() != MessageElemTypeByte {
		return nil, fmt.Errorf("ParseCombatActionPacket: unk1 has unexpected type %v", msg[4].Type())
	}
	if msg[5].Type() != MessageElemTypeByte {
		return nil, fmt.Errorf("ParseCombatActionPacket: flag has unexpected type %v", msg[5].Type())
	}

	actionPackId := msg[0].Data().(uint32)
	actionPackPrevId := msg[1].Data().(uint32)
	hit := msg[2].Data().(uint8) != 0
	ttype := msg[3].Data().(uint8)
	unk1 := msg[4].Data().(uint8)
	flag := msg[5].Data().(uint8)

	msg = msg[6:]

	// 공격이 막혔을 때?
	if (flag & 0x1) != 0 {
		if len(msg) < 4 {
			return nil, fmt.Errorf("ParseCombatActionPackPacket: incomplete shield header")
		}
		if msg[0].Type() != MessageElemTypeInt {
			return nil, fmt.Errorf("ParseCombatActionPacket: blockedByShieldPosX has unexpected type %v", msg[0].Type())
		}
		if msg[1].Type() != MessageElemTypeInt {
			return nil, fmt.Errorf("ParseCombatActionPacket: blockedByShieldPosY has unexpected type %v", msg[1].Type())
		}
		if msg[2].Type() != MessageElemTypeLong {
			return nil, fmt.Errorf("ParseCombatActionPacket: shieldCasterId has unexpected type %v", msg[2].Type())
		}

		msg = msg[3:]
	}

	if msg[0].Type() != MessageElemTypeInt {
		return nil, fmt.Errorf("ParseCombatActionPacket: subPacketCount has unexpected type %v", msg[0].Type())
	}

	subPacketCount := msg[0].Data().(uint32)
	msg = msg[1:]
	if subPacketCount > uint32(len(msg)/2) {
		return nil, fmt.Errorf("ParseCombatActionPackPacket: incomplete subpacket list")
	}

	// logger.Printf("packet op %x id %x", p.Op, p.Id)
	// logger.Println("id", id, "prevId", prevId, "hit", hit, "ttype", ttype, "unk1", unk1, "flag", flag, "packetCount", subPacketCount)

	v := &CombatActionPackPacket{
		Id:                 p.Id,
		CombatActionId:     actionPackId,
		PrevCombatActionId: actionPackPrevId,
		Hit:                hit,
		Type:               ttype,
		Unk1:               unk1,
		Flag:               flag,
	}

	for i := 0; i < int(subPacketCount); i++ {
		if msg[1].Type() != MessageElemTypeBin {
			err := fmt.Errorf("ParseCombatActionPacket: subPacket has unexpected type %v", msg[1].Type())
			return nil, err
		}

		subPacketBuf := msg[1].Data().([]byte)
		msg = msg[2:]

		op, id, subMsg, err := GamePacketBodyReader(bytes.NewReader(subPacketBuf))
		if err != nil {
			logger.Println("GamePacketBodyReader failed:", err)
			continue
		}

		_, _ = op, id

		// logger.Printf("sub packet id %x op %x", id, op)
		// for i, msg := range subMsg {
		// 	logger.Println("* msg", i, msg.Type(), msg.String())
		// }

		subPacket, err := parseCombatActionPacket(id, subMsg, p.Op == OpcodeCombatActionPackV2, decodeCN149)
		if err != nil {
			if p.Op == OpcodeCombatActionPackV2 {
				reportCN149ParseError.Do(func() { logger.Printf("CN149 combat record 0x%04x skipped: %v", uint32(p.Op), err) })
			} else {
				logger.Println("parseCombatActionPacket failed:", err)
			}
			continue
		}

		v.SubPackets = append(v.SubPackets, subPacket)
	}

	return v, nil
}

func parseCombatActionPacket(id uint64, msg Message, v2 bool, decodeCN149 func([]byte, *CombatActionPacketHitInfo) error) (*CombatActionPacket, error) {
	origMsg := msg
	if len(msg) < 7 {
		return nil, fmt.Errorf("parseCombatActionPacket: incomplete header")
	}

	if msg[0].Type() != MessageElemTypeInt {
		return nil, fmt.Errorf("parseCombatActionPacket: combatActionId has unexpected type %v", msg[0].Type())
	}
	if msg[1].Type() != MessageElemTypeLong {
		return nil, fmt.Errorf("parseCombatActionPacket: entityId has unexpected type %v", msg[1].Type())
	}
	if msg[2].Type() != MessageElemTypeByte {
		return nil, fmt.Errorf("parseCombatActionPacket: type has unexpected type %v", msg[2].Type())
	}
	if msg[3].Type() != MessageElemTypeShort {
		return nil, fmt.Errorf("parseCombatActionPacket: stun has unexpected type %v", msg[3].Type())
	}
	if msg[4].Type() != MessageElemTypeShort {
		return nil, fmt.Errorf("parseCombatActionPacket: skillId has unexpected type %v", msg[4].Type())
	}
	if msg[5].Type() != MessageElemTypeShort {
		return nil, fmt.Errorf("parseCombatActionPacket: subSkillId has unexpected type %v", msg[5].Type())
	}
	if msg[6].Type() != MessageElemTypeShort {
		return nil, fmt.Errorf("parseCombatActionPacket: unk1 has unexpected type %v", msg[6].Type())
	}

	combatActionId := msg[0].Data().(uint32)
	entityId := msg[1].Data().(uint64)
	ttype := CombatActionType(msg[2].Data().(uint8))
	stun := msg[3].Data().(uint16)
	skillId := msg[4].Data().(uint16)
	subSkillId := msg[5].Data().(uint16)
	unk1 := msg[6].Data().(uint16)

	v := &CombatActionPacket{
		Id:             id,
		CombatActionId: combatActionId,
		EntityId:       entityId,
		Type:           ttype,
		Stun:           stun,
		SkillId:        skillId,
		SubSkillId:     subSkillId,
		Unk1:           unk1,
	}

	msg = msg[7:]

	if (ttype & CombatActionTypeAttacker) != 0 {
		if len(msg) < 7 {
			return nil, fmt.Errorf("parseCombatActionPacket: attacker has too few elements")
		}
		if msg[0].Type() != MessageElemTypeLong {
			return nil, fmt.Errorf("parseCombatActionPacket: attacker targetId has unexpected type %v", msg[0].Type())
		}
		if msg[1].Type() != MessageElemTypeInt {
			return nil, fmt.Errorf("parseCombatActionPacket: attacker options has unexpected type %v", msg[1].Type())
		}
		if msg[2].Type() != MessageElemTypeByte {
			return nil, fmt.Errorf("parseCombatActionPacket: attacker usedWeaponSet has unexpected type %v", msg[2].Type())
		}
		if msg[3].Type() != MessageElemTypeByte {
			return nil, fmt.Errorf("parseCombatActionPacket: attacker weaponParameterType has unexpected type %v", msg[3].Type())
		}
		if msg[4].Type() != MessageElemTypeInt {
			return nil, fmt.Errorf("parseCombatActionPacket: attacker unk1 has unexpected type %v", msg[4].Type())
		}
		if msg[5].Type() != MessageElemTypeInt {
			return nil, fmt.Errorf("parseCombatActionPacket: attacker posX has unexpected type %v", msg[5].Type())
		}
		if msg[6].Type() != MessageElemTypeInt {
			return nil, fmt.Errorf("parseCombatActionPacket: attacker posY has unexpected type %v", msg[6].Type())
		}

		targetId := msg[0].Data().(uint64)
		options := CombatActionAttackerOptions(msg[1].Data().(uint32))
		usedWeaponSet := msg[2].Data().(uint8)
		weaponParameterType := msg[3].Data().(uint8)
		unk1 := msg[4].Data().(uint32)
		posX := msg[5].Data().(uint32)
		posY := msg[6].Data().(uint32)

		v.Attacker = &CombatActionPacketAttackerInfo{
			TargetId:            targetId,
			Options:             options,
			UsedWeaponSet:       usedWeaponSet,
			WeaponParameterType: weaponParameterType,
			Unk1:                unk1,
			PosX:                posX,
			PosY:                posY,
		}

		msg = msg[7:]

		if (options & CombatActionAttackerOptionsUseEffect) != 0 {
			if len(msg) >= 1 && msg[0].Type() == MessageElemTypeLong {
				// prop id?
				msg = msg[1:]

				_ = origMsg
				// for i, v := range origMsg {
				// 	logger.Println("* msg", i, v.Type(), v.String())
				// }
			}
		}
	}

	if (ttype & CombatActionTypeTakeHit) != 0 {
		if len(msg) < 4 {
			return nil, fmt.Errorf("parseCombatActionPacket: hit has too few elements")
		}
		if msg[0].Type() != MessageElemTypeInt {
			return nil, fmt.Errorf("parseCombatActionPacket: hit options has unexpected type %v", msg[0].Type())
		}

		options := CombatActionHitOptions(msg[0].Data().(uint32))
		v.Hit = &CombatActionPacketHitInfo{
			Options: options,
		}

		msg = msg[1:]
		if v2 && msg[0].Type() == MessageElemTypeByte {
			if err := parseCN149Hit(msg, v.Hit, decodeCN149); err != nil {
				return nil, err
			}
			return v, nil
		}

		// Legacy hits have two integers and two position deltas before the hit count.
		const hitCountIndex = 4

		if msg[0].Type() == MessageElemTypeFloat {
			if msg[1].Type() != MessageElemTypeFloat {
				return nil, fmt.Errorf("parseCombatActionPacket: hit wound has unexpected type %v", msg[1].Type())
			}
			if msg[2].Type() != MessageElemTypeInt {
				return nil, fmt.Errorf("parseCombatActionPacket: hit manaDamage has unexpected type %v", msg[2].Type())
			}

			v.Hit.Damage = msg[0].Data().(float32)
			v.Hit.Wound = msg[1].Data().(float32)
			v.Hit.ManaDamage = msg[2].Data().(uint32)

			msg = msg[3:]
		} else if msg[0].Type() == MessageElemTypeByte {
			// isEncrypted, encryptedDataLen, encryptedData
			if msg[1].Type() != MessageElemTypeInt {
				return nil, fmt.Errorf("parseCombatActionPacket: hit encryptedDataLen has unexpected type %v", msg[1].Type())
			}

			if msg[2].Type() != MessageElemTypeBin {
				return nil, fmt.Errorf("parseCombatActionPacket: hit encryptedData has unexpected type %v", msg[2].Type())
			}

			encryptedData := msg[2].Data().([]byte)
			if len(encryptedData) == 0 || uint32(len(encryptedData)) != msg[1].Data().(uint32) {
				return nil, fmt.Errorf("parseCombatActionPacket: invalid encrypted hit length %d", len(encryptedData))
			}
			if len(encryptedData)%aes.BlockSize != 0 {
				return nil, fmt.Errorf("parseCombatActionPacket: invalid legacy encrypted hit length %d", len(encryptedData))
			}
			v.Hit.Damage, v.Hit.Wound, v.Hit.ManaDamage, _ = koreaDamageDecrypt(encryptedData)

			msg = msg[3:]
		} else {
			return nil, fmt.Errorf("parseCombatActionPacket: hit damage has unexpected type %v", msg[0].Type())
		}

		if (options&CombatActionHitOptionsMultiHit) != 0 && len(msg) >= hitCountIndex+4 {
			// hit count, unk2, unk3, unk4
			if msg[hitCountIndex].Type() == MessageElemTypeInt {
				v.Hit.MultiHitCount = msg[hitCountIndex].Data().(uint32)
			}
		}
	}

	/*
		if len(msg) > 0 {
			logger.Println("ttype ", ttype)
			if v.Attacker != nil {
				logger.Println("attacker options", v.Attacker.Options)
			}
			if v.Hit != nil {
				logger.Println("hit options", v.Hit.Options)
			}
			for i, msg := range msg {
				logger.Println("* msg", i, msg.Type(), msg.String())
			}
		}
	*/

	return v, nil
}
