package inventory

import (
	"reflect"
	"testing"
)

func TestSchemas(t *testing.T) {
	a := Endpoint{Origin: "https://example.test", Method: "GET", Path: "/one", ResponseFields: []Parameter{
		{Name: "name", In: "response", Type: "string", Source: "har"},
		{Name: "id", In: "response", Type: "number", Source: "har"},
	}}
	b := Endpoint{Method: "GET", Path: "/two", ResponseFields: []Parameter{
		{Name: "id", In: "response", Type: "number", Source: "openapi"},
		{Name: "name", In: "response", Type: "string", Source: "openapi"},
	}}
	groups := Schemas([]Endpoint{a, b})
	if len(groups) != 1 || len(groups[0].Members) != 2 || len(groups[0].Fields) != 2 {
		t.Fatalf("unexpected groups: %+v", groups)
	}
	if !reflect.DeepEqual(groups, Schemas([]Endpoint{b, a})) {
		t.Fatal("schema grouping depends on insertion order")
	}
	b.ResponseFields = append(b.ResponseFields, Parameter{Name: "id", In: "response", Type: "string"})
	if len(Schemas([]Endpoint{a, b})) != 2 {
		t.Fatal("distinct field types were collapsed")
	}
}
