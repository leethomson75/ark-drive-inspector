package ui

import (
	"encoding/csv"
	"fmt"
	"io"

	"github.com/leethomson75/ark-drive-inspector/internal/smart"
	"github.com/leethomson75/ark-drive-inspector/internal/space"
)

// writeDrivesCSV writes the Health tab's drive list as CSV to w. Errors
// are swallowed deliberately, same reasoning as ark-ip-scanner's
// writeDevicesCSV: a failed export of a result that's trivial to
// re-generate isn't worth a second error dialog on top of the file-save
// dialog's own.
func writeDrivesCSV(w io.Writer, drives []smart.Drive) {
	cw := csv.NewWriter(w)
	defer cw.Flush()

	_ = cw.Write([]string{"Drive", "Model", "Serial", "Firmware", "Interface", "Size", "Temperature (C)", "Status", "Status Reason", "Error"})
	for _, d := range drives {
		temp := ""
		if d.TemperatureC > 0 {
			temp = fmt.Sprintf("%d", d.TemperatureC)
		}
		_ = cw.Write([]string{
			fmt.Sprintf("PhysicalDrive%d", d.Index),
			d.Model, d.Serial, d.Firmware, string(d.Interface),
			formatBytes(int64(d.SizeBytes)), temp,
			string(d.Status), d.StatusReason, d.ReadErr,
		})
	}
}

// writeLargestFilesCSV writes the Space tab's largest-files list as CSV
// to w.
func writeLargestFilesCSV(w io.Writer, files []space.FileEntry) {
	cw := csv.NewWriter(w)
	defer cw.Flush()

	_ = cw.Write([]string{"Path", "Size (bytes)", "Size"})
	for _, f := range files {
		_ = cw.Write([]string{f.Path, fmt.Sprintf("%d", f.SizeBytes), formatBytes(f.SizeBytes)})
	}
}
