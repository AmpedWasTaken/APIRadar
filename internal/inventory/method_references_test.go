package inventory

import (
	"reflect"
	"testing"
)

func TestMethodReferenceCorrelation(t *testing.T) {
	entries := []Endpoint{
		{Origin: "https://example.test", Method: "UNKNOWN", Path: "/items"},
		{Origin: "https://example.test", Method: "GET", Path: "/items", Evidence: []string{"http"}},
		{Origin: "https://example.test", Method: "POST", Path: "/items", Evidence: []string{"openapi"}},
		{Origin: "https://other.test", Method: "DELETE", Path: "/items"},
		{Method: "UNKNOWN", Path: "/items"},
	}
	got := LinkTemplates(entries)
	if !reflect.DeepEqual(got[0].RelatedMethods, []string{"GET", "POST"}) {
		t.Fatalf("unexpected method references: %+v", got[0])
	}
	if !got[1].MethodlessReference || !got[2].MethodlessReference ||
		got[3].MethodlessReference || len(got[4].RelatedMethods) != 0 {
		t.Fatalf("incorrect origin correlation: %+v", got)
	}
	if got[0].Method != "UNKNOWN" || len(got[0].Evidence) != 0 {
		t.Fatal("correlation promoted an unknown method")
	}
}

func TestHTTPTemplateCorrelation(t *testing.T) {
	entries := []Endpoint{
		{Origin: "https://example.test", Method: "GET", Path: "/items/{id}", Evidence: []string{"openapi"}},
		{Origin: "https://example.test", Method: "GET", Path: "/items/42", Evidence: []string{"http"}},
	}
	got := LinkTemplates(entries)
	if !reflect.DeepEqual(got[1].TemplateCandidates, []string{"/items/{id}"}) {
		t.Fatalf("missing HTTP template match: %+v", got)
	}
}
