package inventory

import "testing"

func TestContextualRoute(t *testing.T) {
	p := DescribeEndpoint("GET", "/api/v2/projects/42/tasks/18/comments")
	if p.ResourceDepth != 3 || p.IdentifierCount != 2 || p.Structure != "nested-collection" {
		t.Fatalf("unexpected structure: %+v", p)
	}
	if p.Segments[3].Resource != "projects" || p.Segments[5].Resource != "tasks" {
		t.Fatalf("incorrect identifier context: %+v", p.Segments)
	}
	for _, path := range []string{"/productReviews", "/product_reviews", "/product-reviews"} {
		if got := DescribePath(path); got.Family != "reviews" {
			t.Fatalf("missing alias %q: %+v", path, got)
		}
	}
	if got := DescribePath("/products/custom/42"); got.Structure != "partial" || got.Segments[2].Resource != "" {
		t.Fatalf("overstated unknown context: %+v", got)
	}
}
