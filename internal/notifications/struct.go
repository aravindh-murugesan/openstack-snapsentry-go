package notifications

import (
	"time"

	"github.com/aravindh-murugesan/openstack-snapsentry-go/internal/policy"
)

type SnapshotCreationFailure struct {
	Service          string                      `json:"service"`
	VMName           string                      `json:"virtual_machine_name,omitempty"`
	VMID             string                      `json:"virtual_machine_id,omitempty"`
	ProjectID        string                      `json:"project_id"`
	VolumeID         string                      `json:"volume_id"`
	SnapshotName     string                      `json:"snapshot_name"`
	SnapshotID       string                      `json:"snapshot_id"`
	SnapshotMetadata policy.SnapshotMetadata     `json:"snapshot_metadata"`
	Message          string                      `json:"message"`
	Window           policy.SnapshotPolicyWindow `json:"snapshot_window"`
}

type SnapshotCreationSuccess struct {
	Service              string                      `json:"service"`
	VMName               string                      `json:"virtual_machine_name,omitempty"`
	VMID                 string                      `json:"virtual_machine_id,omitempty"`
	ProjectID            string                      `json:"project_id"`
	VolumeID             string                      `json:"volume_id"`
	SnapshotName         string                      `json:"snapshot_name"`
	SnapshotID           string                      `json:"snapshot_id"`
	SnapshotMetadata     policy.SnapshotMetadata     `json:"snapshot_metadata"`
	SnapshotCreationTime time.Time                   `json:"snapshot_creation_time"`
	Window               policy.SnapshotPolicyWindow `json:"snapshot_window"`
}

type SnapshotExpiryFailure struct {
	Service          string                  `json:"service"`
	SnapshotName     string                  `json:"snapshot_name"`
	SnapshotID       string                  `json:"snapshot_id"`
	ProjectID        string                  `json:"project_id"`
	VolumeID         string                  `json:"volume_id"`
	SnapshotMetadata policy.SnapshotMetadata `json:"snapshot_metadata"`
	Message          string                  `json:"message"`
}

type SnapshotExpirySuccess struct {
	Service          string                  `json:"service"`
	SnapshotName     string                  `json:"snapshot_name"`
	SnapshotID       string                  `json:"snapshot_id"`
	ProjectID        string                  `json:"project_id"`
	VolumeID         string                  `json:"volume_id"`
	SnapshotMetadata policy.SnapshotMetadata `json:"snapshot_metadata"`
}
