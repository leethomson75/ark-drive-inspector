//go:build windows

package smart

import (
	"encoding/binary"
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
)

// This file talks to Windows storage IOCTLs that golang.org/x/sys/windows
// doesn't wrap (they're rare enough that the package has never needed
// them): IOCTL_STORAGE_QUERY_PROPERTY, IOCTL_DISK_GET_LENGTH_INFO, and
// IOCTL_ATA_PASS_THROUGH. The numeric IOCTL codes and struct layouts below
// are all from the public Windows SDK headers (winioctl.h, ntddscsi.h) --
// not guesses -- but, like subnet_windows.go and icmp_windows.go before
// it, this can only be fully exercised on a real Windows machine; there's
// no way to run it in this sandbox. It's written to degrade gracefully
// per-drive (see ListDrives) specifically because of that: a wrong guess
// about one drive's bus type or a failed IOCTL shows up as "health data
// unavailable" for that one drive, not a crash.

const (
	genericRead     = 0x80000000
	genericWrite    = 0x40000000
	fileShareRead   = 0x00000001
	fileShareWrite  = 0x00000002
	openExisting    = 3
	ioctlDiskLength = 0x0007405C // IOCTL_DISK_GET_LENGTH_INFO
	ioctlStorageQP  = 0x002D1400 // IOCTL_STORAGE_QUERY_PROPERTY
	ioctlATAPass    = 0x0004D02C // IOCTL_ATA_PASS_THROUGH

	storageDeviceProperty          = 0
	propertyStandardQuery          = 0
	storageDeviceProtocolSpecific  = 50 // StorageDeviceProtocolSpecificProperty (49 is the *adapter*-level StorageAdapterProtocolSpecificProperty -- easy to mix up, and a real bug this app shipped with once already)
	busTypeNvme            uint32 = 17
)

// openPhysicalDrive opens \\.\PhysicalDrive<index> for direct I/O. This is
// exactly the call that fails with "access is denied" when the process
// isn't elevated -- which is why app.manifest requires administrator.
func openPhysicalDrive(index int) (windows.Handle, error) {
	path := fmt.Sprintf(`\\.\PhysicalDrive%d`, index)
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	h, err := windows.CreateFile(p, genericRead|genericWrite, fileShareRead|fileShareWrite, nil, openExisting, 0, 0)
	if err != nil {
		return 0, err
	}
	return h, nil
}

// deviceDescriptor holds the fields ListDrives needs out of a
// STORAGE_DEVICE_DESCRIPTOR.
type deviceDescriptor struct {
	VendorID, ProductID, ProductRevision, SerialNumber string
	BusType                                            uint32
	RemovableMedia                                     bool
}

// queryStorageDeviceDescriptor issues IOCTL_STORAGE_QUERY_PROPERTY for
// StorageDeviceProperty, which works the same way across ATA, SATA, NVMe
// and USB-bridged drives -- it's the one query that reliably tells us
// which of those we're dealing with (via BusType), even before we've
// tried anything bus-specific.
func queryStorageDeviceDescriptor(h windows.Handle) (deviceDescriptor, error) {
	// STORAGE_PROPERTY_QUERY: PropertyId (ULONG) + QueryType (ULONG) + a
	// 1-byte AdditionalParameters placeholder, which StorageDeviceProperty
	// doesn't use. Naively that's 9 bytes -- but C pads the struct's total
	// size up to the alignment of its largest member (4, for the two
	// ULONGs), so sizeof(STORAGE_PROPERTY_QUERY) is actually 12, and the
	// driver validates InputBufferLength against that real, padded size.
	// This was the actual bug behind "the command length is incorrect"
	// all along -- both earlier fixes (IOCTL_DISK_GET_LENGTH_INFO's CTL_CODE,
	// then STORAGE_PROTOCOL_SPECIFIC_DATA's size in queryNVMeHealthLog) were
	// real bugs too, but this call runs first and was failing before either
	// of those ever got reached.
	in := make([]byte, 12)
	binary.LittleEndian.PutUint32(in[0:4], storageDeviceProperty)
	binary.LittleEndian.PutUint32(in[4:8], propertyStandardQuery)

	out := make([]byte, 1024)
	var returned uint32
	err := windows.DeviceIoControl(h, ioctlStorageQP, &in[0], uint32(len(in)), &out[0], uint32(len(out)), &returned, nil)
	if err != nil {
		return deviceDescriptor{}, fmt.Errorf("IOCTL_STORAGE_QUERY_PROPERTY: %w", err)
	}
	if returned < 36 {
		return deviceDescriptor{}, fmt.Errorf("STORAGE_DEVICE_DESCRIPTOR too short: %d bytes", returned)
	}

	readOffsetString := func(fieldOffset int) string {
		off := binary.LittleEndian.Uint32(out[fieldOffset : fieldOffset+4])
		if off == 0 || int(off) >= len(out) {
			return ""
		}
		end := int(off)
		for end < len(out) && out[end] != 0 {
			end++
		}
		return strings.TrimSpace(string(out[off:end]))
	}

	return deviceDescriptor{
		VendorID:        readOffsetString(12),
		ProductID:       readOffsetString(16),
		ProductRevision: readOffsetString(20),
		SerialNumber:    readOffsetString(24),
		BusType:         binary.LittleEndian.Uint32(out[28:32]),
		RemovableMedia:  out[10] != 0,
	}, nil
}

