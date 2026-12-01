package inventory

import (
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
	Origin              string      `json:"origin,omitempty"`
	Method              string      `json:"method"`
	Path                string      `json:"path"`
	Evidence            []string    `json:"evidence"`
	Sources             []string    `json:"sources,omitempty"`
	Parameters          []Parameter `json:"parameters"`
	TemplateCandidates  []string    `json:"template_candidates,omitempty"`
	ResponseFields      []Parameter `json:"response_fields,omitempty"`
	DeclaredStatusCodes []int       `json:"declared_status_codes,omitempty"`
	StatusCodes         []int       `json:"status_codes,omitempty"`
	MediaTypes          []string    `json:"media_types,omitempty"`
	RequestMediaTypes   []string    `json:"request_media_types,omitempty"`
	AuthIndicators      []string    `json:"auth_indicators,omitempty"`
}

type Inventory struct {
	entries map[[3]string]*Endpoint
}

func New() *Inventory { return &Inventory{entries: make(map[[3]string]*Endpoint)} }

func (i *Inventory) Add(e Endpoint) {
	e.Method = strings.ToUpper(e.Method)
	key := [3]string{e.Origin, e.Method, e.Path}
	current := i.entries[key]
	if current == nil {
		current = &Endpoint{Origin: e.Origin, Method: e.Method, Path: e.Path, Parameters: []Parameter{}}
		i.entries[key] = current
	}
	for _, s := range e.Evidence {
		current.Evidence = appendUnique(current.Evidence, s)
	}
	for _, s := range e.Sources {
		current.Sources = appendUnique(current.Sources, s)
	}
	current.ResponseFields = mergeParameters(current.ResponseFields, e.ResponseFields)
	for _, code := range e.DeclaredStatusCodes {
		found := false
		for _, existing := range current.DeclaredStatusCodes {
			if existing == code {
				found = true
				break
			}
		}
		if !found {
			current.DeclaredStatusCodes = append(current.DeclaredStatusCodes, code)
		}
	}
	for _, p := range e.Parameters {
		found := false
		for j := range current.Parameters {
			if current.Parameters[j] == p {
				found = true
				break
			}
		}
		if !found {
			current.Parameters = append(current.Parameters, p)
		}
	}
	for _, code := range e.StatusCodes {
		found := false
		for _, existing := range current.StatusCodes {
			if existing == code {
				found = true
				break
			}
		}
		if !found {
			current.StatusCodes = append(current.StatusCodes, code)
		}
	}
	for _, indicator := range e.AuthIndicators {
		current.AuthIndicators = appendUnique(current.AuthIndicators, indicator)
	}
	for _, m := range e.RequestMediaTypes {
		current.RequestMediaTypes = appendUnique(current.RequestMediaTypes, m)
	}
	for _, m := range e.MediaTypes {
		current.MediaTypes = appendUnique(current.MediaTypes, m)
	}
}

func mergeParameters(dst, src []Parameter) []Parameter {
	for _, p := range src {
		found := false
		for _, x := range dst {
			if x == p {
				found = true
				break
			}
		}
		if !found {
			dst = append(dst, p)
		}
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
	for _, e := range i.entries {
		sort.Strings(e.Evidence)
		sort.Strings(e.Sources)
		sort.Strings(e.MediaTypes)
		sort.Strings(e.RequestMediaTypes)
		sort.Strings(e.AuthIndicators)
		sort.Ints(e.StatusCodes)
		sort.Ints(e.DeclaredStatusCodes)
		sortParameters(e.Parameters)
		sortParameters(e.ResponseFields)
		out = append(out, *e)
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
