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
	ActorTypeAnonymous ActorType = "anonymous"
)

// ScopedResourceType identifies the resource bound into a non-staff actor scope.
type ScopedResourceType string

const (
	ScopedResourceTenant               ScopedResourceType = "tenant"
	ScopedResourceJob                  ScopedResourceType = "job"
	ScopedResourceCandidate            ScopedResourceType = "candidate"
	ScopedResourceApplication          ScopedResourceType = "application"
	ScopedResourceAssessmentInvitation ScopedResourceType = "assessment_invitation"
	ScopedResourceInterview            ScopedResourceType = "interview"
	ScopedResourceNotification         ScopedResourceType = "notification"
	ScopedResourceAIArtifact           ScopedResourceType = "ai_artifact"
	ScopedResourceFileAsset            ScopedResourceType = "file_asset"
)

// MagicLinkPurpose is the canonical purpose bound to a candidate magic token.
type MagicLinkPurpose string

const (
	MagicPurposeAssessmentAccess  MagicLinkPurpose = "assessment_access"
	MagicPurposeApplicationAccess MagicLinkPurpose = "application_access"
	MagicPurposeInterviewResponse MagicLinkPurpose = "interview_response"
)

// SystemOperation is the operation authorized by a verified worker job.
type SystemOperation string

const (
	SystemOperationEmailDelivery    SystemOperation = "email_delivery"
	SystemOperationAIProcessing     SystemOperation = "ai_processing"
	SystemOperationFileScan         SystemOperation = "file_scan"
	SystemOperationRetentionCleanup SystemOperation = "retention_cleanup"
)

// PublicAction is the action authorized for a resolved published job.
type PublicAction string

const (
	PublicActionViewJob               PublicAction = "view_public_job"
	PublicActionCreateApplication     PublicAction = "create_public_application"
	PublicActionUploadApplicationFile PublicAction = "upload_public_application_file"
)

type resourceScope struct {
	resourceType ScopedResourceType
	resourceID   string
}

// CandidateScope is the immutable purpose/resource binding resolved from a magic token.
type CandidateScope struct {
	resource resourceScope
	purpose  MagicLinkPurpose
}

// NewCandidateScope validates the canonical magic-purpose/resource binding.
func NewCandidateScope(
	purpose MagicLinkPurpose,
	resourceType ScopedResourceType,
	resourceID string,
) (CandidateScope, error) {
	if !validMagicPurpose(purpose) {
		return CandidateScope{}, fmt.Errorf("invalid candidate scope purpose %q", purpose)
	}
	resource, err := newResourceScope(resourceType, resourceID)
	if err != nil {
		return CandidateScope{}, err
	}
	return CandidateScope{resource: resource, purpose: purpose}, nil
}

func (scope CandidateScope) Purpose() MagicLinkPurpose {
	return scope.purpose
}

func (scope CandidateScope) ResourceType() ScopedResourceType {
	return scope.resource.resourceType
}

func (scope CandidateScope) ResourceID() string {
	return scope.resource.resourceID
}

func (scope CandidateScope) valid() bool {
	return scope.resource.valid() && validMagicPurpose(scope.purpose)
}

// SystemScope is the immutable operation/resource binding from a verified job.
type SystemScope struct {
	resource  resourceScope
	operation SystemOperation
}

// NewSystemScope validates a worker operation and its resource binding.
func NewSystemScope(
	operation SystemOperation,
	resourceType ScopedResourceType,
	resourceID string,
) (SystemScope, error) {
	if !validSystemOperation(operation) {
		return SystemScope{}, fmt.Errorf("invalid system operation %q", operation)
	}
	resource, err := newResourceScope(resourceType, resourceID)
	if err != nil {
		return SystemScope{}, err
	}
	return SystemScope{resource: resource, operation: operation}, nil
}

func (scope SystemScope) Operation() SystemOperation {
	return scope.operation
}

func (scope SystemScope) ResourceType() ScopedResourceType {
	return scope.resource.resourceType
}

func (scope SystemScope) ResourceID() string {
	return scope.resource.resourceID
}

func (scope SystemScope) valid() bool {
	return scope.resource.valid() && validSystemOperation(scope.operation)
}

// PublicScope is the immutable action/job binding for an anonymous public flow.
type PublicScope struct {
	resource resourceScope
	action   PublicAction
}

// NewPublicScope validates an anonymous action bound to a published job.
func NewPublicScope(action PublicAction, jobID string) (PublicScope, error) {
	if !validPublicAction(action) {
		return PublicScope{}, fmt.Errorf("invalid public action %q", action)
	}
	resource, err := newResourceScope(ScopedResourceJob, jobID)
	if err != nil {
		return PublicScope{}, err
	}
	return PublicScope{resource: resource, action: action}, nil
}

func (scope PublicScope) Action() PublicAction {
	return scope.action
}

func (scope PublicScope) ResourceType() ScopedResourceType {
	return scope.resource.resourceType
}

func (scope PublicScope) ResourceID() string {
	return scope.resource.resourceID
}

func (scope PublicScope) valid() bool {
	return scope.resource.valid() &&
		scope.resource.resourceType == ScopedResourceJob &&
		validPublicAction(scope.action)
}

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

