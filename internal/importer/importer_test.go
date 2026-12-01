package importer

import (
	"encoding/json"
	"github.com/AmpedWasTaken/APIRadar/internal/inventory"
	"strings"
	"testing"
)

func TestHAR(t *testing.T) {
	i := inventory.New()
	data := []byte(`{"log":{"entries":[{"request":{"method":"POST","url":"https://example.test/items?limit=secretvalue","headers":[{"name":"Authorization","value":"secretvalue"}],"postData":{"mimeType":"application/json","text":"{\"profile\":{\"name\":\"secretvalue\"}}"}},"response":{"status":201}},{"request":{"method":"POST","url":"https://example.test/items?limit=another"}}]}}`)
	if err := HAR(data, i); err != nil {
		t.Fatal(err)
	}
	e := i.Endpoints()
	if len(e) != 1 || len(e[0].Parameters) != 4 || len(e[0].StatusCodes) != 1 {
		t.Fatalf("unexpected inventory: %+v", e)
	}
	raw, _ := json.Marshal(e)
	if strings.Contains(string(raw), "secretvalue") {
		t.Fatal("captured value leaked")
	}
}

func TestOpenAPI(t *testing.T) {
	i := inventory.New()
	data := []byte(`{"openapi":"3.1.0","paths":{"/items/{id}":{"parameters":[{"name":"id","in":"path","required":true,"schema":{"type":"string"}}],"patch":{"requestBody":{"content":{"application/json":{"schema":{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}}}}}}}}`)
	if err := OpenAPI(data, i); err != nil {
		t.Fatal(err)
	}
	e := i.Endpoints()
	if len(e) != 1 || e[0].Method != "PATCH" || len(e[0].Parameters) != 2 {
		t.Fatalf("unexpected inventory: %+v", e)
	}
}

func TestInvalid(t *testing.T) {
	if HAR([]byte("{}"), inventory.New()) == nil {
		t.Fatal("accepted invalid HAR")
	}
	if OpenAPI([]byte("{}"), inventory.New()) == nil {
		t.Fatal("accepted invalid OpenAPI")
	}
}