// queryDiskLengthBytes issues IOCTL_DISK_GET_LENGTH_INFO, which returns
// the drive's total size as a single 64-bit byte count.
func queryDiskLengthBytes(h windows.Handle) (uint64, error) {
	out := make([]byte, 8)
	var returned uint32
	err := windows.DeviceIoControl(h, ioctlDiskLength, nil, 0, &out[0], uint32(len(out)), &returned, nil)
	if err != nil {
		return 0, fmt.Errorf("IOCTL_DISK_GET_LENGTH_INFO: %w", err)
	}
	return binary.LittleEndian.Uint64(out), nil
}

// sendATAPassThrough issues one ATA command via IOCTL_ATA_PASS_THROUGH and
// returns the dataLen bytes of data it reads back. taskFile is the 8 ATA
// task-file registers in CurrentTaskFile order: {Features, SectorCount,
// LBALow, LBAMid, LBAHigh, Device, Command, Control}.
//
// The ATA_PASS_THROUGH_EX header is 48 bytes on 64-bit Windows (not 40 --
// ULONG_PTR alignment pads it); this builds that header by hand into a
// single buffer with the data region immediately after it, exactly the
// layout Microsoft's own sample code for this IOCTL uses: one buffer
// serves as both input and output, with DataBufferOffset pointing at the
// data region within it.
func sendATAPassThrough(h windows.Handle, taskFile [8]byte, dataLen int) ([]byte, error) {
	const headerLen = 48
	const ataFlagsDRDYRequired = 0x01
	const ataFlagsDataIn = 0x02

	buf := make([]byte, headerLen+dataLen)
	binary.LittleEndian.PutUint16(buf[0:2], headerLen)                       // Length
	binary.LittleEndian.PutUint16(buf[2:4], ataFlagsDRDYRequired|ataFlagsDataIn) // AtaFlags
	binary.LittleEndian.PutUint32(buf[8:12], uint32(dataLen))                // DataTransferLength
	binary.LittleEndian.PutUint32(buf[12:16], 10)                            // TimeOutValue (seconds)
	binary.LittleEndian.PutUint64(buf[24:32], uint64(headerLen))             // DataBufferOffset
	copy(buf[40:48], taskFile[:])                                            // CurrentTaskFile

	var returned uint32
	err := windows.DeviceIoControl(h, ioctlATAPass, &buf[0], uint32(len(buf)), &buf[0], uint32(len(buf)), &returned, nil)
	if err != nil {
		return nil, fmt.Errorf("IOCTL_ATA_PASS_THROUGH: %w", err)
	}
	return buf[headerLen : headerLen+dataLen], nil
}

