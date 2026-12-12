package cn149key

import (
	"crypto/ecdh"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	configFile = "cn149-damage.dpapi"
	deviceFile = "cn149-device.dpapi"
)

func LoadConfig(dir string) (Config, error) {
	plain, err := readProtectedFile(filepath.Join(dir, configFile))
	if err != nil {
		return Config{}, err
	}
	defer clear(plain)
	if len(plain) != len(Config{}) {
		return Config{}, errors.New("invalid protected CN149 configuration length")
	}
	return Config(plain), nil
}

func SaveConfig(dir string, config *Config) error {
	return writeProtectedFile(filepath.Join(dir, configFile), config[:], true)
}

// Serialize the first read/create within this process. Separate processes
// still compete using the existing atomic, non-replacing MoveFileEx.
var deviceCodeMu sync.Mutex

func LocalDeviceCode() (string, error) {
	deviceCodeMu.Lock()
	defer deviceCodeMu.Unlock()
	dir, err := PrivateDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, deviceFile)
	privateKey, err := readDeviceKey(path)
	if errors.Is(err, os.ErrNotExist) {
		privateKey, err = createDeviceKey(path)
	}
	if err != nil {
		return "", err
	}
	return DeviceCode(privateKey.PublicKey()), nil
}

func OpenLocalActivation(activation string) (Config, error) {
	dir, err := PrivateDir()
	if err != nil {
		return Config{}, err
	}
	privateKey, err := readDeviceKey(filepath.Join(dir, deviceFile))
	if err != nil {
		return Config{}, err
	}
	return OpenForDevice(activation, privateKey)
}

func readDeviceKey(path string) (*ecdh.PrivateKey, error) {
	data, err := readProtectedFile(path)
	// Windows can expose the final name before a concurrent rename releases
	// its handle. Retry only this transient error, never replace the key.
	for delay := 5 * time.Millisecond; errors.Is(err, windows.ERROR_SHARING_VIOLATION) && delay <= 80*time.Millisecond; delay *= 2 {
		time.Sleep(delay)
		data, err = readProtectedFile(path)
	}
	if err != nil {
		return nil, err
	}
	defer clear(data)
	return ecdh.X25519().NewPrivateKey(data)
}

func createDeviceKey(path string) (*ecdh.PrivateKey, error) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	data := key.Bytes()
	defer clear(data)
	if err := writeProtectedFile(path, data, false); err != nil {
		// Another Dilmeter process may have created this identity first.
		if errors.Is(err, os.ErrExist) || errors.Is(err, windows.ERROR_ALREADY_EXISTS) || errors.Is(err, windows.ERROR_FILE_EXISTS) {
			return readDeviceKey(path)
		}
		return nil, err
	}
	return key, nil
}

func readProtectedFile(path string) ([]byte, error) {
	protected, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	in := windows.DataBlob{Size: uint32(len(protected)), Data: unsafe.SliceData(protected)}
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	plain := unsafe.Slice(out.Data, int(out.Size))
	defer clear(plain)
	return slices.Clone(plain), nil
}

func writeProtectedFile(path string, plain []byte, replace bool) error {
	in := windows.DataBlob{Size: uint32(len(plain)), Data: unsafe.SliceData(plain)}
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".cn149-private-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(unsafe.Slice(out.Data, int(out.Size)))
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	source, err := windows.UTF16PtrFromString(file.Name())
	if err != nil {
		return err
	}
	target, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	flags := uint32(windows.MOVEFILE_WRITE_THROUGH)
	if replace {
		flags |= windows.MOVEFILE_REPLACE_EXISTING
	}
	return windows.MoveFileEx(source, target, flags)
}
