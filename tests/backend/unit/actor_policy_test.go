package unit_test

import (
	"context"
	"errors"
	"testing"

	"recruitment-automation/internal/platform/apperror"
	"recruitment-automation/internal/platform/auth"
)

// NFR-AUTHZ-001
func TestActorContextUsesCanonicalTypesRolesAndImmutableAssignmentScope(t *testing.T) {
	assignment, err := auth.NewAssignment(
		auth.AssignmentTargetJob,
		"job-001",
		auth.CapabilityCanDecide,
		auth.CapabilityCanDecide,
	)
	if err != nil {
		t.Fatalf("create assignment: %v", err)
	}
	assignments := []auth.Assignment{assignment}
	actor, err := auth.NewStaffContext("user-001", "tenant-001", auth.RoleHiringManager, assignments)
	if err != nil {
		t.Fatalf("create staff actor: %v", err)
	}

	assignments[0] = auth.Assignment{}
	copied := actor.Assignments()
	if !actor.Valid() ||
		actor.Type() != auth.ActorTypeStaff ||
		actor.ActorID() != "user-001" ||
		actor.TenantID() != "tenant-001" ||
		actor.Role() != auth.RoleHiringManager ||
		len(copied) != 1 ||
		copied[0].TargetType() != auth.AssignmentTargetJob ||
		copied[0].TargetID() != "job-001" ||
		!copied[0].HasCapability(auth.CapabilityCanDecide) {
		t.Fatalf("unexpected staff actor: type=%q role=%q assignments=%+v", actor.Type(), actor.Role(), copied)
	}
	if got := copied[0].Capabilities(); len(got) != 1 {
		t.Fatalf("deduplicated capabilities = %v", got)
	}

	candidate, err := auth.NewCandidateContext("candidate-001", "tenant-001")
	if err != nil {
		t.Fatalf("create candidate actor: %v", err)
	}
	system, err := auth.NewSystemContext("worker-001", "tenant-001")
	if err != nil {
		t.Fatalf("create system actor: %v", err)
	}
	if candidate.Type() != auth.ActorTypeCandidate || candidate.Role() != "" ||
		system.Type() != auth.ActorTypeSystem || system.Role() != "" {
		t.Fatalf("non-staff actors must not have membership roles")
	}

	if _, err := auth.NewStaffContext("user-001", "tenant-001", auth.Role("candidate"), nil); err == nil {
		t.Fatal("candidate must not be accepted as a membership role")
	}
	if _, err := auth.NewAssignment(auth.AssignmentTargetType("application"), "application-001"); err == nil {
		t.Fatal("non-canonical assignment target must be rejected")
	}
}

// SEC-AUTHZ-001
func TestSEC_AUTHZ_001_PolicyDeniesByDefaultAndOnlyAllowsExplicitActorTypesAndRoles(t *testing.T) {
	staff, err := auth.NewStaffContext("user-001", "tenant-001", auth.RoleRecruiter, nil)
	if err != nil {
		t.Fatalf("create staff actor: %v", err)
	}
	candidate, err := auth.NewCandidateContext("candidate-001", "tenant-001")
	if err != nil {
		t.Fatalf("create candidate actor: %v", err)
	}

	assertApplicationErrorCode(t, auth.Deny(), apperror.CodeForbidden)
	assertApplicationErrorCode(t, auth.RequireRole(staff), apperror.CodeForbidden)
	assertApplicationErrorCode(t, auth.RequireActorType(staff), apperror.CodeForbidden)
	assertApplicationErrorCode(
		t,
		auth.RequireRole(staff, auth.RoleOwner, auth.RoleAdmin),
		apperror.CodeForbidden,
	)
	assertApplicationErrorCode(
		t,
		auth.RequireRole(candidate, auth.RoleRecruiter),
		apperror.CodeForbidden,
	)

	if err := auth.RequireRole(staff, auth.RoleRecruiter); err != nil {
		t.Fatalf("explicit recruiter role should be allowed: %v", err)
	}
	if err := auth.RequireActorType(candidate, auth.ActorTypeCandidate); err != nil {
		t.Fatalf("explicit candidate actor type should be allowed: %v", err)
	}
}

