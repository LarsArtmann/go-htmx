package htmxtest

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"slices"
	"strings"
)

// TriggerNames returns the event names carried by an HX-Trigger style header
// value: a comma separated list of names, or a JSON object whose keys are
// the names. Anything else comes back as the single element.
func TriggerNames(headerValue string) []string {
	value := strings.TrimSpace(headerValue)
	if value == "" {
		return nil
	}

	if value[0] == '{' {
		var object map[string]jsontext.Value
		if err := json.Unmarshal([]byte(value), &object); err != nil {
			return []string{value}
		}

		return slices.Sorted(maps.Keys(object))
	}

	parts := strings.Split(value, ",")

	names := make([]string, 0, len(parts))
	for _, part := range parts {
		if name := strings.TrimSpace(part); name != "" {
			names = append(names, name)
		}
	}

	return names
}

// HasTrigger reports whether an HX-Trigger style header value names event.
func HasTrigger(headerValue, event string) bool {
	return slices.Contains(TriggerNames(headerValue), event)
}

// TriggerDetail decodes the detail of one event in an HX-Trigger style header
// value into target. It returns false when the event is absent or carries no
// detail.
func TriggerDetail(headerValue, event string, target any) bool {
	value := strings.TrimSpace(headerValue)
	if value == "" || value[0] != '{' {
		return false
	}

	var object map[string]jsontext.Value
	if err := json.Unmarshal([]byte(value), &object); err != nil {
		return false
	}

	raw, ok := object[event]
	if !ok {
		return false
	}

	return json.Unmarshal(raw, target) == nil
}

// HasOOB reports whether the body contains an out-of-band envelope for the
// element id.
func HasOOB(body, id string) bool {
	return strings.Contains(body, `id="`+id+`" hx-swap-oob="`) ||
		strings.Contains(body, `hx-swap-oob="true" id="`+id+`"`)
}

// HasScript reports whether the body contains a script tag.
func HasScript(body string) bool {
	return strings.Contains(strings.ToLower(body), "<script")
}
