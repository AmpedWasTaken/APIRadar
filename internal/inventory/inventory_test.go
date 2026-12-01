package inventory

import (
	"encoding/json"
	"testing"
)

func TestInventory(t *testing.T) {
	a := New()
	first := Endpoint{Origin: "https://example.test", Method: "get", Path: "/items", Evidence: []string{"har"}, Parameters: []Parameter{{Name: "limit", In: "query", Source: "har"}}}
	second := Endpoint{Origin: "https://example.test", Method: "GET", Path: "/items", Evidence: []string{"openapi"}, Parameters: []Parameter{{Name: "limit", In: "query", Source: "openapi"}}}
	a.Add(first)
	a.Add(first)
	a.Add(second)
	b := New()
	b.Add(second)
	b.Add(first)
	x, _ := json.Marshal(a.Endpoints())
	y, _ := json.Marshal(b.Endpoints())
	if string(x) != string(y) {
		t.Fatalf("unstable inventory: %s != %s", x, y)
	}
	out := a.Endpoints()
	if len(out) != 1 || len(out[0].Parameters) != 2 || len(out[0].Evidence) != 2 {
		t.Fatalf("unexpected merge: %+v", out)
	}
}
