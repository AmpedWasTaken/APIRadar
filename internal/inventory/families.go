package inventory

import (
	"sort"
	"strings"
)

// FamilyReport groups existing records for analysis without merging endpoints.
type FamilyReport struct {
	Origin     string         `json:"origin,omitempty"`
	Family     string         `json:"family"`
	Entries    int            `json:"entries"`
	Methods    map[string]int `json:"methods"`
	Evidence   map[string]int `json:"evidence_classes"`
	Versions   []string       `json:"versions,omitempty"`
	Categories []string       `json:"categories,omitempty"`
	Actions    []string       `json:"actions,omitempty"`
	Parent     string         `json:"parent,omitempty"`
	Children   []string       `json:"children,omitempty"`
}

func Families(entries []Endpoint) []FamilyReport {
	groups := map[[2]string]*FamilyReport{}
	for _, endpoint := range entries {
		profile := DescribeEndpoint(endpoint.Method, endpoint.Path)
		family := profile.Family
		if family == "" {
			family = "(unclassified)"
		}
		key := [2]string{endpoint.Origin, family}
		group := groups[key]
		if group == nil {
			group = &FamilyReport{
				Origin:   endpoint.Origin,
				Family:   family,
				Methods:  map[string]int{},
				Evidence: map[string]int{},
			}
			groups[key] = group
		}
		group.Entries++
		group.Methods[strings.ToUpper(endpoint.Method)]++
		group.Evidence[ClassifyEvidence(endpoint.Evidence)]++
		group.Versions = mergeStrings(group.Versions, profile.Versions)
		group.Categories = mergeStrings(group.Categories, profile.Categories)
		group.Actions = mergeStrings(group.Actions, profile.Actions)
	}
	// Link only families present in the same inventory and origin.
	for key, group := range groups {
		index := strings.LastIndex(group.Family, " > ")
		if index < 0 {
			continue
		}
		parent := group.Family[:index]
		if existing := groups[[2]string{key[0], parent}]; existing != nil {
			group.Parent = parent
			existing.Children = appendUnique(existing.Children, group.Family)
		}
	}
	out := make([]FamilyReport, 0, len(groups))
	for _, group := range groups {
		sort.Strings(group.Versions)
		sort.Strings(group.Categories)
		sort.Strings(group.Actions)
		sort.Strings(group.Children)
		out = append(out, *group)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Origin != out[j].Origin {
			return out[i].Origin < out[j].Origin
		}
		return out[i].Family < out[j].Family
	})
	return out
}
