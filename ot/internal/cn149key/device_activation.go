package cn149key

import (
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	devicePrefix           = "CN149-DEVICE1."
	deviceActivationPrefix = "CN149-V2."
	x25519Size             = 32
	gcmOverhead            = 12 + 16
)

func PrivateDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "Dilmeter", "private"), nil
}

// DeviceCode represents only the X25519 public key. The private key stays on
// the receiving machine.
func DeviceCode(publicKey *ecdh.PublicKey) string {
	return devicePrefix + base64.RawURLEncoding.EncodeToString(publicKey.Bytes())
}

func SealForDevice(config Config, deviceCode string) (string, error) {
	recipientBytes, err := decodeDeviceText(deviceCode, devicePrefix, x25519Size)
	if err != nil {
		return "", errors.New("invalid CN149 device code")
	}
	recipient, err := ecdh.X25519().NewPublicKey(recipientBytes)
	if err != nil {
		return "", errors.New("invalid CN149 device public key")
	}
	sender, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", err
	}
	senderBytes := sender.PublicKey().Bytes()
	context := deviceActivationPrefix + string(senderBytes) + string(recipientBytes)
	aead, err := deviceCipher(sender, recipient, context)
	if err != nil {
		return "", errors.New("cannot encrypt to the CN149 device public key")
	}
	sealed := aead.Seal(senderBytes, nil, config[:], []byte(context))
	return deviceActivationPrefix + base64.RawURLEncoding.EncodeToString(sealed), nil
}

func OpenForDevice(activation string, recipient *ecdh.PrivateKey) (Config, error) {
	var config Config
	sealed, err := decodeDeviceText(activation, deviceActivationPrefix, x25519Size+len(config)+gcmOverhead)
	if err != nil {
		return Config{}, err
	}
	senderBytes := sealed[:x25519Size]
	sender, err := ecdh.X25519().NewPublicKey(senderBytes)
	if err != nil {
		return Config{}, ErrInvalidActivation
	}
	context := deviceActivationPrefix + string(senderBytes) + string(recipient.PublicKey().Bytes())
	aead, err := deviceCipher(recipient, sender, context)
	if err != nil {
		return Config{}, ErrInvalidActivation
	}
	if _, err := aead.Open(config[:0], nil, sealed[x25519Size:], []byte(context)); err != nil {
		return Config{}, ErrInvalidActivation
	}
	return config, nil
}

func deviceCipher(privateKey *ecdh.PrivateKey, peer *ecdh.PublicKey, context string) (cipher.AEAD, error) {
	sharedSecret, err := privateKey.ECDH(peer)
	if err != nil {
		return nil, err
	}
	defer clear(sharedSecret)
	key, err := hkdf.Key(sha256.New, sharedSecret, nil, context, KeySize)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	return newActivationCipher(key)
}

func decodeDeviceText(text, prefix string, size int) ([]byte, error) {
	payload, ok := strings.CutPrefix(strings.TrimSpace(text), prefix)
	encoding := base64.RawURLEncoding.Strict()
	if !ok || len(payload) != encoding.EncodedLen(size) {
		return nil, ErrInvalidActivation
	}
	data, err := encoding.DecodeString(payload)
	if err != nil || len(data) != size {
		return nil, ErrInvalidActivation
	}
	return data, nil
}
