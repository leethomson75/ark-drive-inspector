package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/leethomson75/ark-drive-inspector/internal/crashlog"
	"github.com/leethomson75/ark-drive-inspector/internal/space"
)

const (
	childColName  = 0
	childColType  = 1
	childColSize  = 2
	childColFiles = 3
	childColCount = 4
)

var childColumnTitles = [childColCount]string{"Name", "Type", "Size", "Files"}

const (
	largeColPath  = 0
	largeColSize  = 1
	largeColCount = 2
)

var largeColumnTitles = [largeColCount]string{"Path", "Size"}

// topNLargestFiles is how many of the biggest files a scan tracks -- a
// shortlist worth showing, not an exhaustive list of everything over some
// size.
const topNLargestFiles = 100

func (s *appState) buildSpaceTab() fyne.CanvasObject {
	roots, _ := space.ListVolumeRoots()
	rootOptions := append([]string{}, roots...)

	s.spaceVolumeSel = widget.NewSelect(rootOptions, nil)
	if len(rootOptions) > 0 {
		s.spaceVolumeSel.SetSelected(rootOptions[0])
	}
	s.spacePathEntry = widget.NewEntry()
	s.spacePathEntry.SetPlaceHolder("Or type a specific folder to scan...")

	s.spaceScanBtn = widget.NewButtonWithIcon("Scan", nil, func() {
		path := s.spacePathEntry.Text
		if path == "" {
			path = s.spaceVolumeSel.Selected
		}
		if path == "" {
			return
		}
		go s.runSpaceScan(path, true)
	})
	s.spaceBackBtn = widget.NewButtonWithIcon("\u25c0 Back", nil, func() {
		s.spaceMu.Lock()
		if len(s.spaceHistory) == 0 {
			s.spaceMu.Unlock()
			return
		}
		prev := s.spaceHistory[len(s.spaceHistory)-1]
		s.spaceHistory = s.spaceHistory[:len(s.spaceHistory)-1]
		s.spaceMu.Unlock()
		go s.runSpaceScan(prev, false)
	})
	s.spaceBackBtn.Disable()

	exportBtn := widget.NewButton("Export largest-files CSV...", func() {
		s.exportLargestFilesCSV()
	})

	s.spaceChildTable = s.newChildTable()
	s.spaceLargeTable = s.newLargeTable()

	s.spaceStatus = widget.NewLabel("Pick a drive (or type a folder) and click Scan.")
	s.spaceProgress = widget.NewProgressBarInfinite()
	s.spaceProgress.Hide()

	toolbar := container.NewVBox(
		container.NewBorder(nil, nil, container.NewHBox(s.spaceBackBtn, widget.NewLabel("Drive:"), s.spaceVolumeSel), s.spaceScanBtn, s.spacePathEntry),
	)
	bottom := container.NewVBox(s.spaceProgress, s.spaceStatus)

	split := container.NewVSplit(
		container.NewBorder(widget.NewLabelWithStyle("Folders (click a row to open it)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), nil, nil, nil, s.spaceChildTable),
		container.NewBorder(
			container.NewBorder(nil, nil, widget.NewLabelWithStyle("Largest files", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), exportBtn),
			nil, nil, nil, s.spaceLargeTable),
	)
	split.Offset = 0.6

	return container.NewBorder(toolbar, bottom, nil, nil, split)
}

func (s *appState) newChildTable() *widget.Table {
	t := widget.NewTableWithHeaders(
		func() (int, int) {
			s.spaceMu.Lock()
			defer s.spaceMu.Unlock()
			if s.spaceResult == nil {
				return 0, childColCount
			}
			return len(s.spaceResult.Children), childColCount
		},
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			s.updateChildCell(id, obj.(*widget.Label))
		},
	)
	t.ShowHeaderColumn = false
	t.CreateHeader = func() fyne.CanvasObject {
		return widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	}
	t.UpdateHeader = func(id widget.TableCellID, obj fyne.CanvasObject) {
		if id.Col < 0 || id.Col >= len(childColumnTitles) {
			return
		}
		obj.(*widget.Label).SetText(childColumnTitles[id.Col])
	}
	t.SetColumnWidth(childColName, 320)
	t.SetColumnWidth(childColType, 80)
	t.SetColumnWidth(childColSize, 110)
	t.SetColumnWidth(childColFiles, 90)
	t.OnSelected = func(id widget.TableCellID) {
		s.spaceMu.Lock()
		if s.spaceResult == nil || id.Row < 0 || id.Row >= len(s.spaceResult.Children) {
			s.spaceMu.Unlock()
			return
		}
		child := s.spaceResult.Children[id.Row]
		current := s.spaceResult.Root
		s.spaceMu.Unlock()
		if !child.IsDir {
			return // nothing to drill into for a loose file
		}
		s.spaceMu.Lock()
		s.spaceHistory = append(s.spaceHistory, current)
		s.spaceMu.Unlock()
		go s.runSpaceScan(child.Path, false)
	}
	return t
}

func (s *appState) updateChildCell(id widget.TableCellID, label *widget.Label) {
	s.spaceMu.Lock()
	if s.spaceResult == nil || id.Row >= len(s.spaceResult.Children) {
		s.spaceMu.Unlock()
		label.SetText("")
		return
	}
	c := s.spaceResult.Children[id.Row]
	s.spaceMu.Unlock()

	switch id.Col {
	case childColName:
		name := c.Name
		if c.IsDir {
			name += "/"
		}
		label.SetText(name)
	case childColType:
		if c.IsDir {
			label.SetText("Folder")
		} else {
			label.SetText("File")
		}
	case childColSize:
		label.SetText(formatBytes(c.SizeBytes))
	case childColFiles:
		label.SetText(fmt.Sprintf("%d", c.Files))
	}
}

func (s *appState) newLargeTable() *widget.Table {
	t := widget.NewTableWithHeaders(
		func() (int, int) {
			s.spaceMu.Lock()
			defer s.spaceMu.Unlock()
			if s.spaceResult == nil {
				return 0, largeColCount
			}
			return len(s.spaceResult.LargestFiles), largeColCount
		},
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			s.updateLargeCell(id, obj.(*widget.Label))
		},
	)
	t.ShowHeaderColumn = false
	t.CreateHeader = func() fyne.CanvasObject {
		return widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	}
	t.UpdateHeader = func(id widget.TableCellID, obj fyne.CanvasObject) {
		if id.Col < 0 || id.Col >= len(largeColumnTitles) {
			return
		}
		obj.(*widget.Label).SetText(largeColumnTitles[id.Col])
	}
	t.SetColumnWidth(largeColPath, 460)
	t.SetColumnWidth(largeColSize, 110)
	return t
}

