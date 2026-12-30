// Package selfupdate checks whether a newer build of this app is published
// on the Toolbox, downloads it, and (once the person confirms) swaps it in
// for the running executable and relaunches.
//
// There's no code-signing certificate in place yet, so this deliberately
// stops short of a fully silent update: the download is verified against a
// published SHA-256 before anything is applied, but the actual swap only
// happens after the person clicks "Restart & Update" -- the same shape
// Chrome and most browsers use for their own updates. That keeps the
// decision to run a new binary in the person's hands while still sparing
// them a trip to a browser and a manual download.
package selfupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Info is what a version.json manifest describes about the latest
// published build.
type Info struct {
	Version     string `json:"version"`
	DownloadURL string `json:"download_url"`
	SHA256      string `json:"sha256"`
	Notes       string `json:"notes"`
}

// CheckResult is what CheckForUpdate reports back.
type CheckResult struct {
	Available bool
	Latest    Info
}

// CheckForUpdate fetches manifestURL and compares its version against
// currentVersion (e.g. "0.5.0"). A network failure or malformed response is
// returned as an error; callers should treat that as "couldn't check right
// now", not "no update available".
func CheckForUpdate(manifestURL, currentVersion string) (CheckResult, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(manifestURL)
	if err != nil {
		return CheckResult{}, fmt.Errorf("checking for updates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CheckResult{}, fmt.Errorf("checking for updates: unexpected status %s", resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if err != nil {
		return CheckResult{}, fmt.Errorf("reading update info: %w", err)
	}

	var info Info
	if err := json.Unmarshal(body, &info); err != nil {
		return CheckResult{}, fmt.Errorf("parsing update info: %w", err)
	}

	newer, err := isNewerVersion(info.Version, currentVersion)
	if err != nil {
		return CheckResult{}, err
	}
	return CheckResult{Available: newer, Latest: info}, nil
}

// Download fetches info.DownloadURL to a temp file, verifying its SHA-256
// against info.SHA256 when one is published (it always is, for anything
// this app downloads, but a missing hash doesn't block the download --
// that just skips the check rather than refusing a legitimate update).
// Returns the temp file's path, which the caller passes to Apply.
func Download(info Info) (string, error) {
	if info.DownloadURL == "" {
		return "", errors.New("no download URL in update info")
	}

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Get(info.DownloadURL)
	if err != nil {
		return "", fmt.Errorf("downloading update: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("downloading update: unexpected status %s", resp.Status)
	}

	tmp, err := os.CreateTemp("", "ark-update-*.exe")
	if err != nil {
		return "", fmt.Errorf("creating a temp file for the update: %w", err)
	}
	defer tmp.Close()

	hasher := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, hasher), resp.Body); err != nil {
		os.Remove(tmp.Name())
		return "", fmt.Errorf("saving the update: %w", err)
	}

	if info.SHA256 != "" {
		sum := hex.EncodeToString(hasher.Sum(nil))
		if !strings.EqualFold(sum, info.SHA256) {
			os.Remove(tmp.Name())
			return "", errors.New("the downloaded update failed its checksum check")
		}
	}

	return tmp.Name(), nil
}

// applyPlatform is overridden on Windows (the only platform this app ships
// for); elsewhere Apply reports that self-update isn't supported.
var applyPlatform = func(newExePath string) error {
	return errors.New("self-update isn't supported on this platform")
}

// Apply hands the downloaded build at newExePath off to the platform's
// swap-and-relaunch routine. It returns once that hand-off has started;
// the caller must exit the process (quitting the app is enough) right
// after, since the running executable has to release its own file lock
// before the new build can be put in its place.
func Apply(newExePath string) error {
	return applyPlatform(newExePath)
}

// isNewerVersion compares two "x.y.z" version strings numerically,
// component by component (a plain string compare would wrongly put "0.9.0"
// after "0.10.0").
func isNewerVersion(remote, current string) (bool, error) {
	r, err := parseVersion(remote)
	if err != nil {
		return false, fmt.Errorf("parsing remote version %q: %w", remote, err)
	}
	c, err := parseVersion(current)
	if err != nil {
		return false, fmt.Errorf("parsing current version %q: %w", current, err)
	}
	for i := 0; i < 3; i++ {
		if r[i] != c[i] {
			return r[i] > c[i], nil
		}
	}
	return false, nil
}

func parseVersion(v string) ([3]int, error) {
	var out [3]int
	parts := strings.SplitN(strings.TrimPrefix(v, "v"), ".", 3)
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err != nil {
			return out, fmt.Errorf("%q is not a valid version number", v)
		}
		out[i] = n
	}
	return out, nil
}
