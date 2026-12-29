package smart

import "testing"

func buildNVMeHealthLog(criticalWarning byte, tempKelvin uint16, availSpare, spareThresh, pctUsed byte,
	dataUnitsRead, dataUnitsWritten, powerCycles, powerOnHours, unsafeShutdowns, mediaErrors uint64) []byte {
	buf := make([]byte, 512)
	buf[0] = criticalWarning
	buf[1] = byte(tempKelvin)
	buf[2] = byte(tempKelvin >> 8)
	buf[3] = availSpare
	buf[4] = spareThresh
	buf[5] = pctUsed
	putLE64(buf[32:40], dataUnitsRead)
	putLE64(buf[48:56], dataUnitsWritten)
	putLE64(buf[88:96], powerCycles)
	putLE64(buf[96:104], powerOnHours)
	putLE64(buf[104:112], unsafeShutdowns)
	putLE64(buf[112:120], mediaErrors)
	return buf
}

func putLE64(b []byte, v uint64) {
	for i := 0; i < 8; i++ {
		b[i] = byte(v >> (8 * i))
	}
}

func TestParseNVMeHealthLog(t *testing.T) {
	buf := buildNVMeHealthLog(0, 313, 100, 10, 5, 1_000_000, 2_000_000, 42, 8760, 1, 0)
	h, err := ParseNVMeHealthLog(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h.TemperatureC != 40 { // 313K - 273 = 40C
		t.Errorf("TemperatureC = %d, want 40", h.TemperatureC)
	}
	if h.AvailableSpare != 100 || h.SpareThreshold != 10 || h.PercentageUsed != 5 {
		t.Errorf("spare/used = %d/%d/%d", h.AvailableSpare, h.SpareThreshold, h.PercentageUsed)
	}
	if h.DataUnitsRead != 1_000_000 || h.DataUnitsWritten != 2_000_000 {
		t.Errorf("data units = %d/%d", h.DataUnitsRead, h.DataUnitsWritten)
	}
	if h.PowerCycles != 42 || h.PowerOnHours != 8760 || h.UnsafeShutdowns != 1 {
		t.Errorf("power cycles/on-hours/unsafe = %d/%d/%d", h.PowerCycles, h.PowerOnHours, h.UnsafeShutdowns)
	}
}

func TestParseNVMeHealthLogTooShort(t *testing.T) {
	if _, err := ParseNVMeHealthLog(make([]byte, 10)); err == nil {
		t.Error("expected an error for a too-short buffer")
	}
}

func TestEvaluateNVMeHealthGood(t *testing.T) {
	h := NVMeHealth{PercentageUsed: 10}
	status, _ := EvaluateNVMeHealth(h)
	if status != HealthGood {
		t.Errorf("status = %s, want Good", status)
	}
}

func TestEvaluateNVMeHealthCautionNearEndOfLife(t *testing.T) {
	h := NVMeHealth{PercentageUsed: 85}
	status, reason := EvaluateNVMeHealth(h)
	if status != HealthCaution {
		t.Errorf("status = %s (%s), want Caution", status, reason)
	}
}

func TestEvaluateNVMeHealthBadOnCriticalWarning(t *testing.T) {
	h := NVMeHealth{CriticalWarning: cwReliabilityDegrad}
	status, reason := EvaluateNVMeHealth(h)
	if status != HealthBad {
		t.Errorf("status = %s (%s), want Bad", status, reason)
	}
}

func TestEvaluateNVMeHealthBadOnMediaErrors(t *testing.T) {
	h := NVMeHealth{MediaErrors: 3}
	status, _ := EvaluateNVMeHealth(h)
	if status != HealthBad {
		t.Errorf("status = %s, want Bad", status)
	}
}

func TestEvaluateNVMeHealthBadAtFullEndurance(t *testing.T) {
	h := NVMeHealth{PercentageUsed: 100}
	status, _ := EvaluateNVMeHealth(h)
	if status != HealthBad {
		t.Errorf("status = %s, want Bad", status)
	}
}
