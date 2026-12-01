package importer

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
)

func TestComponentReferences(t *testing.T) {
	i := inventory.New()
	data := []byte(`{"openapi":"3.1.0","paths":{"/items":{"post":{"parameters":[{"$ref":"#/components/parameters/Limit"}],"requestBody":{"$ref":"#/components/requestBodies/Item"},"responses":{"201":{"$ref":"#/components/responses/Item"}}}}},"components":{"parameters":{"Limit":{"name":"limit","in":"query","schema":{"type":"integer"}}},"schemas":{"Item":{"type":"object","properties":{"name":{"type":"string"}}}},"requestBodies":{"Item":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Item"}}}}},"responses":{"Item":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Item"}}}}}}}`)
	if err := OpenAPI(data, i); err != nil {
		t.Fatal(err)
	}
	e := i.Endpoints()
	if len(e) != 1 || len(e[0].Parameters) != 2 || len(e[0].ResponseFields) != 1 || len(e[0].DeclaredStatusCodes) != 1 || e[0].DeclaredStatusCodes[0] != 201 || len(e[0].StatusCodes) != 0 {
		t.Fatalf("unexpected inventory: %+v", e)
	}
}

func TestHARResponseFields(t *testing.T) {
	i := inventory.New()
	data := []byte(`{"log":{"entries":[{"request":{"method":"GET","url":"https://example.test/items"},"response":{"status":200,"content":{"mimeType":"application/json","text":"{\"name\":\"sensitive-value\"}"}}}]}}`)
	if err := HAR(data, i); err != nil {
		t.Fatal(err)
	}
	e := i.Endpoints()
	if len(e) != 1 || len(e[0].ResponseFields) != 1 || e[0].ResponseFields[0].Name != "name" || e[0].ResponseFields[0].Type != "string" {
		t.Fatalf("unexpected inventory: %+v", e)
	}
	raw, _ := json.Marshal(e)
	if strings.Contains(string(raw), "sensitive-value") {
		t.Fatal("response value leaked")
	}
}

func TestCyclicReference(t *testing.T) {
	i := inventory.New()
	data := []byte(`{"openapi":"3.1.0","paths":{"/items":{"post":{"requestBody":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Loop"}}}}}}},"components":{"schemas":{"Loop":{"$ref":"#/components/schemas/Loop"}}}}`)
	if err := OpenAPI(data, i); err != nil {
		t.Fatal(err)
	}
	if len(i.Endpoints()) != 1 {
		t.Fatal("lost endpoint")
	}
}
