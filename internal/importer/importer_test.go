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

func TestHARFormEncodedParameters(t *testing.T) {
	i := inventory.New()
	data := []byte(`{"log":{"entries":[{"request":{"method":"POST","url":"https://example.test/items","postData":{"mimeType":"application/x-www-form-urlencoded; charset=UTF-8","text":"name=privatevalue&filter%5B%5D=privatevalue&name=another&empty=","params":[{"name":"name","value":"privatevalue"}]}}},{"request":{"method":"POST","url":"https://example.test/broken","postData":{"mimeType":"application/x-www-form-urlencoded","text":"bad=%ZZ&other=privatevalue"}}}]}}`)
	if err := HAR(data, i); err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range i.Endpoints() {
		switch endpoint.Path {
		case "/items":
			if len(endpoint.Parameters) != 3 {
				t.Fatalf("unexpected fields: %+v", endpoint.Parameters)
			}
			for j, name := range []string{"empty", "filter[]", "name"} {
				p := endpoint.Parameters[j]
				if p.Name != name || p.In != "body" || p.Source != "har" {
					t.Fatalf("unexpected field: %+v", p)
				}
			}
		case "/broken":
			if len(endpoint.Parameters) != 0 {
				t.Fatalf("malformed form produced fields: %+v", endpoint.Parameters)
			}
		}
	}
	raw, err := json.Marshal(i.Endpoints())
	if err != nil || strings.Contains(string(raw), "privatevalue") || strings.Contains(string(raw), "another") {
		t.Fatal("form values leaked")
	}
}
