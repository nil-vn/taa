package audit

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

const (
	maximumAuditChangesBytes = 4 * 1024
	maximumAuditChangeFields = 32
	changedFieldsKey         = "changed_fields"
)

// Changes is validated audit metadata. Its representation cannot be mutated
// or constructed outside this package.
type Changes struct {
	encoded []byte
}

// ParseChanges validates an untrusted document against the exact audit-change
// allowlist and returns an immutable representation.
func ParseChanges(document map[string]any) (Changes, error) {
	if len(document) == 0 {
		return Changes{}, nil
	}
	if len(document) > maximumAuditChangeFields {
		return Changes{}, errors.New("audit changes contain too many fields")
	}

	normalized, err := normalizeChanges(document)
	if err != nil {
		return Changes{}, err
	}
	if err := validateChanges(normalized); err != nil {
		return Changes{}, err
	}

	encoded, err := json.Marshal(normalized)
	if err != nil {
		return Changes{}, errors.New("encode validated audit changes")
	}
	if len(encoded) > maximumAuditChangesBytes {
		return Changes{}, fmt.Errorf(
			"audit changes exceed %d bytes",
			maximumAuditChangesBytes,
		)
	}
	return Changes{encoded: append([]byte(nil), encoded...)}, nil
}

func encodeChanges(changes Changes) []byte {
	if len(changes.encoded) == 0 {
		return []byte("{}")
	}
	return append([]byte(nil), changes.encoded...)
}

func normalizeChanges(document map[string]any) (map[string]any, error) {
	encoded, err := json.Marshal(document)
	if err != nil {
		return nil, errors.New("audit changes must be JSON-compatible")
	}
	if len(encoded) > maximumAuditChangesBytes {
		return nil, fmt.Errorf(
			"audit changes exceed %d bytes",
			maximumAuditChangesBytes,
		)
	}

	var normalized map[string]any
	if err := json.Unmarshal(encoded, &normalized); err != nil {
		return nil, errors.New("normalize audit changes")
	}
	return normalized, nil
}

func validateChanges(document map[string]any) error {
	for field, value := range document {
		if field == changedFieldsKey {
			if err := validateChangedFields(value); err != nil {
				return err
			}
			continue
		}
		allowedValues, ok := allowedStateTransitions[field]
		if !ok {
			return errors.New("audit changes contain a field outside the allowlist")
		}
		if err := validateStateTransition(value, allowedValues); err != nil {
			return err
		}
	}
	return nil
}

func validateStateTransition(value any, allowedValues map[string]struct{}) error {
	transition, ok := value.(map[string]any)
	if !ok || len(transition) != 2 {
		return errors.New("audit state transition must contain exactly before and after")
	}
	before, beforeOK := transition["before"].(string)
	after, afterOK := transition["after"].(string)
	if !beforeOK || !afterOK {
		return errors.New("audit state transition values must be canonical strings")
	}
	if _, ok := allowedValues[before]; !ok {
		return errors.New("audit state transition contains a value outside the allowlist")
	}
	if _, ok := allowedValues[after]; !ok {
		return errors.New("audit state transition contains a value outside the allowlist")
	}
	return nil
}

func validateChangedFields(value any) error {
	fields, ok := value.([]any)
	if !ok || len(fields) == 0 || len(fields) > maximumAuditChangeFields {
		return errors.New("audit changed_fields must be a bounded non-empty list")
	}
	seen := make([]string, 0, len(fields))
	for _, value := range fields {
		field, ok := value.(string)
		if !ok {
			return errors.New("audit changed_fields entries must be canonical strings")
		}
		if _, ok := allowedChangedFields[field]; !ok {
			return errors.New("audit changed_fields contains a field outside the allowlist")
		}
		if slices.Contains(seen, field) {
			return errors.New("audit changed_fields contains a duplicate field")
		}
		seen = append(seen, field)
	}
	return nil
}

func values(items ...string) map[string]struct{} {
	result := make(map[string]struct{}, len(items))
	for _, item := range items {
		result[item] = struct{}{}
	}
	return result
}

var allowedStateTransitions = map[string]map[string]struct{}{
	"application_status":           values("active", "hired", "rejected", "withdrawn"),
	"assessment_invitation_status": values("scheduled", "open", "completed", "expired", "revoked"),
	"assessment_version_status":    values("draft", "published", "archived"),
	"attempt_status":               values("in_progress", "submitted", "timed_out"),
	"client_status":                values("active", "inactive", "archived"),
	"current_stage_key":            values("applied", "screening", "assessment", "interview", "offer", "hired"),
	"file_status":                  values("quarantined", "scanning", "clean", "rejected", "deleted"),
	"human_review_status": values(
		"pending",
		"accepted",
		"edited",
		"rejected",
	),
	"interview_status":  values("scheduled", "completed", "cancelled", "no_show"),
	"invitation_status": values("pending", "accepted", "revoked", "expired"),
	"jd_version_status": values("draft", "pending_approval", "approved", "superseded"),
	"job_status": values(
		"draft",
		"pending_approval",
		"published",
		"paused",
		"closed",
		"archived",
	),
	"membership_status": values("active", "inactive"),
	"notification_status": values(
		"queued",
		"sending",
		"sent",
		"failed",
		"dead_letter",
	),
	"processing_status": values("queued", "running", "completed", "failed", "cancelled"),
	"recommendation":    values("strong_yes", "yes", "no", "strong_no"),
	"review_status":     values("pending", "in_review", "completed"),
	"role": values(
		"owner",
		"admin",
		"recruiter",
		"hiring_manager",
		"interviewer",
	),
	"scorecard_status": values("draft", "submitted", "superseded"),
}

var allowedChangedFields = map[string]struct{}{
	"ai_context":                   {},
	"application_status":           {},
	"assessment_answers":           {},
	"assessment_invitation_status": {},
	"assessment_version_status":    {},
	"assignment":                   {},
	"attempt_status":               {},
	"candidate_email":              {},
	"candidate_phone":              {},
	"client_status":                {},
	"consent":                      {},
	"current_stage_key":            {},
	"cv":                           {},
	"file_binary":                  {},
	"file_status":                  {},
	"human_review_status":          {},
	"interview_status":             {},
	"invitation_status":            {},
	"jd_version_status":            {},
	"job_status":                   {},
	"magic_token":                  {},
	"membership_status":            {},
	"notification_status":          {},
	"owner_id":                     {},
	"processing_status":            {},
	"recommendation":               {},
	"resume":                       {},
	"review_status":                {},
	"role":                         {},
	"scorecard_status":             {},
	"search_query":                 {},
	"version":                      {},
}
