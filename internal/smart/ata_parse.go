package smart

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// ataSwapBytes undoes the ATA IDENTIFY DEVICE string quirk: each pair of
// bytes within a 16-bit word holds two ASCII characters in big-endian
// order, but the buffer the IOCTL hands back stores each word in the
// machine's native (little-endian) byte order -- so byte-for-byte, every
// adjacent pair is swapped from reading order. This returns a new slice
// with every pair swapped back, ready to read as plain ASCII.
func ataSwapBytes(data []byte) []byte {
	out := make([]byte, len(data))
	for i := 0; i+1 < len(data); i += 2 {
		out[i] = data[i+1]
		out[i+1] = data[i]
	}
	if len(data)%2 == 1 {
		out[len(data)-1] = data[len(data)-1]
	}
	return out
}

func ataString(data []byte) string {
	return strings.TrimSpace(string(ataSwapBytes(data)))
}

// IdentifyInfo is what ParseIdentifyDevice extracts from a 512-byte ATA
// IDENTIFY DEVICE response.
type IdentifyInfo struct {
	Model        string
	Serial       string
	Firmware     string
	IsSSD        bool
	RotationRate uint16 // word 217 as-is: 1 = SSD (non-rotating), >1 = RPM for a spinning disk, 0 = not reported
}

// ParseIdentifyDevice decodes a 512-byte ATA IDENTIFY DEVICE buffer (256
// 16-bit words) for the fields this app cares about: model, serial,
// firmware revision, and whether the drive reports itself as an SSD.
func ParseIdentifyDevice(data []byte) (IdentifyInfo, error) {
	if len(data) < 512 {
		return IdentifyInfo{}, fmt.Errorf("IDENTIFY DEVICE buffer too short: got %d bytes, want 512", len(data))
	}
	info := IdentifyInfo{
		// Word 10-19: serial number (20 bytes, starting at byte offset 20).
		Serial: ataString(data[20:40]),
		// Word 23-26: firmware revision (8 bytes, byte offset 46).
		Firmware: ataString(data[46:54]),
		// Word 27-46: model number (40 bytes, byte offset 54).
		Model: ataString(data[54:94]),
	}
	// Word 217: Nominal Media Rotation Rate, byte offset 434.
	info.RotationRate = binary.LittleEndian.Uint16(data[434:436])
	info.IsSSD = info.RotationRate == 1
	return info, nil
}

// ParseSMARTAttributeTable decodes a 512-byte ATA SMART READ DATA buffer
// into its (up to 30) attribute entries. Entries whose ID is 0 are treated
// as unused slots and skipped -- real drives pad any attribute they don't
// implement with an all-zero entry, and ID 0 is never assigned to a real
// attribute.
func ParseSMARTAttributeTable(data []byte) ([]SmartAttribute, error) {
	if len(data) < 362 {
		return nil, fmt.Errorf("SMART attribute buffer too short: got %d bytes, want at least 362", len(data))
	}
	var attrs []SmartAttribute
	const (
		tableStart = 2  // bytes 0-1 are the SMART structure revision
		entrySize  = 12
		numEntries = 30
	)
	for i := 0; i < numEntries; i++ {
		off := tableStart + i*entrySize
		if off+entrySize > len(data) {
			break
		}
		id := data[off]
		if id == 0 {
			continue
		}
		var raw [6]byte
		copy(raw[:], data[off+5:off+11])
		attrs = append(attrs, SmartAttribute{
			ID:       id,
			Name:     attributeName(id),
			Current:  data[off+3],
			Worst:    data[off+4],
			Raw:      raw,
			RawValue: rawAsUint48(raw),
		})
	}
	return attrs, nil
}

