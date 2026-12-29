package ui

import "fmt"

// formatBytes renders a byte count the way an engineer actually wants to
// read it -- "4.2 GB" rather than "4,509,715,660 bytes" -- using decimal
// (1000-based) units to match what a drive's own label and Windows'
// "Properties" dialog both show, rather than binary (1024-based) ones.
func formatBytes(n int64) string {
	if n < 0 {
		return "-"
	}
	const unit = 1000.0
	units := []string{"B", "KB", "MB", "GB", "TB", "PB"}
	f := float64(n)
	i := 0
	for f >= unit && i < len(units)-1 {
		f /= unit
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d %s", n, units[0])
	}
	return fmt.Sprintf("%.1f %s", f, units[i])
}
