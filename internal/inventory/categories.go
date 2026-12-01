package inventory

import "sort"

// Vocabulary entries describe segments already present in an inventory.
// They are never used as request targets.
type segmentRole struct {
	category string
	resource string
}

var resourceSegments = map[string]segmentRole{
	"user":         {"accounts", "users"},
	"users":        {"accounts", "users"},
	"profile":      {"accounts", "profiles"},
	"profiles":     {"accounts", "profiles"},
	"account":      {"accounts", "accounts"},
	"accounts":     {"accounts", "accounts"},
	"product":      {"catalog", "products"},
	"products":     {"catalog", "products"},
	"category":     {"catalog", "categories"},
	"categories":   {"catalog", "categories"},
	"item":         {"catalog", "items"},
	"items":        {"catalog", "items"},
	"collection":   {"catalog", "collections"},
	"collections":  {"catalog", "collections"},
	"brand":        {"catalog", "brands"},
	"brands":       {"catalog", "brands"},
	"order":        {"commerce", "orders"},
	"orders":       {"commerce", "orders"},
	"cart":         {"commerce", "carts"},
	"carts":        {"commerce", "carts"},
	"customer":     {"commerce", "customers"},
	"customers":    {"commerce", "customers"},
	"invoice":      {"commerce", "invoices"},
	"invoices":     {"commerce", "invoices"},
	"shipment":     {"commerce", "shipments"},
	"shipments":    {"commerce", "shipments"},
	"document":     {"content", "documents"},
	"documents":    {"content", "documents"},
	"article":      {"content", "articles"},
	"articles":     {"content", "articles"},
	"post":         {"content", "posts"},
	"posts":        {"content", "posts"},
	"comment":      {"content", "comments"},
	"comments":     {"content", "comments"},
	"page":         {"content", "pages"},
	"pages":        {"content", "pages"},
	"tag":          {"content", "tags"},
	"tags":         {"content", "tags"},
	"image":        {"media", "images"},
	"images":       {"media", "images"},
	"media":        {"media", "media"},
	"file":         {"media", "files"},
	"files":        {"media", "files"},
	"attachment":   {"media", "attachments"},
	"attachments":  {"media", "attachments"},
	"project":      {"workspace", "projects"},
	"projects":     {"workspace", "projects"},
	"task":         {"workspace", "tasks"},
	"tasks":        {"workspace", "tasks"},
	"team":         {"workspace", "teams"},
	"teams":        {"workspace", "teams"},
	"event":        {"scheduling", "events"},
	"events":       {"scheduling", "events"},
	"calendar":     {"scheduling", "calendars"},
	"calendars":    {"scheduling", "calendars"},
	"booking":      {"scheduling", "bookings"},
	"bookings":     {"scheduling", "bookings"},
	"location":     {"geography", "locations"},
	"locations":    {"geography", "locations"},
	"address":      {"geography", "addresses"},
	"addresses":    {"geography", "addresses"},
	"country":      {"geography", "countries"},
	"countries":    {"geography", "countries"},
	"city":         {"geography", "cities"},
	"cities":       {"geography", "cities"},
	"language":     {"localization", "languages"},
	"languages":    {"localization", "languages"},
	"translation":  {"localization", "translations"},
	"translations": {"localization", "translations"},
	"locale":       {"localization", "locales"},
	"locales":      {"localization", "locales"},
}

var actionSegments = map[string]string{
	"search":  "search",
	"list":    "list",
	"detail":  "detail",
	"count":   "count",
	"filter":  "filter",
	"sort":    "sort",
	"summary": "summary",
}

// CategorizePath is retained as the simple category API.
func CategorizePath(path string) []string {
	return DescribePath(path).Categories
}

func versionSegment(segment string) bool {
	if len(segment) < 2 || segment[0] != 'v' {
		return false
	}
	for _, c := range segment[1:] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func sortedCategories(values []string) []string {
	sort.Strings(values)
	return values
}
