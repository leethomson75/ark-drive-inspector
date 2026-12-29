package smart

// ataAttributeNames maps standard ATA SMART attribute IDs to the names
// most disk-health tools (CrystalDiskInfo, smartctl, etc.) show for them.
// IDs are not formally standardised -- vendors are free to reuse them --
// but these are the conventional meanings in near-universal use, and are
// shown as "Attribute <n>" when an ID isn't in this table.
var ataAttributeNames = map[byte]string{
	1:   "Raw Read Error Rate",
	2:   "Throughput Performance",
	3:   "Spin-Up Time",
	4:   "Start/Stop Count",
	5:   "Reallocated Sectors Count",
	7:   "Seek Error Rate",
	8:   "Seek Time Performance",
	9:   "Power-On Hours",
	10:  "Spin Retry Count",
	11:  "Recalibration Retries",
	12:  "Power Cycle Count",
	13:  "Soft Read Error Rate",
	170: "Available Reserved Space",
	171: "SSD Program Fail Count",
	172: "SSD Erase Fail Count",
	173: "SSD Wear Leveling Count",
	174: "Unexpected Power Loss Count",
	175: "Program Fail Count",
	176: "Erase Fail Count",
	177: "Wear Leveling Count",
	178: "Used Reserved Block Count",
	179: "Used Reserved Block Count Total",
	180: "Unused Reserved Block Count Total",
	181: "Program Fail Count Total",
	182: "Erase Fail Count Total",
	183: "SATA Downshift / Runtime Bad Block",
	184: "End-to-End Error",
	187: "Reported Uncorrectable Errors",
	188: "Command Timeout",
	189: "High Fly Writes",
	190: "Airflow Temperature",
	191: "G-Sense Error Rate",
	192: "Power-Off Retract Count",
	193: "Load Cycle Count",
	194: "Temperature",
	195: "Hardware ECC Recovered",
	196: "Reallocation Event Count",
	197: "Current Pending Sector Count",
	198: "Offline Uncorrectable Sector Count",
	199: "UDMA CRC Error Count",
	200: "Multi-Zone Error Rate",
	202: "Data Address Mark Errors",
	230: "Drive Life Protection Status",
	231: "SSD Life Left",
	232: "Available Reserved Space",
	233: "Media Wearout Indicator / Lifetime Writes",
	234: "Average/Max Erase Count",
	241: "Total LBAs Written",
	242: "Total LBAs Read",
	249: "NAND Writes (1GiB)",
}

func attributeName(id byte) string {
	if name, ok := ataAttributeNames[id]; ok {
		return name
	}
	return "Attribute"
}

// Attributes this package specifically checks when judging health -- kept
// as named constants rather than bare numbers scattered through the
// evaluation logic below.
const (
	attrReallocatedSectors = 5
	attrPowerOnHours       = 9
	attrReallocationEvents = 196
	attrPendingSectors     = 197
	attrOfflineUncorrect   = 198
	attrUDMACRCErrors      = 199
	attrReportedUncorrect  = 187
	attrCommandTimeout     = 188
	attrTemperature        = 194
)
