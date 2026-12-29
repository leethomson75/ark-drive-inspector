//go:build windows

package space

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// listVolumeRoots enumerates the drive letters currently mounted (via
// GetLogicalDrives, a bitmask with bit 0 = A:, bit 1 = B:, etc.) and
// returns each as a root path like "C:\\". Network drives and anything
// else GetLogicalDrives reports are included too -- the Space tab lets the
// person pick which one to scan, so there's no need to filter here.
func listVolumeRoots() ([]string, error) {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil, fmt.Errorf("GetLogicalDrives: %w", err)
	}
	var roots []string
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) != 0 {
			roots = append(roots, fmt.Sprintf("%c:\\", 'A'+i))
		}
	}
	return roots, nil
}
