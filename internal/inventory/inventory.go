package inventory

import (
	"slices"
	"sort"
	"strings"
)

type Parameter struct {
	Name     string `json:"name"`
	In       string `json:"in"`
	Type     string `json:"type,omitempty"`
	Required bool   `json:"required,omitempty"`
	Source   string `json:"source"`
}

type Endpoint struct {
	Origin              string       `json:"origin,omitempty"`
	Method              string       `json:"method"`
	Path                string       `json:"path"`
	Evidence            []string     `json:"evidence"`
	EvidenceClass       string       `json:"evidence_class"`
	Sources             []string     `json:"sources,omitempty"`
	Parameters          []Parameter  `json:"parameters"`
	TemplateCandidates  []string     `json:"template_candidates,omitempty"`
	RelatedMethods      []string     `json:"related_methods,omitempty"`
	MethodlessReference bool         `json:"methodless_reference,omitempty"`
	ResponseFields      []Parameter  `json:"response_fields,omitempty"`
	DeclaredStatusCodes []int        `json:"declared_status_codes,omitempty"`
	StatusCodes         []int        `json:"status_codes,omitempty"`
	MediaTypes          []string     `json:"media_types,omitempty"`
	RequestMediaTypes   []string     `json:"request_media_types,omitempty"`
	AuthIndicators      []string     `json:"auth_indicators,omitempty"`
	RouteCategories     []string     `json:"route_categories,omitempty"`
	RouteProfile        RouteProfile `json:"route_profile"`
}

type entry struct {
	endpoint Endpoint
	params   map[Parameter]struct{}
	fields   map[Parameter]struct{}
}

type Inventory struct {
	entries map[[3]string]*entry
}

func New() *Inventory {
	return &Inventory{entries: make(map[[3]string]*entry)}
}

func (i *Inventory) Len() int {
	return len(i.entries)
}

func (i *Inventory) Add(e Endpoint) {
	if i.entries == nil {
		i.entries = make(map[[3]string]*entry)
	}
	e.Method = strings.ToUpper(e.Method)
	key := [3]string{e.Origin, e.Method, e.Path}
	current := i.entries[key]
	if current == nil {
		current = &entry{
			endpoint: Endpoint{Origin: e.Origin, Method: e.Method, Path: e.Path, Parameters: []Parameter{}},
		}
		i.entries[key] = current
	}
	dst := &current.endpoint
	dst.Evidence = mergeStrings(dst.Evidence, e.Evidence)
	dst.Sources = mergeStrings(dst.Sources, e.Sources)
	dst.TemplateCandidates = mergeStrings(dst.TemplateCandidates, e.TemplateCandidates)
	dst.AuthIndicators = mergeStrings(dst.AuthIndicators, e.AuthIndicators)
	dst.RequestMediaTypes = mergeStrings(dst.RequestMediaTypes, e.RequestMediaTypes)
	dst.MediaTypes = mergeStrings(dst.MediaTypes, e.MediaTypes)
	dst.StatusCodes = mergeCodes(dst.StatusCodes, e.StatusCodes)
	dst.DeclaredStatusCodes = mergeCodes(dst.DeclaredStatusCodes, e.DeclaredStatusCodes)
	dst.Parameters = addParameters(dst.Parameters, e.Parameters, &current.params)
	dst.ResponseFields = addParameters(dst.ResponseFields, e.ResponseFields, &current.fields)
}

func mergeStrings(dst, src []string) []string {
	for _, value := range src {
		dst = appendUnique(dst, value)
	}
	return dst
}

func mergeCodes(dst, src []int) []int {
	for _, code := range src {
		found := false
		for _, existing := range dst {
			if existing == code {
				found = true
				break
			}
		}
		if !found {
			dst = append(dst, code)
		}
	}
	return dst
}

// Index exact evidence records rather than collapsing conflicting types or sources.
func addParameters(dst, src []Parameter, index *map[Parameter]struct{}) []Parameter {
	if len(src) == 0 {
		return dst
	}
	if *index == nil {
		*index = make(map[Parameter]struct{}, len(src))
	}
	for _, p := range src {
		if _, exists := (*index)[p]; exists {
			continue
		}
		(*index)[p] = struct{}{}
		dst = append(dst, p)
	}
	return dst
}

func sortParameters(p []Parameter) {
	sort.Slice(p, func(a, b int) bool {
		x, y := p[a], p[b]
		if x.In != y.In {
			return x.In < y.In
		}
		if x.Name != y.Name {
			return x.Name < y.Name
		}
		if x.Source != y.Source {
			return x.Source < y.Source
		}
		if x.Type != y.Type {
			return x.Type < y.Type
		}
		return !x.Required && y.Required
	})
}

func appendUnique(values []string, value string) []string {
	if value == "" {
		return values
	}
	for _, v := range values {
		if v == value {
			return values
		}
	}
	return append(values, value)
}

func (i *Inventory) Endpoints() []Endpoint {
	out := make([]Endpoint, 0, len(i.entries))
	for _, current := range i.entries {
		e := current.endpoint
		e.RouteProfile = DescribeEndpoint(e.Method, e.Path)
		e.RouteCategories = e.RouteProfile.Categories
		e.EvidenceClass = ClassifyEvidence(e.Evidence)
		e.Evidence = slices.Clone(e.Evidence)
		e.Sources = slices.Clone(e.Sources)
		e.TemplateCandidates = slices.Clone(e.TemplateCandidates)
		e.MediaTypes = slices.Clone(e.MediaTypes)
		e.RequestMediaTypes = slices.Clone(e.RequestMediaTypes)
		e.AuthIndicators = slices.Clone(e.AuthIndicators)
		e.StatusCodes = slices.Clone(e.StatusCodes)
		e.DeclaredStatusCodes = slices.Clone(e.DeclaredStatusCodes)
		e.Parameters = slices.Clone(e.Parameters)
		e.ResponseFields = slices.Clone(e.ResponseFields)
		sort.Strings(e.TemplateCandidates)
		sort.Strings(e.Evidence)
		sort.Strings(e.Sources)
		sort.Strings(e.MediaTypes)
		sort.Strings(e.RequestMediaTypes)
		sort.Strings(e.AuthIndicators)
		sort.Ints(e.StatusCodes)
		sort.Ints(e.DeclaredStatusCodes)
		sortParameters(e.Parameters)
		sortParameters(e.ResponseFields)
		out = append(out, e)
	}
	sort.Slice(out, func(a, b int) bool {
		x, y := out[a], out[b]
		if x.Origin != y.Origin {
			return x.Origin < y.Origin
		}
		if x.Path != y.Path {
			return x.Path < y.Path
		}
		return x.Method < y.Method
	})
	return out
}
