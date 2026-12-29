//go:build !windows

package space

// listVolumeRoots on non-Windows just offers "/" -- the real distributed
// app is Windows-only; this exists purely so the package builds and tests
// here in the sandbox.
func listVolumeRoots() ([]string, error) {
	return []string{"/"}, nil
}
