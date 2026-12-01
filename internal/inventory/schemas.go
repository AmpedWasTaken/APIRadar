package inventory

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
)

type SchemaField struct {
	Name  string   `json:"name"`
	Types []string `json:"types"`
}

type SchemaMember struct {
	Origin   string   `json:"origin,omitempty"`
	Method   string   `json:"method"`
	Path     string   `json:"path"`
	Evidence []string `json:"evidence"`
}

type SchemaGroup struct {
	Fingerprint string         `json:"fingerprint"`
	Direction   string         `json:"direction"`
	Fields      []SchemaField  `json:"fields"`
	Members     []SchemaMember `json:"members"`
}

// Schemas groups identical sets of collected field names and types. It does
// not assert that matching structures share a backend model or API contract.
func Schemas(entries []Endpoint) []SchemaGroup {
	groups := map[string]*SchemaGroup{}
	for _, e := range entries {
		for _, direction := range []string{"body", "response"} {
			records := e.Parameters
			if direction == "response" {
				records = e.ResponseFields
			}
			fields := map[string][]string{}
			var evidence []string
			for _, field := range records {
				if field.In != direction || field.Name == "" {
					continue
				}
				types := fields[field.Name]
				if field.Type != "" {
					types = appendUnique(types, field.Type)
				}
				fields[field.Name] = types
				evidence = appendUnique(evidence, field.Source)
			}
			if len(fields) == 0 {
				continue
			}
			shape := make([]SchemaField, 0, len(fields))
			for name, types := range fields {
				sort.Strings(types)
				shape = append(shape, SchemaField{Name: name, Types: types})
			}
			sort.Slice(shape, func(i, j int) bool { return shape[i].Name < shape[j].Name })
			raw, _ := json.Marshal(shape)
			sum := sha256.Sum256(append([]byte(direction+":"), raw...))
			fingerprint := hex.EncodeToString(sum[:])
			group := groups[fingerprint]
			if group == nil {
				group = &SchemaGroup{Fingerprint: fingerprint, Direction: direction, Fields: shape}
				groups[fingerprint] = group
			}
			sort.Strings(evidence)
			group.Members = append(group.Members, SchemaMember{
				Origin: e.Origin, Method: e.Method, Path: e.Path, Evidence: evidence,
			})
		}
	}
	out := make([]SchemaGroup, 0, len(groups))
	for _, group := range groups {
		sort.Slice(group.Members, func(i, j int) bool {
			a, b := group.Members[i], group.Members[j]
			if a.Origin != b.Origin {
				return a.Origin < b.Origin
			}
			if a.Path != b.Path {
				return a.Path < b.Path
			}
			return a.Method < b.Method
		})
		out = append(out, *group)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Fingerprint < out[j].Fingerprint })
	return out
}