func ataIdentifyDevice(h windows.Handle) ([]byte, error) {
	taskFile := [8]byte{0, 0, 0, 0, 0, 0, 0xEC, 0} // command 0xEC = IDENTIFY DEVICE
	return sendATAPassThrough(h, taskFile, 512)
}

func ataSMARTReadData(h windows.Handle) ([]byte, error) {
	// SMART commands all go through command 0xB0, with the SMART
	// signature bytes 0x4F/0xC2 in LBA Mid/High and the subcommand in
	// Features. 0xD0 = SMART READ DATA.
	taskFile := [8]byte{0xD0, 1, 0, 0x4F, 0xC2, 0xA0, 0xB0, 0}
	return sendATAPassThrough(h, taskFile, 512)
}

func ataSMARTReadThresholds(h windows.Handle) ([]byte, error) {
	taskFile := [8]byte{0xD1, 1, 0, 0x4F, 0xC2, 0xA0, 0xB0, 0}
	return sendATAPassThrough(h, taskFile, 512)
}

// queryNVMeHealthLog issues IOCTL_STORAGE_QUERY_PROPERTY for
// StorageDeviceProtocolSpecificProperty, asking for NVMe log page 0x02
// (SMART/Health Information) -- the Windows 10+ supported way to read
// NVMe health without a vendor-specific driver.
func queryNVMeHealthLog(h windows.Handle) ([]byte, error) {
	const logPageSMARTHealth = 0x02
	const protocolTypeNVMe = 3
	const nvmeDataTypeLogPage = 2

	// STORAGE_PROPERTY_QUERY (8 bytes: PropertyId, QueryType) followed by
	// STORAGE_PROTOCOL_SPECIFIC_DATA -- 10 ULONGs (40 bytes), not 6: ProtocolType,
	// DataType, ProtocolDataRequestValue, ProtocolDataRequestSubValue,
	// ProtocolDataOffset, ProtocolDataLength, FixedProtocolReturnData,
	// ProtocolDataRequestSubValue2/3/4. Getting this short (as an earlier
	// version of this function did, at 24 bytes) is exactly what produces
	// Windows' "the command length is incorrect" from DeviceIoControl --
	// the driver validates the input buffer against the real 40-byte
	// struct size before it even looks at the fields inside it.
	const protocolSpecificLen = 40
	in := make([]byte, 8+protocolSpecificLen)
	binary.LittleEndian.PutUint32(in[0:4], storageDeviceProtocolSpecific)
	binary.LittleEndian.PutUint32(in[4:8], propertyStandardQuery)
	psd := in[8:]
	binary.LittleEndian.PutUint32(psd[0:4], protocolTypeNVMe)
	binary.LittleEndian.PutUint32(psd[4:8], nvmeDataTypeLogPage)
	binary.LittleEndian.PutUint32(psd[8:12], logPageSMARTHealth)
	binary.LittleEndian.PutUint32(psd[20:24], 512) // ProtocolDataLength: we want the full 512-byte log page

	// The OUTPUT buffer is not a mirror of the input: Windows returns a
	// STORAGE_PROTOCOL_DATA_DESCRIPTOR, which is Version(4) + Size(4) +
	// an embedded STORAGE_PROTOCOL_SPECIFIC_DATA(40) -- 48 bytes of header
	// before the log page payload, not the 40-byte input shape reused as
	// a header, which is what an earlier version of this function
	// (wrongly) assumed.
	const descriptorHeaderLen = 8 + protocolSpecificLen // Version + Size + embedded ProtocolSpecificData
	out := make([]byte, descriptorHeaderLen+512)
	var returned uint32
	err := windows.DeviceIoControl(h, ioctlStorageQP, &in[0], uint32(len(in)), &out[0], uint32(len(out)), &returned, nil)
	if err != nil {
		return nil, fmt.Errorf("IOCTL_STORAGE_QUERY_PROPERTY (NVMe log page): %w", err)
	}
	// ProtocolDataOffset/ProtocolDataLength live inside the embedded
	// STORAGE_PROTOCOL_SPECIFIC_DATA, which starts at byte 8 of the
	// descriptor (after Version+Size); within that struct they're at
	// relative offsets 16 and 20. ProtocolDataOffset itself is documented
	// as measured from the start of STORAGE_PROTOCOL_SPECIFIC_DATA (its
	// "typical value" is sizeof(STORAGE_PROTOCOL_SPECIFIC_DATA) -- i.e.
	// the payload normally starts right after it), so the payload's
	// absolute position in out is 8 (the Version+Size we skipped) plus
	// that offset.
	specificData := out[8 : 8+protocolSpecificLen]
	dataOffset := binary.LittleEndian.Uint32(specificData[16:20])
	dataLen := binary.LittleEndian.Uint32(specificData[20:24])
	start := 8 + int(dataOffset)
	end := start + int(dataLen)
	if dataOffset == 0 || start < 0 || end > len(out) || dataLen < 120 {
		return nil, fmt.Errorf("NVMe log page response malformed (offset=%d length=%d)", dataOffset, dataLen)
	}
	return out[start:end], nil
}

