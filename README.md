# ARK Drive Inspector

A native Windows desktop tool for RCS Technologies engineers: shows each
physical drive's health (SMART for ATA/SATA drives, the NVMe Health
Information log for NVMe SSDs) and lets you see what's actually taking up
space on a drive -- folder-by-folder, down to the largest individual
files. Built as the second app in [The ARK Toolbox](https://ark-toolbox.netlify.app/)
family, alongside the ARK IP Scanner.

## What it does

### Health tab

- **Lists every physical drive** (`\\.\PhysicalDrive0`, `1`, `2`, ...)
  with model, serial, firmware revision, interface (ATA/SATA or NVMe),
  and size.
- **Reads real SMART/NVMe health data**, not just identity info:
  - ATA/SATA: the full SMART attribute table (reallocated sectors,
    pending sectors, power-on hours, temperature, and more), plus the
    drive's own failure thresholds, via `IOCTL_ATA_PASS_THROUGH`.
  - NVMe: the spec's SMART/Health Information log page (critical warning
    flags, available spare, percentage of rated endurance used,
    temperature, media errors), via `IOCTL_STORAGE_QUERY_PROPERTY`.
- **Gives a plain Good / Caution / Bad verdict** per drive, not just raw
  numbers -- "Bad" once a drive has crossed its own SMART failure
  threshold or shows an active uncorrectable-sector error; "Caution" once
  something has gone wrong at least once (a reallocated sector, a CRC
  error) even if the drive hasn't failed its own threshold yet.
- **"Details..." per drive** shows the full attribute table or NVMe
  fields, for anyone who wants more than the one-line verdict.
- **Exports the drive list to CSV.**

### Space tab

- **Pick a drive letter, or type any folder**, and scan it.
- **Folder breakdown**: every immediate subfolder (and any loose file
  sitting directly in the scanned folder) shown with its total size and
  file count, sorted largest-first. Click a folder row to drill into it;
  "◀ Back" to go back up.
- **Largest files**: the 100 biggest files found anywhere in the scanned
  subtree, sorted largest-first -- exportable to CSV.
- Symlinks and junctions are never followed into, so a scan can't loop
  forever on one of the junction points Windows itself creates in some
  system folders, and can't double-count a file reached two ways.

## Why this needs administrator rights

Reading SMART/NVMe data means opening the physical drive directly
(`\\.\PhysicalDriveN`), which Windows only allows an elevated process to
do. `app.manifest` declares `requireAdministrator`, so Windows shows the
UAC prompt automatically on launch -- there's no elevate-and-relaunch
code needed. This is also why the Space tab's scan is a plain recursive
folder walk rather than the "read the NTFS Master File Table directly"
trick tools like WizTree use for near-instant scans of huge drives: that
would have been the natural next step given the app is elevated anyway,
but it's a serious reverse-engineering undertaking on its own, and a
plain walk is already fast enough for the drive sizes an on-site engineer
actually deals with. Worth revisiting if large drives turn out to make
it noticeably slow in practice.

## What it deliberately does not do (yet)

- No raw-MFT fast scanning (see above) -- the Space tab's scan speed is
  whatever a plain recursive walk gives you.
- No auto-update check (unlike the IP Scanner) -- kept out of this first
  version to keep scope manageable; worth adding later if it's wanted.
- No code signing. Windows SmartScreen will likely warn on first run; the
  UAC admin prompt on top of that means this one has two separate
  security prompts to get past on a first launch until the team sets up
  code signing.

## Building

Requires Go 1.24+. Cross-compiles from Linux via mingw-w64 (CGO is needed
for Fyne's GL bindings, same as the IP Scanner):

```
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc \
  go build -ldflags="-s -w -H windowsgui" -trimpath -o ark-drive-inspector.exe .
```

(`-H windowsgui` suppresses the console window. `-s -w` strips debug
symbols. `-trimpath` drops local build-machine paths.)

### The exe's icon and manifest

`resource_windows_amd64.syso` embeds both the ARK emblem (same icon as
the other ARK apps) and `app.manifest` (the `requireAdministrator`
declaration) as Windows resources. Regenerate it after changing either:

```
x86_64-w64-mingw32-windres -i resource_windows.rc -O coff -o resource_windows_amd64.syso
```

## Testing notes

The byte-level SMART/NVMe parsing (`internal/smart/ata_parse.go`,
`nvme_parse.go`) and the disk-usage scanner (`internal/space/scan.go`)
are pure Go with no Windows dependency, and are unit-tested against
synthetic buffers built to match the real ATA/NVMe spec layouts. The
actual device I/O (`internal/smart/drive_windows.go`,
`internal/space/volumes_windows.go`) can only be exercised on a real
Windows machine with real drives -- there's no way to run Windows IOCTLs
in a cross-compile sandbox. **This is the part most worth testing
carefully on real hardware**, especially:

- A real SATA SSD and a real spinning HDD, to confirm `IOCTL_ATA_PASS_THROUGH`
  actually returns sane IDENTIFY/SMART data on this machine's controller
  (some AHCI/RAID controllers handle ATA passthrough differently).
- A real NVMe drive, to confirm the `IOCTL_STORAGE_QUERY_PROPERTY`
  NVMe-log-page query (the newer, less-travelled of the two code paths)
  actually returns the health log rather than failing.
- A USB-attached drive, where ATA passthrough commonly doesn't work
  through the USB-to-SATA bridge -- this should show "health data
  unavailable" for that drive rather than crashing the whole app, but is
  worth confirming.
