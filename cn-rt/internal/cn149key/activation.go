// Package cn149key manages the private activation text for CN149 damage.
package cn149key

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
)

const (
	KeySize = 32
	prefix  = "CN149-V1."
)

type Config [KeySize + aes.BlockSize]byte

var ErrInvalidActivation = errors.New("invalid CN149 activation text or unlock code")

// ParseLegacyConfig reads the JSON format used by the independent private setup.
func ParseLegacyConfig(data []byte) (Config, error) {
	var source struct {
		KeyASCII string `json:"key_ascii"`
		IVHex    string `json:"iv_hex"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), &source); err != nil {
		return Config{}, errors.New("invalid CN149 decoder configuration JSON")
	}
	if len(source.KeyASCII) != KeySize || strings.IndexFunc(source.KeyASCII, func(r rune) bool { return r > 127 }) >= 0 {
		return Config{}, errors.New("the CN149 key must contain 32 ASCII bytes")
	}
	iv, err := hex.DecodeString(source.IVHex)
	if err != nil || len(iv) != aes.BlockSize {
		return Config{}, errors.New("the CN149 IV must contain 16 hexadecimal-encoded bytes")
	}
	var config Config
	copy(config[:KeySize], source.KeyASCII)
	copy(config[KeySize:], iv)
	return config, nil
}

// Seal issues a portable activation text and an independent random unlock code.
// Both values are needed to recover the decoder parameters.
func Seal(config Config) (text string, unlockCode string, err error) {
	var key [KeySize]byte
	defer clear(key[:])
	if _, err = rand.Read(key[:]); err != nil {
		return "", "", err
	}
	aead, err := newActivationCipher(key[:])
	if err != nil {
		return "", "", err
	}
	sealed := aead.Seal(nil, nil, config[:], []byte(prefix))
	return prefix + base64.RawURLEncoding.EncodeToString(sealed), base64.RawURLEncoding.EncodeToString(key[:]), nil
}

func Open(text, unlockCode string) (Config, error) {
	var config Config
	encoding := base64.RawURLEncoding.Strict()
	unlockCode = strings.TrimSpace(unlockCode)
	if len(unlockCode) != encoding.EncodedLen(KeySize) {
		return Config{}, ErrInvalidActivation
	}
	key, err := encoding.DecodeString(unlockCode)
	defer clear(key)
	if err != nil || len(key) != KeySize {
		return Config{}, ErrInvalidActivation
	}
	aead, err := newActivationCipher(key)
	if err != nil {
		return Config{}, ErrInvalidActivation
	}
	payload, ok := strings.CutPrefix(strings.TrimSpace(text), prefix)
	if !ok || len(payload) != encoding.EncodedLen(len(config)+aead.Overhead()) {
		return Config{}, ErrInvalidActivation
	}
	sealed, err := encoding.DecodeString(payload)
	if err != nil {
		return Config{}, ErrInvalidActivation
	}
	plain, err := aead.Open(config[:0], nil, sealed, []byte(prefix))
	if err != nil || len(plain) != len(config) {
		return Config{}, ErrInvalidActivation
	}
	return config, nil
}

func newActivationCipher(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}
