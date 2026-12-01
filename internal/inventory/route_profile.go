package inventory

import (
	"regexp"
	"strings"
)

type RouteProfile struct {
	Segments        []RouteSegment `json:"segments,omitempty"`
	ResourceDepth   int            `json:"resource_depth"`
	IdentifierCount int            `json:"identifier_count"`
	Structure       string         `json:"structure,omitempty"`
	Categories      []string       `json:"categories,omitempty"`
	Versions        []string       `json:"versions,omitempty"`
	Resources       []string       `json:"resources,omitempty"`
	Actions         []string       `json:"actions,omitempty"`
	Shape           []string       `json:"shape,omitempty"`
	Family          string         `json:"family,omitempty"`
	Operation       string         `json:"operation,omitempty"`
}

var identifierSegment = regexp.MustCompile(`^(?:[0-9]+|[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})$`)
var namedSegment = regexp.MustCompile(`^(?:\{[a-zA-Z_][a-zA-Z0-9_]*\}|:[a-zA-Z_][a-zA-Z0-9_]*)$`)

// DescribePath composes labels from actual path segments. Its family and shape
// are analytical metadata, not URLs or inferred requests.
func DescribePath(path string) RouteProfile {
	var profile RouteProfile
	for _, raw := range strings.Split(strings.Trim(path, "/"), "/") {
		if raw == "" {
			continue
		}
		segment := strings.ToLower(raw)
		part := RouteSegment{Role: "other"}
		switch {
		case segment == "api" || segment == "graphql":
			profile.Categories = appendUnique(profile.Categories, segment)
			profile.Shape = append(profile.Shape, "protocol")
			part.Role, part.Label = "protocol", segment
		case versionSegment(segment):
			profile.Versions = appendUnique(profile.Versions, segment)
			profile.Categories = appendUnique(profile.Categories, "versioned")
			profile.Shape = append(profile.Shape, "version")
			part.Role, part.Label = "version", segment
		case identifierSegment.MatchString(raw) || namedSegment.MatchString(raw):
			profile.Shape = append(profile.Shape, "identifier")
			profile.IdentifierCount++
			part.Role = "identifier"
			part.IdentifierKind = identifierKind(raw)
			if len(profile.Resources) > 0 && len(profile.Shape) > 1 && profile.Shape[len(profile.Shape)-2] == "resource" {
				part.Resource = profile.Resources[len(profile.Resources)-1]
			}
		default:
			if resource, ok := lookupResource(normalizeResource(raw)); ok {
				profile.Categories = appendUnique(profile.Categories, resource.category)
				profile.Resources = append(profile.Resources, resource.resource)
				profile.Shape = append(profile.Shape, "resource")
				part.Role, part.Label = "resource", resource.resource
				profile.ResourceDepth++
			} else if action, ok := actionSegments[segment]; ok {
				profile.Actions = appendUnique(profile.Actions, action)
				profile.Shape = append(profile.Shape, "action")
				part.Role, part.Label = "action", action
				if action == "search" {
					profile.Categories = appendUnique(profile.Categories, "search")
				}
			} else {
				profile.Shape = append(profile.Shape, "other")
			}
		}
		profile.Segments = append(profile.Segments, part)
	}
	profile.Structure = routeStructure(profile.Shape, profile.ResourceDepth)
	profile.Categories = sortedCategories(profile.Categories)
	if len(profile.Resources) > 0 {
		profile.Family = strings.Join(profile.Resources, " > ")
	}
	return profile
}

// DescribeEndpoint adds a conventional HTTP operation label to a path profile.
// This label is descriptive, not a claim about actual handler behavior.
func DescribeEndpoint(method, path string) RouteProfile {
	profile := DescribePath(path)
	switch strings.ToUpper(method) {
	case "GET":
		profile.Operation = "read"
	case "HEAD":
		profile.Operation = "metadata"
	case "POST":
		profile.Operation = "submit"
	case "PUT":
		profile.Operation = "replace"
	case "PATCH":
		profile.Operation = "modify"
	case "DELETE":
		profile.Operation = "delete"
	case "OPTIONS":
		profile.Operation = "options"
	}
	return profile
}
