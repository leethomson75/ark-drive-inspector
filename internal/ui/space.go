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
		go s.scanFreshSpacePath(path, true)
	})
	s.spaceBackBtn = widget.NewButtonWithIcon("\u25c0 Back", nil, func() {
		s.spaceMu.Lock()
		if len(s.spaceHistory) == 0 || s.spaceResult == nil {
			s.spaceMu.Unlock()
			return
		}
		current := s.spaceResult.Root
		prev := s.spaceHistory[len(s.spaceHistory)-1]
		s.spaceHistory = s.spaceHistory[:len(s.spaceHistory)-1]
		s.spaceForward = append(s.spaceForward, current)
		s.spaceMu.Unlock()
		go s.viewSpacePath(prev)
	})
	s.spaceBackBtn.Disable()

	s.spaceForwardBtn = widget.NewButtonWithIcon("Forward \u25b6", nil, func() {
		s.spaceMu.Lock()
		if len(s.spaceForward) == 0 || s.spaceResult == nil {
			s.spaceMu.Unlock()
			return
		}
		current := s.spaceResult.Root
		next := s.spaceForward[len(s.spaceForward)-1]
		s.spaceForward = s.spaceForward[:len(s.spaceForward)-1]
		s.spaceHistory = append(s.spaceHistory, current)
		s.spaceMu.Unlock()
		go s.viewSpacePath(next)
	})
	s.spaceForwardBtn.Disable()

	s.spaceRescanBtn = widget.NewButtonWithIcon("Rescan", nil, func() {
		s.spaceMu.Lock()
		root := ""
		if s.spaceResult != nil {
			root = s.spaceResult.Root
		}
		s.spaceMu.Unlock()
		if root == "" {
			return
		}
		go s.scanFreshSpacePath(root, false)
	})

	var actionsBtn *widget.Button
	actionsBtn = widget.NewButtonWithIcon("Actions \u25be", nil, func() {
		s.showSpaceActionsMenu(actionsBtn)
	})
	actionsBtn.Disable()
	s.spaceActionsBtn = actionsBtn

	exportBtn := widget.NewButton("Export largest-files CSV...", func() {
		s.exportLargestFilesCSV()
	})

	s.spaceChildTable = s.newChildTable()
	s.spaceLargeTable = s.newLargeTable()

	s.spaceStatus = widget.NewLabel("Pick a drive (or type a folder) and click Scan.")
	s.spaceProgress = widget.NewProgressBarInfinite()
	s.spaceProgress.Hide()

	s.spaceVolumeInfo = widget.NewLabel("")

	toolbar := container.NewVBox(
		container.NewBorder(nil, nil, container.NewHBox(s.spaceBackBtn, s.spaceForwardBtn, s.spaceRescanBtn, s.spaceActionsBtn, widget.NewLabel("Drive:"), s.spaceVolumeSel), s.spaceScanBtn, s.spacePathEntry),
		s.spaceVolumeInfo,
	)
	bottom := container.NewVBox(s.spaceProgress, s.spaceStatus)

	s.spaceTreemap = newSpaceTreemapView(s)

	folderListPane := container.NewBorder(widget.NewLabelWithStyle("Folders (click a row to open it)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), nil, nil, nil, s.spaceChildTable)
	treemapPane := container.NewBorder(widget.NewLabelWithStyle("Treemap (click a block to open it, right-click for actions)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), nil, nil, nil, s.spaceTreemap)
	treemapPane.Hide() // List view is the default

	viewStack := container.NewStack(folderListPane, treemapPane)
	viewToggle := widget.NewRadioGroup([]string{"List", "Treemap"}, func(choice string) {
		if choice == "Treemap" {
			folderListPane.Hide()
			treemapPane.Show()
		} else {
			treemapPane.Hide()
			folderListPane.Show()
		}
		viewStack.Refresh()
	})
	viewToggle.Horizontal = true
	viewToggle.SetSelected("List")

	topHeader := container.NewBorder(nil, nil, widget.NewLabel("View:"), nil, viewToggle)
	topPane := container.NewBorder(topHeader, nil, nil, nil, viewStack)

	split := container.NewVSplit(
		topPane,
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
	t.SetColumnWidth(childColName, 520)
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
		s.spaceMu.Unlock()
		s.activateChild(child.Path, child.IsDir)
	}
	return t
}

// activateChild is what happens when the user picks a child to act on --
// a row in the folder-list table, or a tile in the treemap view: a file
// just gets selected (so Actions has something to act on), a folder also
// drills into it, pushing the current root onto Back history and
// clearing Forward, exactly like following a link in a browser.
func (s *appState) activateChild(path string, isDir bool) {
	s.spaceMu.Lock()
	current := ""
	if s.spaceResult != nil {
		current = s.spaceResult.Root
	}
	s.spaceMu.Unlock()
	s.setSpaceSelection(path, isDir)
	if !isDir {
		return // nothing to drill into for a loose file -- selecting it is all this click does
	}
	s.spaceMu.Lock()
	s.spaceHistory = append(s.spaceHistory, current)
	s.spaceForward = nil // a genuinely new move invalidates any Forward history, same as a browser
	s.spaceMu.Unlock()
	go s.viewSpacePath(path)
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
	t.SetColumnWidth(largeColPath, 900)
	t.SetColumnWidth(largeColSize, 110)
	t.OnSelected = func(id widget.TableCellID) {
		s.spaceMu.Lock()
		if s.spaceResult == nil || id.Row < 0 || id.Row >= len(s.spaceResult.LargestFiles) {
			s.spaceMu.Unlock()
			return
		}
		f := s.spaceResult.LargestFiles[id.Row]
		s.spaceMu.Unlock()
		s.setSpaceSelection(f.Path, false) // entries here are always individual files
	}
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

// scanFreshSpacePath does a real recursive disk walk of path, building a
// full Tree (not just a one-level ScanResult) so that every subfolder
// found along the way can be viewed later via viewSpacePath without a
// second walk. This is what the Scan button always does -- an explicit
// request to walk the disk -- and what drilling down falls back to only
// when the target path wasn't part of the currently cached tree (a
// volume switch, or a typed path outside the last scan).
func (s *appState) scanFreshSpacePath(path string, resetHistory bool) {
	defer crashlog.Recover("scanFreshSpacePath")

	s.spaceMu.Lock()
	if s.spaceScanning {
		s.spaceMu.Unlock()
		return
	}
	s.spaceScanning = true
	if resetHistory {
		s.spaceHistory = nil
		s.spaceForward = nil
	}
	s.spaceMu.Unlock()

	fyne.Do(func() {
		s.spaceScanBtn.Disable()
		s.spaceProgress.Show()
		s.spaceStatus.SetText("Scanning " + path + " ...")
	})

	tree, err := space.ScanTree(path, topNLargestFiles, func(files int, bytes int64) {
		fyne.Do(func() {
			s.spaceStatus.SetText(fmt.Sprintf("Scanning %s ... %d files, %s so far", path, files, formatBytes(bytes)))
		})
	})

	var result *space.ScanResult
	if err == nil {
		result, err = tree.Result(tree.Root())
	}

	s.spaceMu.Lock()
	if err == nil {
		s.spaceTree = tree
		s.spaceResult = result
	}
	s.spaceScanning = false
	s.spaceMu.Unlock()

	if err == nil {
		s.updateVolumeInfo(path)
	}
	s.updateNavButtons()
	s.finishSpaceUpdate(result, err)
}

// viewSpacePath shows path -- drilling into a folder row, or going
// Back/Forward -- using the cached Tree from the last real scan whenever
// path was part of it, which makes this instant (no disk access at all).
// It only falls back to a fresh walk when path wasn't covered by that
// tree.
func (s *appState) viewSpacePath(path string) {
	defer crashlog.Recover("viewSpacePath")

	s.spaceMu.Lock()
	tree := s.spaceTree
	s.spaceMu.Unlock()

	if tree != nil && tree.Contains(path) {
		result, err := tree.Result(path)
		s.spaceMu.Lock()
		if err == nil {
			s.spaceResult = result
		}
		s.spaceMu.Unlock()
		s.updateNavButtons()
		s.finishSpaceUpdate(result, err)
		return
	}

	// Not covered by the cached tree (e.g. it came from a different
	// volume, or a typed path outside the last scan) -- fall back to a
	// real walk, same as the Scan button, but keep the existing history.
	s.scanFreshSpacePath(path, false)
}

// updateNavButtons enables/disables Back and Forward to match the current
// history/forward stacks.
func (s *appState) updateNavButtons() {
	s.spaceMu.Lock()
	hasBack := len(s.spaceHistory) > 0
	hasForward := len(s.spaceForward) > 0
	s.spaceMu.Unlock()
	fyne.Do(func() {
		if hasBack {
			s.spaceBackBtn.Enable()
		} else {
			s.spaceBackBtn.Disable()
		}
		if hasForward {
			s.spaceForwardBtn.Enable()
		} else {
			s.spaceForwardBtn.Disable()
		}
	})
}

func (s *appState) finishSpaceUpdate(result *space.ScanResult, err error) {
	if err != nil {
		s.clearSpaceSelection()
	} else {
		// Default the selection to whatever is now being viewed -- a
		// fresh scan, a drill-down, or Back/Forward all land here, and
		// in every case "the folder I'm currently looking at" is a
		// reasonable thing for Actions to act on by default. Clicking a
		// specific row afterward still overrides this, same as before;
		// this only stops a drill-down's own view-change from
		// immediately undoing the selection that triggered it -- which
		// is what made Actions seem to only work for files (a file
		// click never causes a view change, so its selection was never
		// being clobbered like a folder's was).
		s.setSpaceSelection(result.Root, true)
	}
	fyne.Do(func() {
		s.spaceScanBtn.Enable()
		s.spaceProgress.Hide()
		if err != nil {
			s.setSpaceStatus("Scan failed: " + err.Error())
			dialog.ShowError(err, s.window)
			return
		}
		// ScrollToTop before Refresh: Fyne's Table widget can otherwise
		// keep rendering based on a viewport/visible-row range sized for
		// whatever the previous (often shorter) result had, especially
		// when the row count grows again after shrinking -- this is what
		// made the folder list appear to go blank after clicking Back
		// from a smaller subfolder view back to a larger one. Resetting
		// the scroll position forces the table to recompute its visible
		// range against the new data before it redraws.
		s.spaceChildTable.ScrollToTop()
		s.spaceLargeTable.ScrollToTop()
		s.spaceChildTable.Refresh()
		s.spaceLargeTable.Refresh()
		if s.spaceTreemap != nil {
			s.spaceTreemap.SetRoot(result.Root)
		}
		skipped := ""
		if result.SkippedPaths > 0 {
			skipped = fmt.Sprintf(" (%d item(s) skipped, e.g. permission denied)", result.SkippedPaths)
		}
		s.setSpaceStatus(fmt.Sprintf("%s: %d files, %s total%s", result.Root, result.TotalFiles, formatBytes(result.TotalBytes), skipped))
	})
}

// setSpaceStatus sets the status line and remembers it as "the real
// status", so a treemap-tile hover (which borrows the status line to
// show a path/size) can restore it afterward.
func (s *appState) setSpaceStatus(text string) {
	s.spaceStatusText = text
	s.spaceStatus.SetText(text)
}

// restoreSpaceStatus puts back whatever the status line last showed
// before a treemap-tile hover borrowed it.
func (s *appState) restoreSpaceStatus() {
	fyne.Do(func() {
		s.spaceStatus.SetText(s.spaceStatusText)
	})
}

// updateVolumeInfo sets the Total/Used/Free line for the volume path
// lives on -- the real, OS-reported figures for the whole disk, not
// anything derived from the scan itself (see space.VolumeSpace). Shown
// above both the List and Treemap views, since it doesn't change based
// on which one is picked or which subfolder is being viewed within one
// scan. A lookup failure just clears the line rather than showing an
// error -- this is a nice-to-have header, not something worth a dialog
// over if, say, a UNC path doesn't support it.
func (s *appState) updateVolumeInfo(path string) {
	vs, err := space.GetVolumeSpace(path)
	text := ""
	if err == nil && vs.TotalBytes > 0 {
		used := vs.TotalBytes - vs.FreeBytes
		usedPct := float64(used) / float64(vs.TotalBytes) * 100
		freePct := float64(vs.FreeBytes) / float64(vs.TotalBytes) * 100
		text = fmt.Sprintf("Total Space: %s     Space Used: %s (%.1f%%)     Space Free: %s (%.1f%%)",
			formatBytes(vs.TotalBytes), formatBytes(used), usedPct, formatBytes(vs.FreeBytes), freePct)
	}
	fyne.Do(func() {
		s.spaceVolumeInfo.SetText(text)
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
