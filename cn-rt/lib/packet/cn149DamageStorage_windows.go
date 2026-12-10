package packet

import "gitlab.com/prilus/mabidilmeter/internal/cn149key"

func loadProtectedCN149DamageDecoder(dir string) (*cn149DamageDecoder, error) {
	config, err := cn149key.LoadConfig(dir)
	if err != nil {
		return nil, err
	}
	defer clear(config[:])
	return newCN149DamageDecoder(config[:])
}

// InstallCN149DamageConfig saves the parameters to the current Windows user's
// protected storage and applies them immediately to new combat packets.
func InstallCN149DamageConfig(config cn149key.Config) error {
	defer clear(config[:])
	decoder, err := newCN149DamageDecoder(config[:])
	if err != nil {
		return err
	}
	dir, err := cn149key.PrivateDir()
	if err != nil {
		return err
	}
	if err := cn149key.SaveConfig(dir, &config); err != nil {
		return err
	}
	importedCN149DamageDecoder.Store(decoder)
	return nil
}
