//go:build !linux

package serial

import "io"

func ListDevices() ([]SerialDevice, error) {
	// no-op for other OSes
	return []SerialDevice{}, nil
}

func FindRadioPortName() (string, error) {
	// no-op for other OSes
	return "", NoPEIFound
}

func setNonblock(io.ReadWriteCloser) error {
	return nil
}
