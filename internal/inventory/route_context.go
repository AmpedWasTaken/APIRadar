package inventory

import (
	"regexp"
	"strings"
)

// RouteSegment describes one existing path segment. Identifier values and
// unrecognized text are not duplicated in the derived metadata.
type RouteSegment struct {
	Role           string `json:"role"`
	Label          string `json:"label,omitempty"`
	IdentifierKind string `json:"identifier_kind,omitempty"`
	Resource       string `json:"resource,omitempty"`
}

var camelBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

func normalizeResource(raw string) string {
	return strings.ToLower(strings.ReplaceAll(camelBoundary.ReplaceAllString(raw, "${1}-${2}"), "_", "-"))
}

func identifierKind(raw string) string {
	if namedSegment.MatchString(raw) {
		return "placeholder"
	}
	if strings.Contains(raw, "-") {
		return "uuid"
	}
	return "numeric"
}

func routeStructure(shape []string, depth int) string {
	if len(shape) == 0 || depth == 0 {
		return ""
	}
	for _, role := range shape {
		if role == "other" {
			return "partial"
		}
	}
	prefix := ""
	if depth > 1 {
		prefix = "nested-"
	}
	switch shape[len(shape)-1] {
	case "resource":
		return prefix + "collection"
	case "identifier":
		return prefix + "member"
	case "action":
		return prefix + "action"
	default:
		return "partial"
	}
}
