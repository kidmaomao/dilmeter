package packet

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestCN149EncryptedDamage(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "cn149-damage.json")
	// An independent synthetic vector uses this test-only key and IV.
	if err := os.WriteFile(configPath, []byte(`{"key_ascii":"tttttttttttttttttttttttttttttttt","iv_hex":"00112233445566778899aabbccddeeff"}`), 0600); err != nil {
		t.Fatal(err)
	}
	decoder, err := loadCN149DamageDecoder(configPath)
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := hex.DecodeString("5a0841985e678ed6c2da461ddc53edbd794aac46a18d51a3d2740d54d6a04006")
	if err != nil {
		t.Fatal(err)
	}
	tail := Message{
		NewMessageElemInt(0), NewMessageElemFloat(359), NewMessageElemFloat(-306),
		NewMessageElemFloat(45), NewMessageElemFloat(28), NewMessageElemInt(1),
		NewMessageElemInt(7), NewMessageElemInt(170), NewMessageElemInt(0), NewMessageElemInt(0),
	}
	options := CombatActionHitOptions(CombatActionHitOptionsMultiHit | CombatActionHitOptionsCritical | 0x01000000)
	msg := append(Message{NewMessageElemByte(1), NewMessageElemInt(32), NewMessageElemBin(ciphertext)}, tail...)

	for range 2 {
		hit := CombatActionPacketHitInfo{Options: options}
		if err := parseCN149Hit(msg, &hit, decoder.decode); err != nil {
			t.Fatal(err)
		}
		if hit.Damage != 9865.125 || hit.Wound != 6.5 || hit.ManaDamage != 12 || hit.MultiHitCount != 7 {
			t.Fatalf("unexpected decoded damage: %+v", hit)
		}
	}

	hit := CombatActionPacketHitInfo{Options: options}
	if err := parseCN149Hit(msg[:4], &hit, decoder.decode); err != nil || hit.Damage != 9865.125 || hit.MultiHitCount != 0 {
		t.Fatalf("truncated optional metadata changed the base hit: %+v, %v", hit, err)
	}

	for _, bad := range []Message{
		{NewMessageElemByte(2)},
		{NewMessageElemByte(1), NewMessageElemInt(16), NewMessageElemBin(ciphertext)},
		{NewMessageElemByte(1), NewMessageElemInt(32), NewMessageElemBin(ciphertext[:31])},
	} {
		if err := parseCN149Hit(bad, &CombatActionPacketHitInfo{}, decoder.decode); err == nil {
			t.Fatal("accepted invalid CN149 encoding or block length")
		}
	}

	estimated := CombatActionPacketHitInfo{Options: options}
	if err := parseCN149Hit(msg, &estimated, nil); err != nil || !estimated.NeedsHealthDelta ||
		estimated.Damage != 0 || estimated.MultiHitCount != 7 {
		t.Fatalf("estimated hit metadata was not preserved: %+v, %v", estimated, err)
	}

	corrupt := append([]byte(nil), ciphertext...)
	corrupt[0] ^= 1
	if err := decoder.decode(corrupt, &CombatActionPacketHitInfo{}); err == nil {
		t.Fatal("accepted invalid CN149 zero padding")
	}

	if _, err := loadCN149DamageDecoder(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("accepted missing decoder configuration")
	}
}

func TestCN149PlaintextHit(t *testing.T) {
	msg := Message{
		NewMessageElemInt(100), NewMessageElemLong(200), NewMessageElemByte(CombatActionTypeTakeHit),
		NewMessageElemShort(1500), NewMessageElemShort(23002), NewMessageElemShort(8), NewMessageElemShort(0),
		NewMessageElemInt(CombatActionHitOptionsMultiHit | CombatActionHitOptionsCritical),
		NewMessageElemByte(0), NewMessageElemFloat(666.875), NewMessageElemFloat(2.5), NewMessageElemInt(9), NewMessageElemInt(17),
		NewMessageElemFloat(359), NewMessageElemFloat(-306),
		NewMessageElemInt(3), NewMessageElemInt(170), NewMessageElemInt(0), NewMessageElemInt(0),
	}
	hit, err := parseCombatActionPacket(200, msg, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if hit.EntityId != 200 || hit.Hit == nil || hit.Hit.Damage != 666.875 || hit.Hit.Wound != 2.5 ||
		hit.Hit.ManaDamage != 9 || hit.Hit.Options&CombatActionHitOptionsCritical == 0 || hit.Hit.MultiHitCount != 3 {
		t.Fatalf("unexpected CN149 plaintext hit: %+v, hit info %+v", hit, hit.Hit)
	}
}
