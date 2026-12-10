//go:build !windows

package cn149key

import "errors"

var errLocalActivationUnsupported = errors.New("device activation requires Windows")

func LocalDeviceCode() (string, error) {
	return "", errLocalActivationUnsupported
}

func OpenLocalActivation(string) (Config, error) {
	return Config{}, errLocalActivationUnsupported
}
