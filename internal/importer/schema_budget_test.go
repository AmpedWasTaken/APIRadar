package importer

import (
	"reflect"
	"testing"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func TestSchemaVisitBudget(t *testing.T) {
	var doc document
	ref := schema{Ref: "#/components/schemas/Loop"}
	doc.Components.Schemas = map[string]schema{
		"Loop": {AllOf: []schema{ref, ref, ref, ref}},
	}
	var fields []inventory.Parameter
	visits := 0
	schemaFields(ref, "", "body", 0, doc, &fields, &visits)
	if visits != maxSchemaVisits || len(fields) != 0 {
		t.Fatalf("unexpected traversal: %d visits, %d fields", visits, len(fields))
	}
	schemaFields(schema{Properties: map[string]schema{"late": {Type: "string"}}}, "", "body", 0, doc, &fields, &visits)
	if len(fields) != 0 {
		t.Fatal("exhausted budget was reset")
	}
}

func TestSchemaMediaOrder(t *testing.T) {
	data := []byte(`{"openapi":"3.1.0","paths":{"/items":{"post":{"requestBody":{"content":{"application/xml":{"schema":{"properties":{"b":{"type":"string"}}}},"application/json":{"schema":{"properties":{"a":{"type":"number"}}}}}}}}}}`)
	a, b := inventory.New(), inventory.New()
	if err := OpenAPI(data, a); err != nil {
		t.Fatal(err)
	}
	if err := OpenAPI(data, b); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a.Endpoints(), b.Endpoints()) || len(a.Endpoints()[0].Parameters) != 2 {
		t.Fatal("inconsistent schema import")
	}
}
