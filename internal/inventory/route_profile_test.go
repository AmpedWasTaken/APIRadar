package inventory

import (
	"reflect"
	"testing"
)

func TestDescribePath(t *testing.T) {
	profile := DescribePath("/api/v2/products/42/comments/search")
	if profile.Family != "products > comments" {
		t.Fatalf("unexpected family: %q", profile.Family)
	}
	if !reflect.DeepEqual(profile.Shape, []string{"protocol", "version", "resource", "identifier", "resource", "action"}) {
		t.Fatalf("unexpected shape: %v", profile.Shape)
	}
	if !reflect.DeepEqual(profile.Categories, []string{"api", "catalog", "content", "search", "versioned"}) {
		t.Fatalf("unexpected categories: %v", profile.Categories)
	}
	if !reflect.DeepEqual(profile.Actions, []string{"search"}) || !reflect.DeepEqual(profile.Versions, []string{"v2"}) {
		t.Fatalf("unexpected metadata: %+v", profile)
	}
}

func TestRouteAliases(t *testing.T) {
	a := DescribePath("/product/{id}/comment")
	b := DescribePath("/products/42/comments")
	if a.Family != b.Family || !reflect.DeepEqual(a.Shape, b.Shape) {
		t.Fatalf("alias mismatch: %+v / %+v", a, b)
	}
	if got := DescribePath("/myproducts/unknown"); got.Family != "" {
		t.Fatalf("unexpected substring match: %+v", got)
	}
}
