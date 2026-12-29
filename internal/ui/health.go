package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/leethomson75/ark-drive-inspector/internal/crashlog"
	"github.com/leethomson75/ark-drive-inspector/internal/smart"
)

const (
	healthColDrive     = 0
	healthColModel     = 1
	healthColSerial    = 2
	healthColInterface = 3
	healthColSize      = 4
	healthColTemp      = 5
	healthColStatus    = 6
	healthColDetails   = 7
	healthColCount     = 8
)

var healthColumnTitles = [healthColCount]string{"Drive", "Model", "Serial", "Interface", "Size", "Temp", "Status", ""}

func (s *appState) buildHealthTab() fyne.CanvasObject {
	s.healthTable = widget.NewTableWithHeaders(
		func() (int, int) {
			s.healthMu.Lock()
			defer s.healthMu.Unlock()
			return len(s.drives), healthColCount
		},
		func() fyne.CanvasObject {
			return container.NewStack()
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			s.updateHealthCell(id, obj.(*fyne.Container))
		},
	)
	s.healthTable.ShowHeaderColumn = false
	s.healthTable.CreateHeader = func() fyne.CanvasObject {
		return widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	}
	s.healthTable.UpdateHeader = func(id widget.TableCellID, obj fyne.CanvasObject) {
		if id.Col < 0 || id.Col >= len(healthColumnTitles) {
			return
		}
		obj.(*widget.Label).SetText(healthColumnTitles[id.Col])
	}
	widths := map[int]float32{
		healthColDrive: 90, healthColModel: 240, healthColSerial: 160,
		healthColInterface: 100, healthColSize: 90, healthColTemp: 70,
		healthColStatus: 90, healthColDetails: 90,
	}
	for col, width := range widths {
		s.healthTable.SetColumnWidth(col, width)
	}

	s.healthStatus = widget.NewLabel("Ready. Click \"Scan drives\" to read drive health.")
	s.healthScanBtn = widget.NewButtonWithIcon("Scan drives", nil, func() {
		go s.runHealthScan()
	})
	exportBtn := widget.NewButton("Export CSV...", func() {
		s.exportDrivesCSV()
	})

	note := widget.NewLabel("Reading SMART/NVMe health data requires administrator rights (this app requests them on launch).")
	note.Wrapping = fyne.TextWrapWord

	toolbar := container.NewVBox(
		container.NewHBox(s.healthScanBtn, layoutSpacer(), exportBtn),
		note,
	)
	bottom := container.NewVBox(s.healthStatus)
	return container.NewBorder(toolbar, bottom, nil, nil, s.healthTable)
}

func (s *appState) runHealthScan() {
	defer crashlog.Recover("runHealthScan")

	s.healthMu.Lock()
	if s.healthScanning {
		s.healthMu.Unlock()
		return
	}
	s.healthScanning = true
	s.healthMu.Unlock()

	fyne.Do(func() {
		s.healthScanBtn.Disable()
		s.healthStatus.SetText("Reading drive health...")
	})

	drives, err := smart.ListDrives()

	s.healthMu.Lock()
	s.drives = drives
	s.healthScanning = false
	s.healthMu.Unlock()

	fyne.Do(func() {
		s.healthTable.Refresh()
		s.healthScanBtn.Enable()
		if err != nil {
			s.healthStatus.SetText("Scan failed: " + err.Error())
			dialog.ShowError(err, s.window)
			return
		}
		bad, caution := 0, 0
		for _, d := range drives {
			switch d.Status {
			case smart.HealthBad:
				bad++
			case smart.HealthCaution:
				caution++
			}
		}
		msg := fmt.Sprintf("Found %d drive(s).", len(drives))
		if bad > 0 || caution > 0 {
			msg += fmt.Sprintf(" %d needs attention, %d worth watching.", bad, caution)
		}
		s.healthStatus.SetText(msg)
	})
}

