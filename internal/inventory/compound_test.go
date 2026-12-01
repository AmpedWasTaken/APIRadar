package inventory

import "testing"

func TestCompoundRouteProfile(t *testing.T) {
	profile := DescribeEndpoint("GET", "/api/v2/products/12/product-reviews")
	if profile.Family != "products > reviews" || profile.Operation != "read" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if got := DescribeEndpoint("UNKNOWN", "/shopping-cart"); got.Family != "carts" || got.Operation != "" {
		t.Fatalf("unexpected unknown method profile: %+v", got)
	}
	if got := DescribePath("/my-product-reviews"); got.Family != "" {
		t.Fatalf("unexpected substring match: %+v", got)
	}
}
