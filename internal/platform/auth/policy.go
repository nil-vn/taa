package auth

import (
	"slices"

	"recruitment-automation/internal/platform/apperror"
)

// Deny returns the default outcome for an action without an explicit allow rule.
func Deny() error {
	return apperror.New(apperror.CodeForbidden)
}

// RequireTenant prevents resource existence disclosure across tenant boundaries.
func RequireTenant(actor ActorContext, resourceTenantID string) error {
	if !actor.Valid() {
		return apperror.New(apperror.CodeAuthenticationRequired)
	}
	if resourceTenantID == "" || actor.TenantID() != resourceTenantID {
		return apperror.New(apperror.CodeResourceNotFound)
	}
	return nil
}

// RequireActorType allows only an explicitly listed actor type.
func RequireActorType(actor ActorContext, allowed ...ActorType) error {
	if !actor.Valid() {
		return apperror.New(apperror.CodeAuthenticationRequired)
	}
	if !slices.Contains(allowed, actor.Type()) {
		return Deny()
	}
	return nil
}

// RequireRole allows only an explicitly listed active staff membership role.
func RequireRole(actor ActorContext, allowed ...Role) error {
	if !actor.Valid() {
		return apperror.New(apperror.CodeAuthenticationRequired)
	}
	if actor.Type() != ActorTypeStaff || !slices.Contains(allowed, actor.Role()) {
		return Deny()
	}
	return nil
}

// RequireAssignment verifies assignment scope without disclosing the resource.
func RequireAssignment(
	actor ActorContext,
	targetType AssignmentTargetType,
	targetID string,
) error {
	if !actor.Valid() {
		return apperror.New(apperror.CodeAuthenticationRequired)
	}
	if actor.Type() != ActorTypeStaff || findAssignment(actor, targetType, targetID) == nil {
		return apperror.New(apperror.CodeResourceNotFound)
	}
	return nil
}

// RequireCapability permits an action only when its assignment grants the capability.
func RequireCapability(
	actor ActorContext,
	targetType AssignmentTargetType,
	targetID string,
	capability Capability,
) error {
	if err := RequireAssignment(actor, targetType, targetID); err != nil {
		return err
	}
	assignment := findAssignment(actor, targetType, targetID)
	if assignment == nil || !assignment.HasCapability(capability) {
		return Deny()
	}
	return nil
}

func findAssignment(
	actor ActorContext,
	targetType AssignmentTargetType,
	targetID string,
) *Assignment {
	for _, assignment := range actor.assignments {
		if assignment.TargetType() == targetType && assignment.TargetID() == targetID {
			matched := assignment
			return &matched
		}
	}
	return nil
}
