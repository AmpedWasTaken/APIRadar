package inventory

import (
	"reflect"
	"testing"
)

func TestCategorizePath(t *testing.T) {
	got := CategorizePath("/API/v2/products/categories")
	want := []string{"api", "catalog", "versioned"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := CategorizePath("/rapid/versions/myproducts"); len(got) != 0 {
		t.Fatalf("substring classification: %v", got)
	}
	dst := New()
	dst.Add(Endpoint{Method: "GET", Path: "/api/orders"})
	got = dst.Endpoints()[0].RouteCategories
	if !reflect.DeepEqual(got, []string{"api", "commerce"}) {
		t.Fatalf("missing inventory categories: %v", got)
	}
}