// ListDrives enumerates \\.\PhysicalDrive0 upward, reading identity, size
// and health data for each. A drive that fails any individual step (an
// unsupported bus, a USB bridge that doesn't pass ATA commands through,
// anything) is still returned with whatever was learned and ReadErr set,
// rather than being dropped or aborting the whole scan -- the same
// per-device degrade-gracefully approach the IP Scanner takes with
// missing vendor/MAC lookups.
func ListDrives() ([]Drive, error) {
	var drives []Drive
	const maxDrives = 32
	for i := 0; i < maxDrives; i++ {
		h, err := openPhysicalDrive(i)
		if err != nil {
			continue // most likely: no drive at this index
		}
		d := Drive{Index: i, Status: HealthUnknown}

		desc, err := queryStorageDeviceDescriptor(h)
		if err != nil {
			d.ReadErr = err.Error()
			windows.CloseHandle(h)
			drives = append(drives, d)
			continue
		}
		if size, err := queryDiskLengthBytes(h); err == nil {
			d.SizeBytes = size
		}

		switch desc.BusType {
		case busTypeNvme:
			d.Interface = InterfaceNVMe
			d.IsSSD = true
			d.Model = firstNonEmpty(desc.ProductID, desc.VendorID)
			d.Serial = desc.SerialNumber
			d.Firmware = desc.ProductRevision
			if raw, err := queryNVMeHealthLog(h); err != nil {
				d.ReadErr = err.Error()
			} else if health, err := ParseNVMeHealthLog(raw); err != nil {
				d.ReadErr = err.Error()
			} else {
				d.NVMe = &health
				d.TemperatureC = health.TemperatureC
				d.Status, d.StatusReason = EvaluateNVMeHealth(health)
			}
		default:
			d.Interface = InterfaceATA
			d.Model = firstNonEmpty(desc.ProductID, desc.VendorID)
			d.Serial = desc.SerialNumber
			d.Firmware = desc.ProductRevision
			if idData, err := ataIdentifyDevice(h); err == nil {
				if info, err := ParseIdentifyDevice(idData); err == nil {
					if info.Model != "" {
						d.Model = info.Model
					}
					if info.Serial != "" {
						d.Serial = info.Serial
					}
					if info.Firmware != "" {
						d.Firmware = info.Firmware
					}
					d.IsSSD = info.IsSSD
				}
			}
			smartData, err := ataSMARTReadData(h)
			if err != nil {
				d.ReadErr = err.Error()
			} else if attrs, err := ParseSMARTAttributeTable(smartData); err != nil {
				d.ReadErr = err.Error()
			} else {
				if thresholdData, err := ataSMARTReadThresholds(h); err == nil {
					ApplyThresholds(attrs, thresholdData)
				}
				d.ATA = &ATAHealth{Attributes: attrs}
				d.TemperatureC = TemperatureFromAttributes(attrs)
				d.Status, d.StatusReason = EvaluateATAHealth(attrs)
			}
		}

		windows.CloseHandle(h)
		drives = append(drives, d)
	}
	return drives, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
