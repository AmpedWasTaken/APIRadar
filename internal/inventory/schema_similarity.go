package inventory

import (
	"fmt"
	"sort"
	"strings"
)

type SchemaSimilarity struct {
	Fingerprint  string  `json:"fingerprint"`
	SharedFields int     `json:"shared_fields"`
	UnionFields  int     `json:"union_fields"`
	NameScore    float64 `json:"name_score"`
	TypeMatches  int     `json:"type_matches"`
	TypedFields  int     `json:"comparable_typed_fields"`
	Members      int     `json:"members"`
}

type SimilarityReport struct {
	Reference  string             `json:"reference"`
	Direction  string             `json:"direction"`
	Compared   int                `json:"compared"`
	Matches    []SchemaSimilarity `json:"matches"`
	More       int                `json:"more_matches"`
}

// SimilarSchemas compares a selected collected structure with others of the
// same direction. Similarity describes field sets, not API compatibility.
func SimilarSchemas(groups []SchemaGroup, prefix string) (SimilarityReport, error) {
	result := SimilarityReport{Matches: []SchemaSimilarity{}}
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	if len(prefix) < 12 {
		return result, fmt.Errorf("provide at least 12 characters of a schema fingerprint")
	}

	var reference *SchemaGroup
	for i := range groups {
		if strings.HasPrefix(groups[i].Fingerprint, prefix) {
			if reference != nil {
				return result, fmt.Errorf("ambiguous fingerprint; provide the full fingerprint")
			}
			reference = &groups[i]
		}
	}
	if reference == nil {
		return result, fmt.Errorf("schema fingerprint not found")
	}
	result.Reference = reference.Fingerprint
	result.Direction = reference.Direction

	fields := make(map[string][]string, len(reference.Fields))
	for _, field := range reference.Fields {
		fields[field.Name] = field.Types
	}
	for _, candidate := range groups {
		if candidate.Direction != reference.Direction || candidate.Fingerprint == reference.Fingerprint {
			continue
		}
		result.Compared++
		match := SchemaSimilarity{Fingerprint: candidate.Fingerprint, Members: len(candidate.Members)}
		for _, field := range candidate.Fields {
			types, exists := fields[field.Name]
			if !exists {
				continue
			}
			match.SharedFields++
			if len(types) == 0 || len(field.Types) == 0 {
				continue
			}
			match.TypedFields++
			if sameTypes(types, field.Types) {
				match.TypeMatches++
			}
		}
		if match.SharedFields == 0 {
			continue
		}
		match.UnionFields = len(reference.Fields) + len(candidate.Fields) - match.SharedFields
		match.NameScore = float64(match.SharedFields) / float64(match.UnionFields)
		result.Matches = append(result.Matches, match)
	}
	sort.Slice(result.Matches, func(i, j int) bool {
		a, b := result.Matches[i], result.Matches[j]
		if a.NameScore != b.NameScore {
			return a.NameScore > b.NameScore
		}
		return a.Fingerprint < b.Fingerprint
	})
	const maxMatches = 20
	if len(result.Matches) > maxMatches {
		result.More = len(result.Matches) - maxMatches
		result.Matches = result.Matches[:maxMatches]
	}
	return result, nil
}

func sameTypes(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
