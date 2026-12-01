package inventory

import (
	"encoding/json"
	"errors"
	"reflect"
	"sort"
)

type Summary struct {
	Entries        int            `json:"entries"`
	Origins        int            `json:"origins"`
	Parameters     int            `json:"parameters"`
	ResponseFields int            `json:"response_fields"`
	Methods        map[string]int `json:"methods"`
	Evidence       map[string]int `json:"evidence"`
	Classes        map[string]int `json:"evidence_classes"`
	Families       map[string]int `json:"route_families"`
}

func ParseReport(data []byte) ([]Endpoint, error) {
	var report struct {
		Endpoints []Endpoint `json:"endpoints"`
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, err
	}
	if report.Endpoints == nil {
		return nil, errors.New("report has no endpoints array")
	}
	dst := New()
	for _, e := range report.Endpoints {
		if e.Method == "" || e.Path == "" {
			return nil, errors.New("invalid endpoint in report")
		}
		dst.Add(e)
	}
	return LinkTemplates(dst.Endpoints()), nil
}

func Stats(entries []Endpoint) Summary {
	s := Summary{Entries: len(entries), Methods: map[string]int{}, Evidence: map[string]int{}, Classes: map[string]int{}, Families: map[string]int{}}
	origins := map[string]bool{}
	for _, e := range entries {
		if e.Origin != "" {
			origins[e.Origin] = true
		}
		s.Methods[e.Method]++
		if family := DescribePath(e.Path).Family; family != "" {
			s.Families[family]++
		}
		s.Classes[ClassifyEvidence(e.Evidence)]++
		for _, evidence := range e.Evidence {
			s.Evidence[evidence]++
		}
		s.Parameters += len(e.Parameters)
		s.ResponseFields += len(e.ResponseFields)
	}
	s.Origins = len(origins)
	return s
}

type Change struct {
	Before Endpoint `json:"before"`
	After  Endpoint `json:"after"`
}

type Difference struct {
	Added   []Endpoint `json:"added"`
	Removed []Endpoint `json:"removed"`
	Changed []Change   `json:"changed"`
}

func Diff(before, after []Endpoint) Difference {
	d := Difference{Added: []Endpoint{}, Removed: []Endpoint{}, Changed: []Change{}}
	key := func(e Endpoint) [3]string { return [3]string{e.Origin, e.Method, e.Path} }
	old := map[[3]string]Endpoint{}
	for _, e := range before {
		old[key(e)] = e
	}
	for _, e := range after {
		previous, found := old[key(e)]
		if !found {
			d.Added = append(d.Added, e)
		} else if !reflect.DeepEqual(previous, e) {
			d.Changed = append(d.Changed, Change{Before: previous, After: e})
		}
		delete(old, key(e))
	}
	for _, e := range old {
		d.Removed = append(d.Removed, e)
	}
	sort.Slice(d.Removed, func(i, j int) bool {
		a, b := key(d.Removed[i]), key(d.Removed[j])
		for k := range a {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return false
	})
	return d
}
