// Package persistence owns shared persistence value conventions.
package persistence

import (
	"time"

	platformclock "recruitment-automation/internal/platform/clock"
)

const InitialVersion int64 = 1

// Metadata contains the persistence fields shared by mutable domain records.
type Metadata struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
	Version   int64
}

// NewMetadata initializes timestamps and optimistic version for a new record.
func NewMetadata(clock platformclock.Clock) Metadata {
	now := clock.Now().UTC()
	return Metadata{
		CreatedAt: now,
		UpdatedAt: now,
		Version:   InitialVersion,
	}
}

// Updated returns metadata for a successful versioned mutation.
func (metadata Metadata) Updated(clock platformclock.Clock) Metadata {
	metadata.UpdatedAt = clock.Now().UTC()
	metadata.Version++
	return metadata
}

// SoftDeleted returns metadata for a successful soft-delete mutation.
func (metadata Metadata) SoftDeleted(clock platformclock.Clock) Metadata {
	now := clock.Now().UTC()
	metadata.UpdatedAt = now
	metadata.DeletedAt = &now
	metadata.Version++
	return metadata
}
