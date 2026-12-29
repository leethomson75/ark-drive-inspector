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

// getVolumeSpace calls GetDiskFreeSpaceEx, which reports space for
// whatever volume path lives on -- path doesn't have to be a volume root
// itself. Of its three out-parameters we use the second (the volume's
// true total size) and third (its true total free space); the first
// (free space available to the calling user specifically, which can be
// lower under per-user disk quotas) isn't what a "Total/Used/Free"
// header is after here.
func getVolumeSpace(path string) (VolumeSpace, error) {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return VolumeSpace{}, fmt.Errorf("UTF16PtrFromString(%s): %w", path, err)
	}
	var freeToCaller, total, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(pathPtr, &freeToCaller, &total, &totalFree); err != nil {
		return VolumeSpace{}, fmt.Errorf("GetDiskFreeSpaceEx(%s): %w", path, err)
	}
	return VolumeSpace{TotalBytes: int64(total), FreeBytes: int64(totalFree)}, nil
}