func (s *appState) updateLargeCell(id widget.TableCellID, label *widget.Label) {
	s.spaceMu.Lock()
	if s.spaceResult == nil || id.Row >= len(s.spaceResult.LargestFiles) {
		s.spaceMu.Unlock()
		label.SetText("")
		return
	}
	f := s.spaceResult.LargestFiles[id.Row]
	s.spaceMu.Unlock()

	switch id.Col {
	case largeColPath:
		label.SetText(f.Path)
	case largeColSize:
		label.SetText(formatBytes(f.SizeBytes))
	}
}

func (s *appState) runSpaceScan(path string, resetHistory bool) {
	defer crashlog.Recover("runSpaceScan")

	s.spaceMu.Lock()
	if s.spaceScanning {
		s.spaceMu.Unlock()
		return
	}
	s.spaceScanning = true
	if resetHistory {
		s.spaceHistory = nil
	}
	s.spaceMu.Unlock()

	fyne.Do(func() {
		s.spaceScanBtn.Disable()
		s.spaceProgress.Show()
		s.spaceStatus.SetText("Scanning " + path + " ...")
	})

	result, err := space.ScanDir(path, topNLargestFiles, func(files int, bytes int64) {
		fyne.Do(func() {
			s.spaceStatus.SetText(fmt.Sprintf("Scanning %s ... %d files, %s so far", path, files, formatBytes(bytes)))
		})
	})

	s.spaceMu.Lock()
	hasBack := len(s.spaceHistory) > 0
	if err == nil {
		s.spaceResult = result
	}
	s.spaceScanning = false
	s.spaceMu.Unlock()

	fyne.Do(func() {
		s.spaceScanBtn.Enable()
		s.spaceProgress.Hide()
		if hasBack {
			s.spaceBackBtn.Enable()
		} else {
			s.spaceBackBtn.Disable()
		}
		if err != nil {
			s.spaceStatus.SetText("Scan failed: " + err.Error())
			dialog.ShowError(err, s.window)
			return
		}
		s.spaceChildTable.Refresh()
		s.spaceLargeTable.Refresh()
		skipped := ""
		if result.SkippedPaths > 0 {
			skipped = fmt.Sprintf(" (%d item(s) skipped, e.g. permission denied)", result.SkippedPaths)
		}
		s.spaceStatus.SetText(fmt.Sprintf("%s: %d files, %s total%s", result.Root, result.TotalFiles, formatBytes(result.TotalBytes), skipped))
	})
}

func (s *appState) exportLargestFilesCSV() {
	s.spaceMu.Lock()
	var files []space.FileEntry
	if s.spaceResult != nil {
		files = append(files, s.spaceResult.LargestFiles...)
	}
	s.spaceMu.Unlock()

	if len(files) == 0 {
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
		writeLargestFilesCSV(writer, files)
	}, s.window)
	saveDialog.SetFileName("ark-drive-inspector-largest-files.csv")
	saveDialog.Show()
}
