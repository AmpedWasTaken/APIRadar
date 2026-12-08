package wordlist

import (
	"strings"
	"testing"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func TestBundled(t *testing.T) {
	d, err := Bundled()
	if err != nil {
		t.Fatal(err)
	}
	if len(d.words) != 295 || len(d.SHA256) != 64 {
		t.Fatalf("unexpected bundled dataset: %d", len(d.words))
	}
}

func TestCompare(t *testing.T) {
	d, err := Load(strings.NewReader("# sample\n/api/items\napi/items\r\napi/other\n"), "endpoint")
	if err != nil {
		t.Fatal(err)
	}
	entries := []inventory.Endpoint{
		{Path: "/api/items", Method: "GET"},
		{Path: "/api/items", Method: "POST"},
		{Path: "/API/items", Method: "GET"},
		{Path: "/api/unknown", Method: "GET"},
	}
	s := Compare(entries, d, "endpoint")
	if s.DictionarySize != 2 || s.InventoryTerms != 3 || s.MatchedTerms != 1 || s.UnmatchedTerms != 2 || s.MatchingEntries != 2 {
		t.Fatalf("unexpected summary: %+v", s)
	}
}

func TestParameterComparison(t *testing.T) {
	d, err := Load(strings.NewReader("page\nlimit\n"), "parameter")
	if err != nil {
		t.Fatal(err)
	}
	s := Compare([]inventory.Endpoint{{Path: "/items", Parameters: []inventory.Parameter{{Name: "page"}, {Name: "page"}}, ResponseFields: []inventory.Parameter{{Name: "limit"}}}}, d, "parameter")
	if s.InventoryTerms != 1 || s.MatchedTerms != 1 || s.MatchingEntries != 1 {
		t.Fatalf("unexpected summary: %+v", s)
	}
}

func TestDictionaryLimits(t *testing.T) {
	for _, raw := range []string{"# empty\n", strings.Repeat("x", maxBytes+1), strings.Repeat("x", 17000)} {
		if _, err := Load(strings.NewReader(raw), "endpoint"); err == nil {
			t.Fatal("invalid dictionary accepted")
		}
	}
}
