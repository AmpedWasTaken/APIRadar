package inventory

import (
	"sort"
	"strings"
)

// These labels describe existing paths. They do not generate request targets.
var segmentCategories = map[string]string{
	"api":        "api",
	"graphql":    "graphql",
	"products":   "catalog",
	"categories": "catalog",
	"items":      "catalog",
	"orders":     "commerce",
	"cart":       "commerce",
	"customers":  "commerce",
	"users":      "accounts",
	"profiles":   "accounts",
	"profile":    "accounts",
	"search":     "search",
	"documents":  "content",
	"articles":   "content",
	"posts":      "content",
	"comments":   "content",
	"images":     "media",
	"media":      "media",
	"files":      "media",
}

func CategorizePath(path string) []string {
	var categories []string
	for _, segment := range strings.Split(strings.ToLower(path), "/") {
		if category, ok := segmentCategories[segment]; ok {
			categories = appendUnique(categories, category)
		}
		if versionSegment(segment) {
			categories = appendUnique(categories, "versioned")
		}
	}
	sort.Strings(categories)
	return categories
}

func versionSegment(segment string) bool {
	if len(segment) < 2 || segment[0] != 'v' {
		return false
	}
	for _, c := range segment[1:] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