// ActorContext is the immutable server-resolved identity and authorization scope.
type ActorContext struct {
	actorType      ActorType
	actorID        string
	tenantID       string
	role           Role
	assignments    []Assignment
	candidateScope CandidateScope
	systemScope    SystemScope
	publicScope    PublicScope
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

// NewCandidateContext creates a candidate actor from a verified magic-token scope.
func NewCandidateContext(
	candidateID string,
	tenantID string,
	scope CandidateScope,
) (ActorContext, error) {
	if !scope.valid() {
		return ActorContext{}, errors.New("candidate authorization scope is required")
	}
	return newNonStaffContext(ActorTypeCandidate, candidateID, tenantID, scope, SystemScope{})
}

// NewSystemContext creates a system actor scoped to a verified worker job.
func NewSystemContext(systemID string, tenantID string, scope SystemScope) (ActorContext, error) {
	if !scope.valid() {
		return ActorContext{}, errors.New("system authorization scope is required")
	}
	return newNonStaffContext(ActorTypeSystem, systemID, tenantID, CandidateScope{}, scope)
}

// NewAnonymousContext creates an anonymous actor scoped to one public job action.
func NewAnonymousContext(tenantID string, scope PublicScope) (ActorContext, error) {
	if tenantID == "" {
		return ActorContext{}, errors.New("anonymous tenant ID is required")
	}
	if !scope.valid() {
		return ActorContext{}, errors.New("public authorization scope is required")
	}
	return ActorContext{
		actorType:   ActorTypeAnonymous,
		tenantID:    tenantID,
		publicScope: scope,
	}, nil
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

func (actor ActorContext) CandidateScope() (CandidateScope, bool) {
	return actor.candidateScope, actor.actorType == ActorTypeCandidate && actor.candidateScope.valid()
}

func (actor ActorContext) SystemScope() (SystemScope, bool) {
	return actor.systemScope, actor.actorType == ActorTypeSystem && actor.systemScope.valid()
}

func (actor ActorContext) PublicScope() (PublicScope, bool) {
	return actor.publicScope, actor.actorType == ActorTypeAnonymous && actor.publicScope.valid()
}

// Valid reports whether the context was created with the required actor and tenant scope.
func (actor ActorContext) Valid() bool {
	if !validActorType(actor.actorType) || actor.tenantID == "" {
		return false
	}
	if actor.actorType == ActorTypeStaff {
		return actor.actorID != "" &&
			validRole(actor.role) &&
			validateAssignments(actor.assignments) == nil &&
			!actor.candidateScope.valid() &&
			!actor.systemScope.valid() &&
			!actor.publicScope.valid()
	}
	if actor.role != "" || len(actor.assignments) != 0 {
		return false
	}
	switch actor.actorType {
	case ActorTypeCandidate:
		return actor.actorID != "" &&
			actor.candidateScope.valid() &&
			!actor.systemScope.valid() &&
			!actor.publicScope.valid()
	case ActorTypeSystem:
		return actor.actorID != "" &&
			actor.systemScope.valid() &&
			!actor.candidateScope.valid() &&
			!actor.publicScope.valid()
	case ActorTypeAnonymous:
		return actor.actorID == "" &&
			actor.publicScope.valid() &&
			!actor.candidateScope.valid() &&
			!actor.systemScope.valid()
	default:
		return false
	}
}

func newNonStaffContext(
	actorType ActorType,
	actorID string,
	tenantID string,
	candidateScope CandidateScope,
	systemScope SystemScope,
) (ActorContext, error) {
	if actorID == "" {
		return ActorContext{}, fmt.Errorf("%s actor ID is required", actorType)
	}
	if tenantID == "" {
		return ActorContext{}, fmt.Errorf("%s tenant ID is required", actorType)
	}
	return ActorContext{
		actorType:      actorType,
		actorID:        actorID,
		tenantID:       tenantID,
		candidateScope: candidateScope,
		systemScope:    systemScope,
	}, nil
}

func newResourceScope(
	resourceType ScopedResourceType,
	resourceID string,
) (resourceScope, error) {
	if !validScopedResourceType(resourceType) {
		return resourceScope{}, fmt.Errorf("invalid scoped resource type %q", resourceType)
	}
	if resourceID == "" {
		return resourceScope{}, errors.New("scoped resource ID is required")
	}
	return resourceScope{resourceType: resourceType, resourceID: resourceID}, nil
}

func (scope resourceScope) valid() bool {
	return validScopedResourceType(scope.resourceType) && scope.resourceID != ""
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
		actorType == ActorTypeSystem ||
		actorType == ActorTypeAnonymous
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

func validScopedResourceType(resourceType ScopedResourceType) bool {
	switch resourceType {
	case ScopedResourceTenant,
		ScopedResourceJob,
		ScopedResourceCandidate,
		ScopedResourceApplication,
		ScopedResourceAssessmentInvitation,
		ScopedResourceInterview,
		ScopedResourceNotification,
		ScopedResourceAIArtifact,
		ScopedResourceFileAsset:
		return true
	default:
		return false
	}
}

func validMagicPurpose(purpose MagicLinkPurpose) bool {
	switch purpose {
	case MagicPurposeAssessmentAccess:
		return true
	case MagicPurposeApplicationAccess:
		return true
	case MagicPurposeInterviewResponse:
		return true
	default:
		return false
	}
}

func validSystemOperation(operation SystemOperation) bool {
	switch operation {
	case SystemOperationEmailDelivery,
		SystemOperationAIProcessing,
		SystemOperationFileScan,
		SystemOperationRetentionCleanup:
		return true
	default:
		return false
	}
}

func validPublicAction(action PublicAction) bool {
	switch action {
	case PublicActionViewJob,
		PublicActionCreateApplication,
		PublicActionUploadApplicationFile:
		return true
	default:
		return false
	}
}
