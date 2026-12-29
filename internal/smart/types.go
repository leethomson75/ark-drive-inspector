// Package smart reads and interprets drive health data: ATA SMART
// attributes for spinning disks and old-style SSDs, and the NVMe Health
// Information log page for NVMe SSDs. The byte-level parsing in this
// package is pure (no Windows dependency) and unit-tested against
// synthetic buffers built to match the real ATA/NVMe spec layouts; only
// the actual device I/O (drive_windows.go) needs a real Windows machine
// to exercise, the same limitation ark-ip-scanner's native Windows files
// have.
package smart

// HealthStatus is a drive's overall health verdict.
type HealthStatus string

const (
	HealthGood    HealthStatus = "Good"
	HealthCaution HealthStatus = "Caution"
	HealthBad     HealthStatus = "Bad"
	HealthUnknown HealthStatus = "Unknown" // health data couldn't be read at all
)

// Interface describes how a physical drive is attached, which decides
// whether it's queried as ATA SMART or NVMe health.
type Interface string

const (
	InterfaceATA     Interface = "ATA/SATA"
	InterfaceNVMe    Interface = "NVMe"
	InterfaceUnknown Interface = "Unknown"
)

// Drive is one physical drive as shown in the Health tab: its identity,
// how it's attached, and its health reading (whichever of ATAHealth /
// NVMeHealth applies -- the other is left nil).
type Drive struct {
	Index        int // Windows physical drive number, e.g. 0 for \\.\PhysicalDrive0
	Model        string
	Serial       string
	Firmware     string
	Interface    Interface
	IsSSD        bool // best-effort: NVMe is always true; ATA via rotation-rate word
	SizeBytes    uint64
	Status       HealthStatus
	StatusReason string // short human-readable reason for Caution/Bad, empty for Good
	TemperatureC int    // 0 if unknown

	ATA  *ATAHealth
	NVMe *NVMeHealth

	ReadErr string // set, and everything else best-effort/zero, if health data couldn't be read
}

// SmartAttribute is one decoded ATA SMART attribute table entry.
type SmartAttribute struct {
	ID        byte
	Name      string
	Current   byte
	Worst     byte
	Threshold byte // 0 if thresholds weren't read/available
	RawValue  uint64
	Raw       [6]byte
}

// ATAHealth holds the ATA/SATA-specific health fields, beyond the
// Drive-level summary, for anyone who wants the full attribute table (the
// UI's "details" expansion).
type ATAHealth struct {
	Attributes []SmartAttribute
}

// NVMeHealth holds the NVMe Health Information log page fields relevant to
// a health check. PowerOnHours, PowerCycles, DataUnitsRead/Written and
// UnsafeShutdowns are parsed from the low 64 bits of the spec's 128-bit
// counters -- more than enough for any drive's real lifetime, and a
// deliberate simplification over carrying full 128-bit values around for
// numbers that will never approach 2^64.
type NVMeHealth struct {
	CriticalWarning  byte
	TemperatureC     int
	AvailableSpare   byte // percentage
	SpareThreshold   byte // percentage
	PercentageUsed   byte // percentage; spec allows >100 meaning "past rated endurance"
	DataUnitsRead    uint64
	DataUnitsWritten uint64
	PowerCycles      uint64
	PowerOnHours     uint64
	UnsafeShutdowns  uint64
	MediaErrors      uint64
}
