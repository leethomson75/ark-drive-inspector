package smart

import "fmt"

// ParseNVMeHealthLog decodes the fields this app needs from an NVMe
// "SMART / Health Information" log page (Log Page ID 02h), per the NVMe
// Base Specification's fixed 512-byte layout:
//
//	offset 0       Critical Warning (1 byte, bitfield)
//	offset 1-2     Composite Temperature (Kelvin)
//	offset 3       Available Spare (%)
//	offset 4       Available Spare Threshold (%)
//	offset 5       Percentage Used (%, may exceed 100)
//	offset 32-47   Data Units Read (128-bit, units of 1000 x 512-byte blocks)
//	offset 48-63   Data Units Written (128-bit, same unit)
//	offset 88-95   Power Cycles (64-bit)
//	offset 96-103  Power On Hours (64-bit)
//	offset 104-111 Unsafe Shutdowns (64-bit)
//	offset 112-119 Media and Data Integrity Errors (64-bit)
//
// The spec defines several of these as 128-bit counters; this only reads
// their low 64 bits, which is unreachable in practice for any real
// drive's lifetime, exactly like the simplification update.go already
// makes for version-number comparisons elsewhere in this app family.
func ParseNVMeHealthLog(data []byte) (NVMeHealth, error) {
	if len(data) < 120 {
		return NVMeHealth{}, fmt.Errorf("NVMe health log buffer too short: got %d bytes, want at least 120", len(data))
	}
	h := NVMeHealth{
		CriticalWarning:  data[0],
		TemperatureC:     int(leUint16(data[1:3])) - 273, // field is Kelvin
		AvailableSpare:   data[3],
		SpareThreshold:   data[4],
		PercentageUsed:   data[5],
		DataUnitsRead:    leUint64(data[32:40]),
		DataUnitsWritten: leUint64(data[48:56]),
		PowerCycles:      leUint64(data[88:96]),
		PowerOnHours:     leUint64(data[96:104]),
		UnsafeShutdowns:  leUint64(data[104:112]),
		MediaErrors:      leUint64(data[112:120]),
	}
	return h, nil
}

func leUint16(b []byte) uint16 {
	return uint16(b[0]) | uint16(b[1])<<8
}

func leUint64(b []byte) uint64 {
	var v uint64
	for i := 7; i >= 0; i-- {
		v = v<<8 | uint64(b[i])
	}
	return v
}

// criticalWarning bit meanings (NVMe Base Spec, Health Information log
// page, Critical Warning field).
const (
	cwAvailableSpareLow byte = 1 << 0
	cwTemperatureOver   byte = 1 << 1
	cwReliabilityDegrad byte = 1 << 2
	cwReadOnly          byte = 1 << 3
	cwVolatileBackup    byte = 1 << 4
)

// EvaluateNVMeHealth applies the same "Good / Caution / Bad" shape as
// EvaluateATAHealth: any critical-warning bit, a drive that has used up
// its rated write endurance, or an actual media error is "Bad"; a drive
// getting close to end of rated life is "Caution"; otherwise "Good".
func EvaluateNVMeHealth(h NVMeHealth) (HealthStatus, string) {
	switch {
	case h.CriticalWarning&cwReadOnly != 0:
		return HealthBad, "controller reports the media is in a read-only state"
	case h.CriticalWarning&cwReliabilityDegrad != 0:
		return HealthBad, "controller reports degraded reliability"
	case h.MediaErrors > 0:
		return HealthBad, fmt.Sprintf("%d media/data integrity error(s)", h.MediaErrors)
	case h.CriticalWarning&cwAvailableSpareLow != 0:
		return HealthBad, "available spare capacity has dropped below its threshold"
	case h.PercentageUsed >= 100:
		return HealthBad, "drive has reached its rated write-endurance limit"
	case h.CriticalWarning&cwTemperatureOver != 0:
		return HealthCaution, "drive has exceeded a temperature threshold"
	case h.CriticalWarning&cwVolatileBackup != 0:
		return HealthCaution, "volatile memory backup device has failed"
	case h.PercentageUsed >= 80:
		return HealthCaution, fmt.Sprintf("%d%% of rated write endurance used", h.PercentageUsed)
	default:
		return HealthGood, ""
	}
}
