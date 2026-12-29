// Command ark-drive-inspector is a Windows desktop tool for RCS Technologies
// engineers: it shows each physical drive's SMART/NVMe health and lets you
// see what's actually taking up space on a drive (folder sizes, largest
// files).
//
// Reading a drive's SMART data means opening the physical device directly
// (\\.\PhysicalDriveN), which Windows only allows an elevated process to
// do -- so unlike ark-ip-scanner, this one requires administrator rights.
// That's declared in app.manifest (requireAdministrator), which makes
// Windows show the UAC prompt automatically on launch; there's no
// relaunch-and-elevate dance to write in Go.
package main

import (
	"github.com/leethomson75/ark-drive-inspector/internal/ui"
)

func main() {
	ui.Run()
}
