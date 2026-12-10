//go:build !windows

package packet

import (
	"errors"
	"os"

	"gitlab.com/prilus/mabidilmeter/internal/cn149key"
)

func loadProtectedCN149DamageDecoder(string) (*cn149DamageDecoder, error) {
	return nil, os.ErrNotExist
}

func InstallCN149DamageConfig(cn149key.Config) error {
	return errors.New("importing a CN149 key requires Windows")
}
