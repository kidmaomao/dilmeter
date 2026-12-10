package packet

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"gitlab.com/prilus/mabidilmeter/internal/cn149key"
)

func TestCN149ProtectedConfigReload(t *testing.T) {
	dir := t.TempDir()
	for _, synthetic := range []byte{0x31, 0x32} {
		var config cn149key.Config
		copy(config[:], bytes.Repeat([]byte{synthetic}, len(config)))
		if err := cn149key.SaveConfig(dir, &config); err != nil {
			t.Fatal(err)
		}

		stored, err := os.ReadFile(filepath.Join(dir, "cn149-damage.dpapi"))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(stored, config[:cn149key.KeySize]) {
			t.Fatal("protected configuration contains the plaintext key")
		}

		reloaded, err := loadProtectedCN149DamageDecoder(dir)
		if err != nil {
			t.Fatal(err)
		}
		expected, err := newCN149DamageDecoder(config[:])
		if err != nil {
			t.Fatal(err)
		}
		var gotBlock, wantBlock, zeroBlock [16]byte
		reloaded.block.Encrypt(gotBlock[:], zeroBlock[:])
		expected.block.Encrypt(wantBlock[:], zeroBlock[:])
		if gotBlock != wantBlock || reloaded.iv != expected.iv {
			t.Fatal("reloaded parameters do not match the saved parameters")
		}
	}
}
