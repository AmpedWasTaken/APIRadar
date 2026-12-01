package inventory

import (
	"sort"
	"strings"
)

// LinkTemplates records candidates without merging observed and declared paths.
// A candidate is not proof of identity, authorization, or endpoint behavior.
func LinkTemplates(entries []Endpoint) []Endpoint {
	type group struct {
		origin, method string
		segments       int
	}
	index := map[group][]string{}
	for _, e := range entries {
		if e.Origin == "" || !(hasEvidence(e, "openapi") || hasEvidence(e, "go-source")) || !hasTemplate(e.Path) {
			continue
		}
		k := group{e.Origin, e.Method, len(strings.Split(e.Path, "/"))}
		index[k] = append(index[k], e.Path)
	}
	for i := range entries {
		e := &entries[i]
		e.TemplateCandidates = nil
		if e.Origin == "" || !(hasEvidence(*e, "har") || hasEvidence(*e, "http")) || hasTemplate(e.Path) {
			continue
		}
		k := group{e.Origin, e.Method, len(strings.Split(e.Path, "/"))}
		for _, candidate := range index[k] {
			if matches(candidate, e.Path) {
				e.TemplateCandidates = appendUnique(e.TemplateCandidates, candidate)
			}
		}
		sort.Strings(e.TemplateCandidates)
	}
	linkMethodReferences(entries)
	return entries
}

func hasEvidence(e Endpoint, source string) bool {
	for _, s := range e.Evidence {
		if s == source {
			return true
		}
	}
	return false
}

func variable(s string) bool {
	return len(s) > 2 && strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") && !strings.ContainsAny(s[1:len(s)-1], "{}")
}
func hasTemplate(path string) bool {
	for _, s := range strings.Split(path, "/") {
		if variable(s) {
			return true
		}
	}
	return false
}
func matches(template, path string) bool {
	a, b := strings.Split(template, "/"), strings.Split(path, "/")
	if len(a) != len(b) {
		return false
	}
	for i, s := range a {
		if variable(s) {
			if b[i] == "" {
				return false
			}
			continue
		}
		if s != b[i] {
			return false
		}
	}
	return true
}
