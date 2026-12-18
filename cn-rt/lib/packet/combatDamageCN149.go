package packet

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"gitlab.com/prilus/mabidilmeter/internal/cn149key"
)

const cn149DamageBlockSize = 2 * aes.BlockSize

type cn149DamageDecoder struct {
	block cipher.Block
	iv    [aes.BlockSize]byte
}

var importedCN149DamageDecoder atomic.Pointer[cn149DamageDecoder]

var initialCN149DamageDecoder = sync.OnceValues(readSavedCN149DamageDecoder)

func readSavedCN149DamageDecoder() (*cn149DamageDecoder, error) {
	dir, err := cn149key.PrivateDir()
	if err != nil {
		return nil, err
	}
	decoder, err := loadProtectedCN149DamageDecoder(dir)
	if !errors.Is(err, os.ErrNotExist) {
		return decoder, err
	}
	return loadCN149DamageDecoder(filepath.Join(dir, "cn149-damage.json"))
}

var reportCN149ParseError sync.Once

func localCN149DamageDecoder() (*cn149DamageDecoder, error) {
	if decoder := importedCN149DamageDecoder.Load(); decoder != nil {
		return decoder, nil
	}
	return initialCN149DamageDecoder()
}

func loadCN149DamageDecoder(path string) (*cn149DamageDecoder, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("CN149 decoder configuration is missing")
	}
	if err != nil {
		return nil, errors.New("cannot read the private CN149 decoder configuration")
	}
	defer clear(data)
	config, err := cn149key.ParseLegacyConfig(data)
	if err != nil {
		return nil, err
	}
	defer clear(config[:])
	return newCN149DamageDecoder(config[:])
}

func newCN149DamageDecoder(config []byte) (*cn149DamageDecoder, error) {
	block, err := aes.NewCipher(config[:cn149key.KeySize])
	if err != nil {
		return nil, errors.New("cannot initialize the CN149 AES cipher")
	}
	return &cn149DamageDecoder{block: block, iv: [aes.BlockSize]byte(config[cn149key.KeySize:])}, nil
}

// Settings must reflect this Windows user's current storage, even if a
// different client activated it after our first (cached) lookup failed.
// Packet processing continues to use the in-memory decoder.
func HasCN149DamageConfig() bool {
	_, err := readSavedCN149DamageDecoder()
	return err == nil
}

// UseSavedCN149DamageConfig revalidates the saved configuration on explicit
// selection. It never writes or replaces the user's protected file.
func UseSavedCN149DamageConfig() bool {
	decoder, err := readSavedCN149DamageDecoder()
	if err != nil {
		return false
	}
	importedCN149DamageDecoder.Store(decoder)
	return true
}

func decodeLocalCN149Damage(data []byte, hit *CombatActionPacketHitInfo) error {
	decoder, err := localCN149DamageDecoder()
	if err != nil {
		return err
	}
	return decoder.decode(data, hit)
}

func (d *cn149DamageDecoder) decode(data []byte, hit *CombatActionPacketHitInfo) error {
	if len(data) != cn149DamageBlockSize {
		return errors.New("unexpected CN149 ciphertext length")
	}
	var plain [cn149DamageBlockSize]byte
	cipher.NewCBCDecrypter(d.block, d.iv[:]).CryptBlocks(plain[:], data)
	var padding [aes.BlockSize]byte
	if !bytes.Equal(plain[aes.BlockSize:], padding[:]) {
		return errors.New("unexpected CN149 damage padding")
	}
	damage := math.Float32frombits(binary.LittleEndian.Uint32(plain[0:4]))
	wound := math.Float32frombits(binary.LittleEndian.Uint32(plain[4:8]))
	if !finiteCN149Damage(damage) || !finiteCN149Damage(wound) {
		return errors.New("non-finite CN149 damage or wound")
	}
	hit.Damage = damage
	hit.Wound = wound
	hit.ManaDamage = binary.LittleEndian.Uint32(plain[8:12])
	return nil
}

func parseCN149Hit(msg Message, hit *CombatActionPacketHitInfo, decrypt func([]byte, *CombatActionPacketHitInfo) error) error {
	switch encoding := msg[0].Data().(uint8); encoding {
	case 0:
		if len(msg) < 5 || msg[1].Type() != MessageElemTypeFloat || msg[2].Type() != MessageElemTypeFloat ||
			msg[3].Type() != MessageElemTypeInt || msg[4].Type() != MessageElemTypeInt {
			return errors.New("incomplete or invalid CN149 plaintext hit")
		}
		damage := msg[1].Data().(float32)
		wound := msg[2].Data().(float32)
		if !finiteCN149Damage(damage) || !finiteCN149Damage(wound) {
			return errors.New("non-finite CN149 damage or wound")
		}
		hit.Damage = damage
		hit.Wound = wound
		hit.ManaDamage = msg[3].Data().(uint32)
		msg = msg[5:]
	case 1:
		if len(msg) < 3 || msg[1].Type() != MessageElemTypeInt || msg[2].Type() != MessageElemTypeBin {
			return errors.New("incomplete or invalid CN149 encrypted hit")
		}
		data := msg[2].Data().([]byte)
		if msg[1].Data().(uint32) != cn149DamageBlockSize || len(data) != cn149DamageBlockSize {
			return errors.New("unexpected CN149 declared or actual ciphertext length")
		}
		if decrypt == nil {
			hit.NeedsHealthDelta = true
		} else if err := decrypt(data, hit); err != nil {
			return err
		}
		msg = msg[3:]
	default:
		return fmt.Errorf("unsupported CN149 damage encoding %d", encoding)
	}

	if hit.Options&CombatActionHitOptionsMultiHit != 0 {
		hit.MultiHitCount = cn149MultiHitCount(msg, hit.Options)
	}
	return nil
}

func finiteCN149Damage(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func cn149MultiHitCount(msg Message, options CombatActionHitOptions) uint32 {
	if len(msg) > 0 && msg[0].Type() == MessageElemTypeInt {
		msg = msg[1:]
	}
	if len(msg) < 2 || msg[0].Type() != MessageElemTypeFloat || msg[1].Type() != MessageElemTypeFloat {
		return 0
	}
	msg = msg[2:]
	const extraPositionFlags = 0x01078F00
	if options&extraPositionFlags != 0 && len(msg) >= 3 &&
		msg[0].Type() == MessageElemTypeFloat && msg[1].Type() == MessageElemTypeFloat && msg[2].Type() == MessageElemTypeInt {
		msg = msg[3:]
	}
	if len(msg) < 4 || msg[0].Type() != MessageElemTypeInt || msg[1].Type() != MessageElemTypeInt ||
		msg[2].Type() != MessageElemTypeInt || msg[3].Type() != MessageElemTypeInt {
		return 0
	}
	return msg[0].Data().(uint32)
}
