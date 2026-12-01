package inventory

import "testing"

func TestSimilarSchemas(t *testing.T) {
	groups := []SchemaGroup{
		{Fingerprint: "aaaaaaaaaaaa1111", Direction: "body", Fields: []SchemaField{
			{Name: "id", Types: []string{"number"}}, {Name: "name", Types: []string{"string"}}, {Name: "note"},
		}},
		{Fingerprint: "bbbbbbbbbbbb1111", Direction: "body", Fields: []SchemaField{
			{Name: "id", Types: []string{"string"}}, {Name: "name", Types: []string{"string"}}, {Name: "extra"},
		}},
		{Fingerprint: "cccccccccccc1111", Direction: "response", Fields: groupsForTest()},
		{Fingerprint: "dddddddddddd1111", Direction: "body", Fields: []SchemaField{{Name: "unrelated"}}},
	}
	report, err := SimilarSchemas(groups, "aaaaaaaaaaaa")
	if err != nil {
		t.Fatal(err)
	}
	if report.Compared != 2 || len(report.Matches) != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
	match := report.Matches[0]
	if match.NameScore != 0.5 || match.TypeMatches != 1 || match.TypedFields != 2 {
		t.Fatalf("incorrect comparison: %+v", match)
	}
	if _, err := SimilarSchemas(groups, "missing"); err == nil {
		t.Fatal("invalid fingerprint accepted")
	}
}

func groupsForTest() []SchemaField {
	return []SchemaField{{Name: "id", Types: []string{"number"}}}
}
