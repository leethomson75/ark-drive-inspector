package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"github.com/leethomson75/ark-drive-inspector/internal/selfupdate"
)

// checkForUpdatesInBackground runs at launch when "Automatically check for
// updates" is on. It never interrupts the person -- if a newer build is
// found, Settings > Updates simply shows it as available (the same as a
// manual check would), rather than popping a dialog over whatever they're
// doing.
func (s *appState) checkForUpdatesInBackground() {
	result, err := selfupdate.CheckForUpdate(manifestURL, appVersion)
	if err != nil || !result.Available {
		return
	}
	info := result.Latest
	fyne.Do(func() {
		s.updatesFound = &info
		s.refreshUpdatesStatusText()
	})
}

// checkForUpdatesNow is Settings > Updates' "Check Now" button.
func (s *appState) checkForUpdatesNow() {
	if s.updatesStatus != nil {
		s.updatesStatus.SetText("Checking for updates...")
	}
	go func() {
		result, err := selfupdate.CheckForUpdate(manifestURL, appVersion)
		fyne.Do(func() {
			if err != nil {
				if s.updatesStatus != nil {
					s.updatesStatus.SetText("Couldn't check for updates: " + err.Error())
				}
				return
			}
			if result.Available {
				info := result.Latest
				s.updatesFound = &info
			} else {
				s.updatesFound = nil
			}
			s.refreshUpdatesStatusText()
		})
	}()
}

// refreshUpdatesStatusText updates the Updates tab's status label and
// enables/disables the Download & Install button to match s.updatesFound.
// Must be called on the Fyne event-loop goroutine (wrap in fyne.Do if
// calling from anywhere else).
func (s *appState) refreshUpdatesStatusText() {
	if s.updatesStatus == nil {
		return
	}
	if s.updatesFound == nil {
		s.updatesStatus.SetText(fmt.Sprintf("%s v%s -- you're up to date.", appTitle, appVersion))
		if s.updatesApplyBtn != nil {
			s.updatesApplyBtn.Disable()
		}
		return
	}
	text := fmt.Sprintf("Update available: v%s", s.updatesFound.Version)
	if s.updatesFound.Notes != "" {
		text += "\n" + s.updatesFound.Notes
	}
	s.updatesStatus.SetText(text)
	if s.updatesApplyBtn != nil {
		s.updatesApplyBtn.Enable()
	}
}

// downloadAndApplyUpdate downloads the update found by the last check,
// verifies its checksum, then -- once the person confirms -- swaps it in
// for the running exe and restarts into it. Nothing here runs without
// that confirmation; see the selfupdate package doc comment for why.
func (s *appState) downloadAndApplyUpdate() {
	info := s.updatesFound
	if info == nil || s.updatesApplyBtn == nil || s.updatesStatus == nil {
		return
	}
	s.updatesApplyBtn.Disable()
	s.updatesStatus.SetText("Downloading update...")

	go func() {
		path, err := selfupdate.Download(*info)
		if err != nil {
			fyne.Do(func() {
				s.updatesStatus.SetText("Couldn't download the update: " + err.Error())
				s.updatesApplyBtn.Enable()
			})
			return
		}

		fyne.Do(func() {
			s.updatesStatus.SetText(fmt.Sprintf("v%s downloaded and verified.", info.Version))
			dialog.ShowConfirm("Restart to update?",
				fmt.Sprintf("%s will close and restart as v%s.", appTitle, info.Version),
				func(ok bool) {
					if !ok {
						s.updatesApplyBtn.Enable()
						return
					}
					if err := selfupdate.Apply(path); err != nil {
						s.updatesStatus.SetText("Couldn't apply the update: " + err.Error())
						s.updatesApplyBtn.Enable()
						return
					}
					s.fyneApp.Quit()
				},
				s.window)
		})
	}()
}
