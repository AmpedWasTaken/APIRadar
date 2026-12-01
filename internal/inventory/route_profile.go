package inventory

import (
	"regexp"
	"strings"
)

type RouteProfile struct {
	Categories []string `json:"categories,omitempty"`
	Versions   []string `json:"versions,omitempty"`
	Resources  []string `json:"resources,omitempty"`
	Actions    []string `json:"actions,omitempty"`
	Shape      []string `json:"shape,omitempty"`
	Family     string   `json:"family,omitempty"`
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
		switch {
		case segment == "api" || segment == "graphql":
			profile.Categories = appendUnique(profile.Categories, segment)
			profile.Shape = append(profile.Shape, "protocol")
		case versionSegment(segment):
			profile.Versions = appendUnique(profile.Versions, segment)
			profile.Categories = appendUnique(profile.Categories, "versioned")
			profile.Shape = append(profile.Shape, "version")
		case identifierSegment.MatchString(raw) || namedSegment.MatchString(raw):
			profile.Shape = append(profile.Shape, "identifier")
		default:
			if resource, ok := resourceSegments[segment]; ok {
				profile.Categories = appendUnique(profile.Categories, resource.category)
				profile.Resources = append(profile.Resources, resource.resource)
				profile.Shape = append(profile.Shape, "resource")
			} else if action, ok := actionSegments[segment]; ok {
				profile.Actions = appendUnique(profile.Actions, action)
				profile.Shape = append(profile.Shape, "action")
				if action == "search" {
					profile.Categories = appendUnique(profile.Categories, "search")
				}
			} else {
				profile.Shape = append(profile.Shape, "other")
			}
		}
	}
	profile.Categories = sortedCategories(profile.Categories)
	if len(profile.Resources) > 0 {
		profile.Family = strings.Join(profile.Resources, " > ")
	}
	return profile
}
