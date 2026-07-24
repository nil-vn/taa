package unit_test

import (
	"regexp"
	"testing"
	"time"

	platformclock "recruitment-automation/internal/platform/clock"
	"recruitment-automation/internal/platform/idgen"
	"recruitment-automation/internal/platform/persistence"
	"recruitment-automation/tests/helpers/fakeclock"
	"recruitment-automation/tests/helpers/fakeid"
)

var uuidV4Pattern = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`,
)

// NFR-PRIMITIVES-001
func TestUUIDGeneratorReturnsUniqueCanonicalPublicIDs(t *testing.T) {
	var generator idgen.IDGenerator = idgen.NewUUIDGenerator()
	identifiers := make(map[string]struct{}, 256)

	for range 256 {
		identifier, err := generator.NewID()
		if err != nil {
			t.Fatalf("generate public ID: %v", err)
		}
		if !uuidV4Pattern.MatchString(identifier) {
			t.Fatalf("public ID %q is not a canonical UUIDv4", identifier)
		}
		if _, exists := identifiers[identifier]; exists {
			t.Fatalf("duplicate public ID %q", identifier)
		}
		identifiers[identifier] = struct{}{}
	}

	var injected idgen.IDGenerator = fakeid.New("018f3f26-7dc8-7b9a-a7e0-1f07c695e901")
	identifier, err := injected.NewID()
	if err != nil {
		t.Fatalf("generate injected public ID: %v", err)
	}
	if identifier != "018f3f26-7dc8-7b9a-a7e0-1f07c695e901" {
		t.Fatalf("injected public ID = %q", identifier)
	}
}

// NFR-PRIMITIVES-002
func TestClockImplementationsReturnUTCAndSupportInjection(t *testing.T) {
	systemClock := platformclock.NewSystemClock()
	if got := systemClock.Now(); got.Location() != time.UTC {
		t.Fatalf("system clock location = %v, want UTC", got.Location())
	}

	start := time.Date(2026, time.July, 24, 9, 30, 0, 0, time.FixedZone("test", 9*60*60))
	var injected platformclock.Clock = fakeclock.New(start)
	if got, want := injected.Now(), start.UTC(); !got.Equal(want) || got.Location() != time.UTC {
		t.Fatalf("injected clock Now() = %v, want UTC %v", got, want)
	}
}

// NFR-CONCURRENCY-001
func TestPersistenceMetadataUsesUTCAndIncrementsVersionPerMutation(t *testing.T) {
	start := time.Date(2026, time.July, 24, 9, 30, 0, 0, time.FixedZone("test", 9*60*60))
	clock := fakeclock.New(start)

	metadata := persistence.NewMetadata(clock)
	if metadata.Version != persistence.InitialVersion {
		t.Fatalf("initial version = %d, want %d", metadata.Version, persistence.InitialVersion)
	}
	if !metadata.CreatedAt.Equal(start.UTC()) || !metadata.UpdatedAt.Equal(start.UTC()) {
		t.Fatalf("initial timestamps = %+v, want %v", metadata, start.UTC())
	}
	if metadata.CreatedAt.Location() != time.UTC || metadata.UpdatedAt.Location() != time.UTC {
		t.Fatalf("initial timestamps are not normalized to UTC: %+v", metadata)
	}
	if metadata.DeletedAt != nil {
		t.Fatalf("initial deleted_at = %v, want nil", metadata.DeletedAt)
	}

	clock.Advance(15 * time.Minute)
	updated := metadata.Updated(clock)
	if updated.Version != 2 || !updated.CreatedAt.Equal(metadata.CreatedAt) {
		t.Fatalf("updated metadata = %+v, want version 2 with stable created_at", updated)
	}
	if want := start.Add(15 * time.Minute).UTC(); !updated.UpdatedAt.Equal(want) {
		t.Fatalf("updated_at = %v, want %v", updated.UpdatedAt, want)
	}

	clock.Advance(5 * time.Minute)
	deleted := updated.SoftDeleted(clock)
	wantDeletedAt := start.Add(20 * time.Minute).UTC()
	if deleted.Version != 3 || deleted.DeletedAt == nil {
		t.Fatalf("deleted metadata = %+v, want version 3 with deleted_at", deleted)
	}
	if !deleted.DeletedAt.Equal(wantDeletedAt) || !deleted.UpdatedAt.Equal(wantDeletedAt) {
		t.Fatalf(
			"deleted timestamps = updated:%v deleted:%v, want %v",
			deleted.UpdatedAt,
			deleted.DeletedAt,
			wantDeletedAt,
		)
	}
}
