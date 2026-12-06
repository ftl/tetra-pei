//go:build linux

package serial

import (
	"io"
	"os"
	"strings"
	"syscall"

	"github.com/hedhyw/Go-Serial-Detector/pkg/v1/serialdet"
)

func ListDevices() ([]SerialDevice, error) {
	devices, err := serialdet.List()
	if err != nil {
		return nil, err
	}

	result := make([]SerialDevice, len(devices))

	for i, device := range devices {
		result[i] = SerialDevice{
			Description: device.Description(),
			Filename:    device.Path(),
		}
	}

	return result, nil
}

func FindRadioPortName() (string, error) {
	devices, err := serialdet.List()
	if err != nil {
		return "", err
	}

	for _, device := range devices {
		description := strings.ToLower(device.Description())
		if strings.Contains(description, "tetra_pei_interface") {
			return device.Path(), nil
		}
	}

	return "", NoPEIFound
}

// setNonblock sets the given device into non-blocking mode
// jacobsa/go-serial clears O_NONBLOCK in a way that the Go netpoller does not realize it. This leads to Close blocking until the pending Read returns.
func setNonblock(device io.ReadWriteCloser) error {
	file, ok := device.(*os.File)
	if !ok {
		return nil
	}
	conn, err := file.SyscallConn()
	if err != nil {
		return err
	}
	var nonblockErr error
	err = conn.Control(func(fd uintptr) {
		nonblockErr = syscall.SetNonblock(int(fd), true)
	})
	if err != nil {
		return err
	}
	return nonblockErr
}
