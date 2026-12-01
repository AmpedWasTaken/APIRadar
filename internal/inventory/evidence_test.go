package inventory

import "testing"

func TestEvidenceClass(t *testing.T) {
	cases := []struct {
		sources []string
		want    string
	}{
		{nil, "unknown"},
		{[]string{"script-source-reference"}, "inferred"},
		{[]string{"resource-reference", "openapi"}, "declared"},
		{[]string{"openapi", "har"}, "observed"},
	}
	for _, tc := range cases {
		if got := ClassifyEvidence(tc.sources); got != tc.want {
			t.Fatalf("class %v: got %q, want %q", tc.sources, got, tc.want)
		}
	}
	entries, err := ParseReport([]byte(`{"endpoints":[{"method":"GET","path":"/items","evidence_class":"observed","evidence":["script-source-reference"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if entries[0].EvidenceClass != "inferred" || Stats(entries).Classes["inferred"] != 1 {
		t.Fatal("class must be derived from evidence, not copied from the report")
	}
}
