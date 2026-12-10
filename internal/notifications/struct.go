package notifications

import (
	"fmt"
	"time"

	"github.com/aravindh-murugesan/openstack-snapsentry-go/internal/policy"
)

// EventType identifies what happened. The outcome is carried separately by Status.
type EventType string

const (
	EventSnapshotCreation EventType = "snapshot.creation"
	EventSnapshotExpiry   EventType = "snapshot.expiry"
)

// SnapshotCreationEvent is the payload sent when a snapshot creation succeeds or fails.
type SnapshotCreationEvent struct {
	Service   string    `json:"service"`
	EventType EventType `json:"event_type"`
	Status    Status    `json:"status"`
	Message   string    `json:"message"`
	Error     string    `json:"error,omitempty"`
	// CleanupStatus is only set when a failed creation left a snapshot behind.
	// StatusFailure means the orphaned snapshot needs manual intervention.
	CleanupStatus Status `json:"cleanup_status,omitempty"`
	ProjectID     string `json:"project_id"`
	VMName        string `json:"virtual_machine_name,omitempty"`
	VMID          string `json:"virtual_machine_id,omitempty"`
	VolumeID      string `json:"volume_id"`
	SnapshotName  string `json:"snapshot_name"`
	// SnapshotID is empty when OpenStack never created the snapshot.
	SnapshotID       string                  `json:"snapshot_id"`
	SnapshotMetadata policy.SnapshotMetadata `json:"snapshot_metadata"`
	// SnapshotCreationTime is a pointer so that it is omitted on failures.
	SnapshotCreationTime *time.Time                  `json:"snapshot_creation_time,omitempty"`
	Window               policy.SnapshotPolicyWindow `json:"snapshot_window"`
}

// SnapshotExpiryEvent is the payload sent when deleting an expired snapshot succeeds or fails.
type SnapshotExpiryEvent struct {
	Service          string                  `json:"service"`
	EventType        EventType               `json:"event_type"`
	Status           Status                  `json:"status"`
	Message          string                  `json:"message"`
	Error            string                  `json:"error,omitempty"`
	ProjectID        string                  `json:"project_id"`
	VolumeID         string                  `json:"volume_id"`
	SnapshotName     string                  `json:"snapshot_name"`
	SnapshotID       string                  `json:"snapshot_id"`
	SnapshotMetadata policy.SnapshotMetadata `json:"snapshot_metadata"`
}

// BuildMessage returns the human-readable summary of an event. It is used as both the
// payload message and the webhook subject. resourceID is the volume ID for creation
// events and the snapshot ID for expiry events.
func BuildMessage(eventType EventType, status Status, resourceID string) string {
	outcome := "succeeded"
	if status == StatusFailure {
		outcome = "failed"
	}

	switch eventType {
	case EventSnapshotCreation:
		return fmt.Sprintf("Snapshot creation %s for volume %s", outcome, resourceID)
	case EventSnapshotExpiry:
		return fmt.Sprintf("Snapshot expiry %s for snapshot %s", outcome, resourceID)
	default:
		return fmt.Sprintf("%s %s for %s", eventType, outcome, resourceID)
	}
}
