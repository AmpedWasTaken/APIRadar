package inventory

import "testing"

func TestOpenAPIDraft(t *testing.T) {
	entries := []Endpoint{
		{Origin: "https://example.test", Method: "GET", Path: "/items/{id}", StatusCodes: []int{200}},
		{Origin: "https://example.test", Method: "UNKNOWN", Path: "/candidate"},
		{Origin: "https://other.test", Method: "GET", Path: "/other"},
	}
	doc, err := OpenAPIDraft(entries, "https://example.test")
	if err != nil {
		t.Fatal(err)
	}
	paths := doc["paths"].(map[string]any)
	if len(paths) != 1 || doc["x-apiradar-excluded"] != 1 {
		t.Fatalf("unexpected paths: %+v", doc)
	}
	op := paths["/items/{id}"].(map[string]any)["get"].(map[string]any)
	if len(op["parameters"].([]map[string]any)) != 1 || op["x-apiradar-record"] == nil {
		t.Fatalf("missing evidence or path parameter: %+v", op)
	}
	if _, err := OpenAPIDraft(entries, "https://absent.test"); err == nil {
		t.Fatal("empty origin accepted")
	}
}