func (s *appState) updateHealthCell(id widget.TableCellID, stack *fyne.Container) {
	s.healthMu.Lock()
	if id.Row >= len(s.drives) {
		s.healthMu.Unlock()
		return
	}
	d := s.drives[id.Row]
	s.healthMu.Unlock()

	stack.RemoveAll()
	switch id.Col {
	case healthColDrive:
		stack.Add(widget.NewLabel(fmt.Sprintf("PhysicalDrive%d", d.Index)))
	case healthColModel:
		stack.Add(widget.NewLabel(emptyDash(d.Model)))
	case healthColSerial:
		stack.Add(widget.NewLabel(emptyDash(d.Serial)))
	case healthColInterface:
		stack.Add(widget.NewLabel(string(d.Interface)))
	case healthColSize:
		stack.Add(widget.NewLabel(formatBytes(int64(d.SizeBytes))))
	case healthColTemp:
		temp := "-"
		if d.TemperatureC > 0 {
			temp = fmt.Sprintf("%d\u00b0C", d.TemperatureC)
		}
		stack.Add(widget.NewLabel(temp))
	case healthColStatus:
		stack.Add(NewHealthBadge(d.Status))
	case healthColDetails:
		btn := widget.NewButton("Details...", func() {
			s.showDriveDetails(d)
		})
		btn.Importance = widget.LowImportance
		stack.Add(btn)
	}
}

// showDriveDetails opens a dialog with everything known about one drive:
// the status reason (if any), any read error, and the full SMART
// attribute table or NVMe health fields, for whoever wants more than the
// summary row gives.
func (s *appState) showDriveDetails(d smart.Drive) {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (PhysicalDrive%d)\n", emptyDash(d.Model), d.Index)
	fmt.Fprintf(&b, "Serial: %s    Firmware: %s\n", emptyDash(d.Serial), emptyDash(d.Firmware))
	fmt.Fprintf(&b, "Interface: %s    Size: %s\n\n", d.Interface, formatBytes(int64(d.SizeBytes)))

	if d.ReadErr != "" {
		fmt.Fprintf(&b, "Could not fully read health data: %s\n", d.ReadErr)
	}
	if d.StatusReason != "" {
		fmt.Fprintf(&b, "Status: %s -- %s\n\n", d.Status, d.StatusReason)
	} else {
		fmt.Fprintf(&b, "Status: %s\n\n", d.Status)
	}

	if d.ATA != nil {
		b.WriteString("SMART attributes:\n")
		for _, a := range d.ATA.Attributes {
			fmt.Fprintf(&b, "  [%3d] %-32s current=%-3d worst=%-3d threshold=%-3d raw=%d\n",
				a.ID, a.Name, a.Current, a.Worst, a.Threshold, a.RawValue)
		}
	}
	if d.NVMe != nil {
		h := d.NVMe
		b.WriteString("NVMe health:\n")
		fmt.Fprintf(&b, "  Available spare: %d%% (threshold %d%%)\n", h.AvailableSpare, h.SpareThreshold)
		fmt.Fprintf(&b, "  Percentage used: %d%%\n", h.PercentageUsed)
		fmt.Fprintf(&b, "  Power on hours: %d    Power cycles: %d    Unsafe shutdowns: %d\n", h.PowerOnHours, h.PowerCycles, h.UnsafeShutdowns)
		fmt.Fprintf(&b, "  Data units read: %d    written: %d (units of 512000 bytes)\n", h.DataUnitsRead, h.DataUnitsWritten)
		fmt.Fprintf(&b, "  Media/data integrity errors: %d\n", h.MediaErrors)
	}

	content := widget.NewLabel(b.String())
	content.Wrapping = fyne.TextWrapOff
	scroller := container.NewScroll(content)
	scroller.SetMinSize(fyne.NewSize(560, 420))
	dialog.ShowCustom("Drive details", "Close", scroller, s.window)
}

func (s *appState) exportDrivesCSV() {
	s.healthMu.Lock()
	drives := make([]smart.Drive, len(s.drives))
	copy(drives, s.drives)
	s.healthMu.Unlock()

	if len(drives) == 0 {
		dialog.ShowInformation("Nothing to export", "Run a scan first.", s.window)
		return
	}
	saveDialog := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, s.window)
			return
		}
		if writer == nil {
			return
		}
		defer writer.Close()
		writeDrivesCSV(writer, drives)
	}, s.window)
	saveDialog.SetFileName("ark-drive-inspector-health.csv")
	saveDialog.Show()
}

func emptyDash(v string) string {
	if v == "" {
		return "-"
	}
	return v
}

func layoutSpacer() fyne.CanvasObject {
	return container.NewStack(widget.NewLabel(""))
}