// ApplyThresholds decodes a 512-byte ATA SMART READ THRESHOLDS buffer
// (same 12-byte-per-entry layout, but byte 1 of each entry is the
// threshold value) and fills in the Threshold field of each matching
// attribute in attrs, by ID.
func ApplyThresholds(attrs []SmartAttribute, thresholdData []byte) {
	if len(thresholdData) < 362 {
		return
	}
	thresholds := make(map[byte]byte)
	const (
		tableStart = 2
		entrySize  = 12
		numEntries = 30
	)
	for i := 0; i < numEntries; i++ {
		off := tableStart + i*entrySize
		if off+entrySize > len(thresholdData) {
			break
		}
		id := thresholdData[off]
		if id == 0 {
			continue
		}
		thresholds[id] = thresholdData[off+1]
	}
	for i := range attrs {
		if t, ok := thresholds[attrs[i].ID]; ok {
			attrs[i].Threshold = t
		}
	}
}

func rawAsUint48(raw [6]byte) uint64 {
	var v uint64
	for i := 5; i >= 0; i-- {
		v = v<<8 | uint64(raw[i])
	}
	return v
}

// attrByID returns the first attribute with the given ID and whether one
// was found.
func attrByID(attrs []SmartAttribute, id byte) (SmartAttribute, bool) {
	for _, a := range attrs {
		if a.ID == id {
			return a, true
		}
	}
	return SmartAttribute{}, false
}

// TemperatureFromAttributes returns the Temperature attribute's current
// reading in Celsius, or 0 if it's not present. By near-universal
// convention the lowest raw byte is the current temperature in Celsius;
// the remaining raw bytes (when used at all) hold historical min/max,
// which this app doesn't need.
func TemperatureFromAttributes(attrs []SmartAttribute) int {
	if a, ok := attrByID(attrs, attrTemperature); ok {
		return int(a.Raw[0])
	}
	return 0
}

// EvaluateATAHealth applies the same kind of rule most consumer disk-health
// tools use: a drive is "Bad" once an attribute has actually crossed its
// own failure threshold, or once an uncorrectable-sector-level error has
// been seen (ATA's own thresholds are notoriously lenient -- SMART's
// official pass/fail is not a reliable "drive is fine" signal by itself).
// Short of that, any sign that something has already gone wrong at least
// once (a reallocated sector, a CRC error) is "Caution": worth watching,
// not yet worth an alarm.
func EvaluateATAHealth(attrs []SmartAttribute) (HealthStatus, string) {
	for _, a := range attrs {
		if a.Threshold != 0 && a.Threshold != 1 && a.Current <= a.Threshold {
			return HealthBad, fmt.Sprintf("%s has crossed its failure threshold", a.Name)
		}
	}
	if a, ok := attrByID(attrs, attrPendingSectors); ok && a.RawValue > 0 {
		return HealthBad, fmt.Sprintf("%d sector(s) pending reallocation", a.RawValue)
	}
	if a, ok := attrByID(attrs, attrOfflineUncorrect); ok && a.RawValue > 0 {
		return HealthBad, fmt.Sprintf("%d uncorrectable sector(s) found offline", a.RawValue)
	}

	var reasons []string
	if a, ok := attrByID(attrs, attrReallocatedSectors); ok && a.RawValue > 0 {
		reasons = append(reasons, fmt.Sprintf("%d sector(s) reallocated", a.RawValue))
	}
	if a, ok := attrByID(attrs, attrReallocationEvents); ok && a.RawValue > 0 {
		reasons = append(reasons, fmt.Sprintf("%d reallocation event(s)", a.RawValue))
	}
	if a, ok := attrByID(attrs, attrReportedUncorrect); ok && a.RawValue > 0 {
		reasons = append(reasons, fmt.Sprintf("%d reported uncorrectable error(s)", a.RawValue))
	}
	if a, ok := attrByID(attrs, attrCommandTimeout); ok && a.RawValue > 0 {
		reasons = append(reasons, fmt.Sprintf("%d command timeout(s)", a.RawValue))
	}
	if a, ok := attrByID(attrs, attrUDMACRCErrors); ok && a.RawValue > 0 {
		reasons = append(reasons, fmt.Sprintf("%d UDMA CRC error(s)", a.RawValue))
	}
	if len(reasons) > 0 {
		return HealthCaution, strings.Join(reasons, "; ")
	}
	return HealthGood, ""
}
