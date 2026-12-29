package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// setSpaceSelection records the row last selected in either Space-tab
// table (the folder list or the largest-files list) and enables the
// actions that act on it. It does not change what's displayed -- that's
// still up to the folder table's drill-down handling; this only tracks
// what Open/Copy/Delete should act on.
func (s *appState) setSpaceSelection(path string, isDir bool) {
	s.spaceMu.Lock()
	s.spaceSelPath = path
	s.spaceSelIsDir = isDir
	s.spaceMu.Unlock()
	fyne.Do(func() {
		s.spaceActionsBtn.Enable()
	})
}

// clearSpaceSelection is called whenever the view changes (a new scan, a
// drill-down, Back/Forward) so the actions button doesn't stay enabled
// for a row from a view that's no longer showing.
func (s *appState) clearSpaceSelection() {
	s.spaceMu.Lock()
	s.spaceSelPath = ""
	s.spaceSelIsDir = false
	s.spaceMu.Unlock()
	fyne.Do(func() {
		s.spaceActionsBtn.Disable()
	})
}

// buildSpaceActionsMenu builds the Open/Copy/Rescan/Delete menu for one
// path, shared by both ways of bringing it up (see below).
func (s *appState) buildSpaceActionsMenu(path string, isDir bool) *fyne.Menu {
	items := []*fyne.MenuItem{
		fyne.NewMenuItem("Open file location", func() {
			s.openFileLocation(path)
		}),
		fyne.NewMenuItem("Copy path", func() {
			s.copyToClipboard(path)
		}),
	}
	if isDir {
		items = append(items, fyne.NewMenuItem("Rescan this folder", func() {
			go s.scanFreshSpacePath(path, false)
		}))
	}
	items = append(items, fyne.NewMenuItemSeparator(), fyne.NewMenuItem("Delete...", func() {
		s.confirmAndDeleteSpacePath(path, isDir)
	}))
	return fyne.NewMenu("", items...)
}

// showSpaceActionsMenu pops up the actions menu for whatever is currently
// selected, anchored below anchor -- used by the toolbar's Actions
// button, which is the button-triggered stand-in for a right-click menu
// that the folder-list and largest-files tables need: widget.Table has
// no built-in per-row secondary-tap support to hook into (confirmed
// against its own docs: no OnSecondaryTapped field, unlike simpler
// widgets), and hand-computing which row a raw mouse click landed on in
// a virtualized table is the kind of pixel-math code that's genuinely
// risky to ship without being able to click-test it -- this environment
// can't run or see the actual Windows GUI at all.
func (s *appState) showSpaceActionsMenu(anchor fyne.CanvasObject) {
	s.spaceMu.Lock()
	path := s.spaceSelPath
	isDir := s.spaceSelIsDir
	s.spaceMu.Unlock()
	if path == "" {
		return
	}
	popUp := widget.NewPopUpMenu(s.buildSpaceActionsMenu(path, isDir), s.window.Canvas())
	popUp.ShowAtRelativePosition(fyne.NewPos(0, anchor.Size().Height), anchor)
}

// showSpaceActionsMenuAt pops up the actions menu for path at an actual
// screen position -- used by the treemap view's right-click, which
// (unlike the tables above) is a genuine secondary-tap on a real widget,
// so it gets a real "menu appears where you clicked" instead of being
// anchored to a button.
func (s *appState) showSpaceActionsMenuAt(pos fyne.Position, path string, isDir bool) {
	popUp := widget.NewPopUpMenu(s.buildSpaceActionsMenu(path, isDir), s.window.Canvas())
	popUp.ShowAtPosition(pos)
}

// openFileLocation opens Windows Explorer with path pre-selected -- the
// GUI equivalent of "show me where this is", which is most of what
// people reach for a context menu to do in a tool like this.
func (s *appState) openFileLocation(path string) {
	cmd := exec.Command("explorer", "/select,"+path)
	if err := cmd.Start(); err != nil {
		dialog.ShowError(fmt.Errorf("couldn't open Explorer: %w", err), s.window)
	}
}

func (s *appState) copyToClipboard(path string) {
	s.fyneApp.Clipboard().SetContent(path)
}

// confirmAndDeleteSpacePath asks before deleting anything -- a folder
// delete in particular is irreversible and can take out a lot more than
// the one row someone clicked, so the dialog says exactly what's about
// to go and there is no "don't ask again".
func (s *appState) confirmAndDeleteSpacePath(path string, isDir bool) {
	kind := "file"
	warning := ""
	if isDir {
		kind = "folder"
		warning = "\n\nThis deletes the folder and everything inside it."
	}
	dialog.ShowConfirm(
		"Delete "+kind+"?",
		fmt.Sprintf("Permanently delete this %s?\n\n%s%s", kind, path, warning),
		func(confirmed bool) {
			if !confirmed {
				return
			}
			s.deleteSpacePath(path, isDir)
		},
		s.window,
	)
}

func (s *appState) deleteSpacePath(path string, isDir bool) {
	var err error
	if isDir {
		err = os.RemoveAll(path)
	} else {
		err = os.Remove(path)
	}
	if err != nil {
		dialog.ShowError(fmt.Errorf("delete failed: %w", err), s.window)
		return
	}
	s.clearSpaceSelection()

	// The cached tree is now stale for whatever was deleted (and every
	// ancestor's rolled-up size). Rather than patch the tree in place,
	// re-walk the currently viewed root -- simpler and correct, and the
	// "it's fine, we're not re-walking on every click" fix from v1.1.0 is
	// about drill-down, not about re-validating data after a delete.
	s.spaceMu.Lock()
	root := ""
	if s.spaceResult != nil {
		root = s.spaceResult.Root
	}
	s.spaceMu.Unlock()
	if root == "" {
		return
	}
	// If what was deleted is the very folder being viewed (a real case
	// now that Actions defaults to the current folder, not just a
	// clicked-on row), re-walking that exact path would just fail --
	// it's gone. Go up to its parent instead.
	if root == path {
		parent := filepath.Dir(root)
		if parent != root {
			root = parent
		}
	}
	go s.scanFreshSpacePath(root, false)
}
