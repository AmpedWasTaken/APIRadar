package inventory

import "testing"

func TestLinkTemplates(t *testing.T) {
	i := New()
	i.Add(Endpoint{Origin: "https://example.test", Method: "GET", Path: "/items/{id}", Evidence: []string{"openapi"}})
	i.Add(Endpoint{Origin: "https://example.test", Method: "GET", Path: "/items/{slug}", Evidence: []string{"openapi"}})
	i.Add(Endpoint{Origin: "https://example.test", Method: "GET", Path: "/items/42", Evidence: []string{"har"}})
	i.Add(Endpoint{Origin: "https://other.test", Method: "GET", Path: "/items/42", Evidence: []string{"har"}})
	out := LinkTemplates(i.Endpoints())
	if len(out) != 4 {
		t.Fatal("candidate matching must not merge endpoints")
	}
	for _, e := range out {
		if e.Path != "/items/42" {
			continue
		}
		if e.Origin == "https://example.test" && len(e.TemplateCandidates) != 2 {
			t.Fatalf("expected both candidates: %+v", e)
		}
		if e.Origin == "https://other.test" && len(e.TemplateCandidates) != 0 {
			t.Fatal("cross-origin candidate")
		}
	}
}
