//go:build !windows

package space

import "errors"

// listVolumeRoots on non-Windows just offers "/" -- the real distributed
// app is Windows-only; this exists purely so the package builds and tests
// here in the sandbox.
func listVolumeRoots() ([]string, error) {
	return []string{"/"}, nil
}

// getVolumeSpace has no non-Windows implementation -- the real app only
// ships for Windows, and this exists purely so the package builds here.
func getVolumeSpace(path string) (VolumeSpace, error) {
	return VolumeSpace{}, errors.New("volume space info is only available on Windows")
}
