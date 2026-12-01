package inventory

import "sort"

// Link method-less references to collected methods for the same exact path.
// The link is descriptive and never promotes a reference to observed traffic.
func linkMethodReferences(entries []Endpoint) {
	type key struct {
		origin string
		path   string
	}
	methods := map[key]map[string]bool{}
	references := map[key]bool{}

	for _, endpoint := range entries {
		if endpoint.Origin == "" {
			continue
		}
		k := key{endpoint.Origin, endpoint.Path}
		if endpoint.Method == "UNKNOWN" {
			references[k] = true
			continue
		}
		if methods[k] == nil {
			methods[k] = map[string]bool{}
		}
		methods[k][endpoint.Method] = true
	}

	for i := range entries {
		e := &entries[i]
		e.RelatedMethods = nil
		e.MethodlessReference = false
		if e.Origin == "" {
			continue
		}
		k := key{e.Origin, e.Path}
		if e.Method == "UNKNOWN" {
			for method := range methods[k] {
				e.RelatedMethods = append(e.RelatedMethods, method)
			}
			sort.Strings(e.RelatedMethods)
		} else {
			e.MethodlessReference = references[k]
		}
	}
}
