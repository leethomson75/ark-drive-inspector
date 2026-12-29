//go:build !windows

package smart

import "errors"

// ListDrives is only implemented on Windows (the real distributed app is
// Windows-only; this stub exists purely so the package builds and tests on
// any other platform -- see drive_windows.go for the actual
// DeviceIoControl-based implementation).
func ListDrives() ([]Drive, error) {
	return nil, errors.New("drive enumeration is only supported on Windows")
}