// SEC-TENANT-001
func TestSEC_TENANT_001_PolicyHidesCrossTenantAndUnassignedResources(t *testing.T) {
	assignment, err := auth.NewAssignment(auth.AssignmentTargetJob, "job-allowed")
	if err != nil {
		t.Fatalf("create assignment: %v", err)
	}
	actor, err := auth.NewStaffContext(
		"user-001",
		"tenant-001",
		auth.RoleRecruiter,
		[]auth.Assignment{assignment},
	)
	if err != nil {
		t.Fatalf("create staff actor: %v", err)
	}

	if err := auth.RequireTenant(actor, "tenant-001"); err != nil {
		t.Fatalf("same tenant should be allowed: %v", err)
	}
	if err := auth.RequireAssignment(actor, auth.AssignmentTargetJob, "job-allowed"); err != nil {
		t.Fatalf("assigned job should be allowed: %v", err)
	}
	assertApplicationErrorCode(
		t,
		auth.RequireTenant(actor, "tenant-other"),
		apperror.CodeResourceNotFound,
	)
	assertApplicationErrorCode(
		t,
		auth.RequireAssignment(actor, auth.AssignmentTargetJob, "job-unassigned"),
		apperror.CodeResourceNotFound,
	)
}

// SEC-AUTHZ-002
func TestSEC_AUTHZ_002_PolicyRequiresAssignmentCapabilityForSensitiveAction(t *testing.T) {
	withoutDecision, err := auth.NewAssignment(auth.AssignmentTargetJob, "job-001")
	if err != nil {
		t.Fatalf("create assignment without capability: %v", err)
	}
	withDecision, err := auth.NewAssignment(
		auth.AssignmentTargetJob,
		"job-002",
		auth.CapabilityCanDecide,
	)
	if err != nil {
		t.Fatalf("create assignment with capability: %v", err)
	}
	actor, err := auth.NewStaffContext(
		"user-001",
		"tenant-001",
		auth.RoleHiringManager,
		[]auth.Assignment{withoutDecision, withDecision},
	)
	if err != nil {
		t.Fatalf("create staff actor: %v", err)
	}

	assertApplicationErrorCode(
		t,
		auth.RequireCapability(
			actor,
			auth.AssignmentTargetJob,
			"job-001",
			auth.CapabilityCanDecide,
		),
		apperror.CodeForbidden,
	)
	if err := auth.RequireCapability(
		actor,
		auth.AssignmentTargetJob,
		"job-002",
		auth.CapabilityCanDecide,
	); err != nil {
		t.Fatalf("granted capability should be allowed: %v", err)
	}
}

// NFR-AUTHZ-002
func TestActorContextRequiresValidatedResolvedActor(t *testing.T) {
	if _, err := auth.RequireActor(context.Background()); err == nil {
		t.Fatal("missing actor must be rejected")
	} else {
		assertApplicationErrorCode(t, err, apperror.CodeAuthenticationRequired)
	}

	actor, err := auth.NewSystemContext("worker-001", "tenant-001")
	if err != nil {
		t.Fatalf("create system actor: %v", err)
	}
	ctx, err := auth.WithActor(context.Background(), actor)
	if err != nil {
		t.Fatalf("attach actor: %v", err)
	}
	resolved, err := auth.RequireActor(ctx)
	if err != nil {
		t.Fatalf("require actor: %v", err)
	}
	if resolved.ActorID() != actor.ActorID() || resolved.TenantID() != actor.TenantID() {
		t.Fatalf("resolved actor = %+v, want %+v", resolved, actor)
	}

	if _, err := auth.WithActor(context.Background(), auth.ActorContext{}); err == nil {
		t.Fatal("invalid actor context must not be attached")
	} else {
		assertApplicationErrorCode(t, err, apperror.CodeAuthenticationRequired)
	}
}

func assertApplicationErrorCode(t *testing.T, err error, want apperror.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", want)
	}
	var applicationError *apperror.Error
	if !errors.As(err, &applicationError) {
		t.Fatalf("error type = %T, want *apperror.Error", err)
	}
	if applicationError.Code() != want {
		t.Fatalf("error code = %q, want %q", applicationError.Code(), want)
	}
}
