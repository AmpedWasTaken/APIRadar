package inventory

import "testing"

func TestFamilyRelationships(t *testing.T) {
	entries := []Endpoint{
		{Origin: "https://a.example.test", Method: "GET", Path: "/products"},
		{Origin: "https://a.example.test", Method: "GET", Path: "/products/12/comments"},
		{Origin: "https://b.example.test", Method: "GET", Path: "/products/12/comments"},
		{Origin: "https://a.example.test", Method: "GET", Path: "/projects/12/tasks"},
	}
	groups := Families(entries)
	for _, group := range groups {
		switch {
		case group.Origin == "https://a.example.test" && group.Family == "products":
			if len(group.Children) != 1 || group.Children[0] != "products > comments" {
				t.Fatalf("unexpected children: %+v", group)
			}
		case group.Origin == "https://a.example.test" && group.Family == "products > comments":
			if group.Parent != "products" {
				t.Fatalf("missing parent: %+v", group)
			}
		default:
			if group.Parent != "" {
				t.Fatalf("invented or cross-origin parent: %+v", group)
			}
		}
	}
}
