package smart

import "testing"

// ataStringWord encodes an ASCII string into the ATA-IDENTIFY byte-swapped
// form a real buffer would contain, so tests can build synthetic IDENTIFY
// buffers without hand-swapping every pair themselves.
func ataStringWord(s string, byteLen int) []byte {
	padded := make([]byte, byteLen)
	copy(padded, []byte(s))
	for i := len(s); i < byteLen; i++ {
		padded[i] = ' '
	}
	return ataSwapBytes(padded)
}

func buildIdentifyBuffer(model, serial, firmware string, rotationRate uint16) []byte {
	buf := make([]byte, 512)
	copy(buf[20:40], ataStringWord(serial, 20))
	copy(buf[46:54], ataStringWord(firmware, 8))
	copy(buf[54:94], ataStringWord(model, 40))
	buf[434] = byte(rotationRate)
	buf[435] = byte(rotationRate >> 8)
	return buf
}

func TestParseIdentifyDeviceHDD(t *testing.T) {
	buf := buildIdentifyBuffer("WDC WD40EFRX-68N32N0", "WD-WCC7K1234567", "82.00A82", 5400)
	info, err := ParseIdentifyDevice(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Model != "WDC WD40EFRX-68N32N0" {
		t.Errorf("Model = %q", info.Model)
	}
	if info.Serial != "WD-WCC7K1234567" {
		t.Errorf("Serial = %q", info.Serial)
	}
	if info.Firmware != "82.00A82" {
		t.Errorf("Firmware = %q", info.Firmware)
	}
	if info.IsSSD {
		t.Error("expected IsSSD = false for a 5400 RPM rotation rate")
	}
}

func TestParseIdentifyDeviceSSD(t *testing.T) {
	buf := buildIdentifyBuffer("Samsung SSD 870 EVO 1TB", "S6PWNJ0R123456", "SVT02B6Q", 1)
	info, err := ParseIdentifyDevice(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !info.IsSSD {
		t.Error("expected IsSSD = true for rotation rate 1")
	}
}

func TestParseIdentifyDeviceTooShort(t *testing.T) {
	if _, err := ParseIdentifyDevice(make([]byte, 10)); err == nil {
		t.Error("expected an error for a too-short buffer")
	}
}

// setSMARTEntry writes one 12-byte SMART attribute entry into buf at slot
// index i (0-29), matching ParseSMARTAttributeTable's expected layout.
func setSMARTEntry(buf []byte, i int, id, current, worst byte, raw uint64) {
	off := 2 + i*12
	buf[off] = id
	buf[off+3] = current
	buf[off+4] = worst
	for b := 0; b < 6; b++ {
		buf[off+5+b] = byte(raw >> (8 * b))
	}
}

func TestParseSMARTAttributeTable(t *testing.T) {
	buf := make([]byte, 512)
	setSMARTEntry(buf, 0, attrReallocatedSectors, 100, 100, 3)
	setSMARTEntry(buf, 1, attrPowerOnHours, 90, 90, 12345)
	// slot 2 left as all-zero (ID 0) -- should be skipped.

	attrs, err := ParseSMARTAttributeTable(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(attrs) != 2 {
		t.Fatalf("got %d attributes, want 2 (zero-ID slot should be skipped): %+v", len(attrs), attrs)
	}
	if attrs[0].ID != attrReallocatedSectors || attrs[0].RawValue != 3 {
		t.Errorf("attrs[0] = %+v", attrs[0])
	}
	if attrs[1].ID != attrPowerOnHours || attrs[1].RawValue != 12345 {
		t.Errorf("attrs[1] = %+v", attrs[1])
	}
}

func TestApplyThresholds(t *testing.T) {
	buf := make([]byte, 512)
	setSMARTEntry(buf, 0, attrReallocatedSectors, 100, 100, 0)
	attrs, _ := ParseSMARTAttributeTable(buf)

	thresholds := make([]byte, 512)
	thresholds[2] = attrReallocatedSectors
	thresholds[3] = 36 // byte offset+1 is the threshold value

	ApplyThresholds(attrs, thresholds)
	if attrs[0].Threshold != 36 {
		t.Errorf("Threshold = %d, want 36", attrs[0].Threshold)
	}
}

func TestEvaluateATAHealthGood(t *testing.T) {
	attrs := []SmartAttribute{
		{ID: attrReallocatedSectors, Current: 100, Worst: 100, Threshold: 36, RawValue: 0},
		{ID: attrPowerOnHours, Current: 90, Worst: 90, Threshold: 0, RawValue: 8000},
	}
	status, reason := EvaluateATAHealth(attrs)
	if status != HealthGood {
		t.Errorf("status = %s (%s), want Good", status, reason)
	}
}

func TestEvaluateATAHealthCautionOnReallocatedSectors(t *testing.T) {
	attrs := []SmartAttribute{
		{ID: attrReallocatedSectors, Current: 95, Worst: 95, Threshold: 36, RawValue: 3},
	}
	status, reason := EvaluateATAHealth(attrs)
	if status != HealthCaution {
		t.Errorf("status = %s, want Caution", status)
	}
	if reason == "" {
		t.Error("expected a non-empty reason")
	}
}

func TestEvaluateATAHealthBadOnPendingSectors(t *testing.T) {
	attrs := []SmartAttribute{
		{ID: attrPendingSectors, Current: 100, Worst: 100, Threshold: 0, RawValue: 2},
	}
	status, _ := EvaluateATAHealth(attrs)
	if status != HealthBad {
		t.Errorf("status = %s, want Bad", status)
	}
}

func TestEvaluateATAHealthBadOnThresholdCrossed(t *testing.T) {
	attrs := []SmartAttribute{
		{ID: 7, Current: 10, Worst: 10, Threshold: 30, RawValue: 0}, // current below its own threshold
	}
	status, reason := EvaluateATAHealth(attrs)
	if status != HealthBad {
		t.Errorf("status = %s (%s), want Bad", status, reason)
	}
}

func TestTemperatureFromAttributes(t *testing.T) {
	attrs := []SmartAttribute{
		{ID: attrTemperature, Raw: [6]byte{37, 0, 0, 0, 0, 0}},
	}
	if got := TemperatureFromAttributes(attrs); got != 37 {
		t.Errorf("TemperatureFromAttributes() = %d, want 37", got)
	}
}

func TestTemperatureFromAttributesMissing(t *testing.T) {
	if got := TemperatureFromAttributes(nil); got != 0 {
		t.Errorf("TemperatureFromAttributes(nil) = %d, want 0", got)
	}
}
