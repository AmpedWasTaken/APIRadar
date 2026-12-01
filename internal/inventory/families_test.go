package inventory

import (
	"reflect"
	"testing"
)

func TestFamilies(t *testing.T) {
	entries := []Endpoint{
		{Origin: "https://a.example.test", Method: "GET", Path: "/api/v2/products/12", Evidence: []string{"har"}},
		{Origin: "https://a.example.test", Method: "POST", Path: "/api/v1/product", Evidence: []string{"openapi"}},
		{Origin: "https://b.example.test", Method: "GET", Path: "/products", Evidence: []string{"resource-reference"}},
		{Origin: "https://a.example.test", Method: "GET", Path: "/unknown"},
	}
	groups := Families(entries)
	if len(groups) != 3 {
		t.Fatalf("unexpected groups: %+v", groups)
	}
	g := groups[1]
	if g.Family != "products" || g.Entries != 2 || g.Methods["GET"] != 1 || g.Evidence["observed"] != 1 {
		t.Fatalf("unexpected family: %+v", g)
	}
	if !reflect.DeepEqual(g.Versions, []string{"v1", "v2"}) {
		t.Fatalf("unexpected versions: %v", g.Versions)
	}
	if groups[2].Origin != "https://b.example.test" || groups[2].Entries != 1 {
		t.Fatal("different origins were grouped together")
	}
}
