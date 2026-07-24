package auth

import (
	"errors"
	"fmt"
	"slices"
)

// ActorType identifies the trust model used to authenticate an actor.
type ActorType string

const (
	ActorTypeStaff     ActorType = "staff"
	ActorTypeCandidate ActorType = "candidate"
	ActorTypeSystem    ActorType = "system"
)

// Role is the canonical staff membership role within a tenant.
type Role string

const (
	RoleOwner         Role = "owner"
	RoleAdmin         Role = "admin"
	RoleRecruiter     Role = "recruiter"
	RoleHiringManager Role = "hiring_manager"
	RoleInterviewer   Role = "interviewer"
)

// AssignmentTargetType is a canonical resource to which staff may be assigned.
type AssignmentTargetType string

const (
	AssignmentTargetClient    AssignmentTargetType = "client"
	AssignmentTargetJob       AssignmentTargetType = "job"
	AssignmentTargetInterview AssignmentTargetType = "interview"
)

// Capability is an action-specific permission attached to an assignment.
type Capability string

const (
	CapabilityCanDecide Capability = "can_decide"
)

// Assignment scopes a staff membership to a client, job or interview.
type Assignment struct {
	targetType   AssignmentTargetType
	targetID     string
	capabilities []Capability
}

// NewAssignment creates a validated assignment and removes duplicate capabilities.
func NewAssignment(
	targetType AssignmentTargetType,
	targetID string,
	capabilities ...Capability,
) (Assignment, error) {
	if !validAssignmentTargetType(targetType) {
		return Assignment{}, fmt.Errorf("invalid assignment target type %q", targetType)
	}
	if targetID == "" {
		return Assignment{}, errors.New("assignment target ID is required")
	}

	validatedCapabilities := make([]Capability, 0, len(capabilities))
	for _, capability := range capabilities {
		if capability == "" {
			return Assignment{}, errors.New("assignment capability is required")
		}
		if !slices.Contains(validatedCapabilities, capability) {
			validatedCapabilities = append(validatedCapabilities, capability)
		}
	}

	return Assignment{
		targetType:   targetType,
		targetID:     targetID,
		capabilities: validatedCapabilities,
	}, nil
}

func (assignment Assignment) TargetType() AssignmentTargetType {
	return assignment.targetType
}

func (assignment Assignment) TargetID() string {
	return assignment.targetID
}

func (assignment Assignment) Capabilities() []Capability {
	return append([]Capability(nil), assignment.capabilities...)
}

func (assignment Assignment) HasCapability(capability Capability) bool {
	return capability != "" && slices.Contains(assignment.capabilities, capability)
}

// ActorContext is the server-resolved identity and tenant scope for an action.
//
// Candidate is intentionally not represented as a membership role. Candidate
// token purpose/resource scope is resolved by the candidate domain in a later
// work package.
type ActorContext struct {
	actorType   ActorType
	actorID     string
	tenantID    string
	role        Role
	assignments []Assignment
}

// NewStaffContext creates an actor from an active staff membership.
func NewStaffContext(
	userID string,
	tenantID string,
	role Role,
	assignments []Assignment,
) (ActorContext, error) {
	if userID == "" {
		return ActorContext{}, errors.New("staff user ID is required")
	}
	if tenantID == "" {
		return ActorContext{}, errors.New("staff tenant ID is required")
	}
	if !validRole(role) {
		return ActorContext{}, fmt.Errorf("invalid staff role %q", role)
	}
	if err := validateAssignments(assignments); err != nil {
		return ActorContext{}, err
	}

	return ActorContext{
		actorType:   ActorTypeStaff,
		actorID:     userID,
		tenantID:    tenantID,
		role:        role,
		assignments: cloneAssignments(assignments),
	}, nil
}

// NewCandidateContext creates a candidate actor scoped to the token-resolved tenant.
func NewCandidateContext(candidateID string, tenantID string) (ActorContext, error) {
	return newNonStaffContext(ActorTypeCandidate, candidateID, tenantID)
}

// NewSystemContext creates a system actor scoped to a verified job tenant.
func NewSystemContext(systemID string, tenantID string) (ActorContext, error) {
	return newNonStaffContext(ActorTypeSystem, systemID, tenantID)
}

func (actor ActorContext) Type() ActorType {
	return actor.actorType
}

func (actor ActorContext) ActorID() string {
	return actor.actorID
}

func (actor ActorContext) TenantID() string {
	return actor.tenantID
}

// Role returns the staff membership role, or an empty value for non-staff actors.
func (actor ActorContext) Role() Role {
	return actor.role
}

// Assignments returns a copy of the staff assignment scope.
func (actor ActorContext) Assignments() []Assignment {
	return cloneAssignments(actor.assignments)
}

// Valid reports whether the context was created with the required actor and tenant scope.
func (actor ActorContext) Valid() bool {
	if !validActorType(actor.actorType) || actor.actorID == "" || actor.tenantID == "" {
		return false
	}
	if actor.actorType == ActorTypeStaff {
		return validRole(actor.role) && validateAssignments(actor.assignments) == nil
	}
	return actor.role == "" && len(actor.assignments) == 0
}

func newNonStaffContext(actorType ActorType, actorID string, tenantID string) (ActorContext, error) {
	if actorID == "" {
		return ActorContext{}, fmt.Errorf("%s actor ID is required", actorType)
	}
	if tenantID == "" {
		return ActorContext{}, fmt.Errorf("%s tenant ID is required", actorType)
	}
	return ActorContext{
		actorType: actorType,
		actorID:   actorID,
		tenantID:  tenantID,
	}, nil
}

func validateAssignments(assignments []Assignment) error {
	for _, assignment := range assignments {
		if !validAssignmentTargetType(assignment.targetType) || assignment.targetID == "" {
			return errors.New("staff assignment is invalid")
		}
		for _, capability := range assignment.capabilities {
			if capability == "" {
				return errors.New("staff assignment capability is invalid")
			}
		}
	}
	return nil
}

func cloneAssignments(assignments []Assignment) []Assignment {
	cloned := make([]Assignment, len(assignments))
	for index, assignment := range assignments {
		cloned[index] = Assignment{
			targetType:   assignment.targetType,
			targetID:     assignment.targetID,
			capabilities: assignment.Capabilities(),
		}
	}
	return cloned
}

func validActorType(actorType ActorType) bool {
	return actorType == ActorTypeStaff ||
		actorType == ActorTypeCandidate ||
		actorType == ActorTypeSystem
}

func validRole(role Role) bool {
	return role == RoleOwner ||
		role == RoleAdmin ||
		role == RoleRecruiter ||
		role == RoleHiringManager ||
		role == RoleInterviewer
}

func validAssignmentTargetType(targetType AssignmentTargetType) bool {
	return targetType == AssignmentTargetClient ||
		targetType == AssignmentTargetJob ||
		targetType == AssignmentTargetInterview
}
