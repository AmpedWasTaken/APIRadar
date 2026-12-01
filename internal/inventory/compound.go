package inventory

// Explicit compound aliases avoid substring matching and arbitrary stemming.
// These are classification labels for collected paths, never a URL generator.
var compoundResources = map[string]segmentRole{
	"product-categories": {"catalog", "categories"},
	"product-variants":   {"catalog", "variants"},
	"product-reviews":    {"catalog", "reviews"},
	"order-items":        {"commerce", "order-items"},
	"shopping-cart":      {"commerce", "carts"},
	"shipping-address":   {"commerce", "shipping-addresses"},
	"shipping-addresses": {"commerce", "shipping-addresses"},
	"blog-posts":         {"content", "posts"},
	"media-files":        {"media", "files"},
	"project-tasks":      {"workspace", "tasks"},
	"calendar-events":    {"scheduling", "events"},
}

func lookupResource(segment string) (segmentRole, bool) {
	if role, ok := resourceSegments[segment]; ok {
		return role, true
	}
	role, ok := compoundResources[segment]
	return role, ok
}
