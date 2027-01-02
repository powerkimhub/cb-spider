// Cloud Driver Interface of CB-Spider.
// The CB-Spider is a sub-Framework of the Cloud-Barista Multi-Cloud Project.
// The CB-Spider Mission is to connect all the clouds with a single interface.
//
//      * Cloud-Barista: https://github.com/cloud-barista
//
// This is Resouces interfaces of Cloud Driver.
//
// by CB-Spider Team, 2022.08.

package resources

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// -------- Const
type DiskStatus string

const (
	DiskCreating  DiskStatus = "Creating"
	DiskAvailable DiskStatus = "Available"
	DiskAttached  DiskStatus = "Attached"
	DiskDeleting  DiskStatus = "Deleting"
	DiskError     DiskStatus = "Error"
)

// -------- Info Structure
// DiskInfo represents the information of a Disk resource.
type DiskInfo struct {
	IId  IID    `json:"IId" validate:"required"`                       // {NameId, SystemId}
	Zone string `json:"Zone" validate:"required" example:"us-east-1a"` // Target Zone Name

	DiskType    string `json:"DiskType" validate:"required" example:"gp2"`    // "gp2", "Premium SSD", ...
	DiskSizeGiB string `json:"DiskSizeGiB" validate:"required" example:"100"` // Disk size in GiB (2^30 bytes), the unit of the CSP disk APIs; the primary field. Request: "", "default", "50", ...; response: set by the driver
	// The same size in decimal GB (10^9 bytes), derived by the Spider server from DiskSizeGiB in responses.
	//
	// Deprecated: planned for removal in a future release; use DiskSizeGiB instead.
	DiskSizeGB string `json:"DiskSizeGB" validate:"required" example:"107"`
	// Legacy alias of DiskSizeGiB (same GiB value), kept for backward compatibility.
	//
	// Deprecated: planned for removal in a future release; use DiskSizeGiB instead.
	DiskSize string `json:"DiskSize" validate:"required" example:"100"`

	Status  DiskStatus `json:"Status" validate:"required" example:"Available"`
	OwnerVM IID        `json:"OwnerVM" validate:"omitempty"` // When the Status is DiskAttached

	CreatedTime  time.Time  `json:"CreatedTime" validate:"required"`             // The time when the disk was created
	TagList      []KeyValue `json:"TagList,omitempty" validate:"omitempty"`      // A list of tags associated with this disk
	KeyValueList []KeyValue `json:"KeyValueList,omitempty" validate:"omitempty"` // Additional key-value pairs associated with this disk
}

// -------- Disk API
type DiskHandler interface {

	//------ Disk Management
        ListIID() ([]*IID, error)
	CreateDisk(DiskReqInfo DiskInfo) (DiskInfo, error)
	ListDisk() ([]*DiskInfo, error)
	GetDisk(diskIID IID) (DiskInfo, error)
	ChangeDiskSize(diskIID IID, size string) (bool, error) // size: new size in GiB
	DeleteDisk(diskIID IID) (bool, error)

	//------ Disk Attachment
	AttachDisk(diskIID IID, ownerVM IID) (DiskInfo, error)
	DetachDisk(diskIID IID, ownerVM IID) (bool, error)
}

// NormalizeDiskSizeRequest resolves the requested size of a Disk create request. DiskSizeGiB is the
// primary field and DiskSize is its legacy alias kept for backward compatibility: both hold the
// same value in GiB. The caller may set either one; if both are set, they must be equal ("default"
// matches "default" in any case). On success both fields hold the same value and DiskSizeGB is
// cleared, as it is a response-only field.
func NormalizeDiskSizeRequest(info *DiskInfo) error {
	if info == nil {
		return nil
	}
	gib, err := ResolveDiskSizeGiB(info.DiskSizeGiB, info.DiskSize, "DiskSizeGiB", "DiskSize")
	if err != nil {
		return err
	}
	info.DiskSizeGiB = gib
	info.DiskSize = gib
	info.DiskSizeGB = ""
	return nil
}

// ResolveDiskSizeGiB returns the disk size in GiB from a primary GiB value and its legacy alias
// (same GiB value). Either may be empty; if both are set, they must be equal.
func ResolveDiskSizeGiB(gib, legacy, gibName, legacyName string) (string, error) {
	gib = strings.TrimSpace(gib)
	legacy = strings.TrimSpace(legacy)
	if gib != "" && legacy != "" && !sameRootDiskSize(gib, legacy) {
		return "", fmt.Errorf("%s (%s) and %s (%s) differ: %s is a legacy alias of %s (both in GiB); set only %s", gibName, gib, legacyName, legacy, legacyName, gibName, gibName)
	}
	if gib == "" {
		gib = legacy
	}
	return gib, nil
}

// FillDiskSize makes DiskSizeGiB and its legacy alias DiskSize hold the same value in a Disk
// response, and derives DiskSizeGB (decimal GB) from DiskSizeGiB. Drivers set DiskSizeGiB;
// DiskSize is only a fallback for a driver that did not. A value that is not a number (empty when
// the CSP does not report the size) is copied to DiskSizeGB as it is.
func FillDiskSize(info *DiskInfo) {
	if info == nil {
		return
	}
	if info.DiskSizeGiB == "" {
		info.DiskSizeGiB = info.DiskSize
	}
	info.DiskSize = info.DiskSizeGiB
	if gib, err := strconv.ParseFloat(info.DiskSizeGiB, 64); err == nil && gib >= 0 {
		info.DiskSizeGB = ConvertSizeGiBToGB(info.DiskSizeGiB)
	} else {
		info.DiskSizeGB = info.DiskSizeGiB
	}
}
