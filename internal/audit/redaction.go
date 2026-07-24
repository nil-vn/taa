package audit

import (
	"encoding/json"
	"fmt"
	"strings"
)

const RedactedValue = "[REDACTED]"

var sensitiveCompoundFields = map[string]struct{}{
	"ai_context":         {},
	"assessment_answer":  {},
	"assessment_answers": {},
	"file_binary":        {},
	"raw_search_query":   {},
	"search_query":       {},
}

var sensitiveFieldParts = map[string]struct{}{
	"answer":        {},
	"answers":       {},
	"authorization": {},
	"bearer":        {},
	"binary":        {},
	"cookie":        {},
	"csrf":          {},
	"cv":            {},
	"email":         {},
	"password":      {},
	"resume":        {},
	"secret":        {},
	"token":         {},
}

func redactChanges(changes map[string]any) ([]byte, error) {
	if changes == nil {
		return []byte("{}"), nil
	}

	encoded, err := json.Marshal(changes)
	if err != nil {
		return nil, fmt.Errorf("encode audit changes: %w", err)
	}

	var document map[string]any
	if err := json.Unmarshal(encoded, &document); err != nil {
		return nil, fmt.Errorf("normalize audit changes: %w", err)
	}
	redactObject(document)

	redacted, err := json.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("encode redacted audit changes: %w", err)
	}
	return redacted, nil
}

func redactObject(object map[string]any) {
	for field, value := range object {
		if isSensitiveField(field) {
			object[field] = RedactedValue
			continue
		}
		object[field] = redactValue(value)
	}
}

func redactValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		redactObject(typed)
		return typed
	case []any:
		for index, item := range typed {
			typed[index] = redactValue(item)
		}
		return typed
	default:
		return value
	}
}

func isSensitiveField(field string) bool {
	normalized := strings.ToLower(strings.TrimSpace(field))
	normalized = strings.NewReplacer("-", "_", ".", "_", " ", "_").Replace(normalized)
	if _, sensitive := sensitiveCompoundFields[normalized]; sensitive {
		return true
	}
	for _, part := range strings.Split(normalized, "_") {
		if _, sensitive := sensitiveFieldParts[part]; sensitive {
			return true
		}
	}
	return false
}
